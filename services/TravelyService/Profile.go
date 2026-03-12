package TravelyService

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"travely/libs"
	"travely/models"
	"travely/security"

	"github.com/golang-jwt/jwt/v5"
)

var (
	// ErrInvalidPhoneNo form içinde gelen telefon değerinin geçerliliğini kontrol eder
	ErrInvalidPhoneNo = errors.New("invalid phone no")

	// ErrProfileIDRequired bir iletişim (contact) için kimlik (ID) gerekliliğini belirten hata mesajını içerir.
	ErrProfileIDRequired = fmt.Errorf("contact id required")

	// ErrProfileAlreadyExist bir email ile kayıt varsa database'de ilgili hatayı döner
	ErrProfileAlreadyExist = fmt.Errorf("profile already exist")

	// ErrorTooManyAttempts çok fazla deneme varsa kullanıcıya ilgili hatayı döner
	ErrTooManyAttempts = fmt.Errorf("too many attempts")

	ErrLoginFailed = fmt.Errorf("username or password miss")
)

// privateKey cache to avoid reading file on every token creation
var (
	privateKeyCache     *rsa.PrivateKey
	privateKeyCacheLock sync.RWMutex
)

// loadPrivateKey loads and caches the RSA private key
func (s *TravelyService) loadPrivateKey() (*rsa.PrivateKey, error) {
	privateKeyCacheLock.RLock()
	if privateKeyCache != nil {
		privateKeyCacheLock.RUnlock()
		return privateKeyCache, nil
	}
	privateKeyCacheLock.RUnlock()

	privateKeyCacheLock.Lock()
	defer privateKeyCacheLock.Unlock()

	// Double-check after acquiring write lock
	if privateKeyCache != nil {
		return privateKeyCache, nil
	}

	privateKeyStr := s.Params.GetString("crypto.rsa_private_key")
	if privateKeyStr == "" {
		return nil, fmt.Errorf("crypto.rsa_private_key parametresi tanımlı değil")
	}

	// Ensure proper PEM format - YAML might have escaped newlines
	privateKeyStr = strings.ReplaceAll(privateKeyStr, "\\n", "\n")
	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(privateKeyStr))
	if err != nil {
		return nil, fmt.Errorf("private key parse edilemedi: %w", err)
	}

	privateKeyCache = privateKey
	return privateKey, nil
}

// CreateToken metodu, bir `Profile` nesnesi için JWT token oluşturur ve token ile hatayı geri döner.
// RS256 algoritması kullanarak asymmetric key ile imzalar (offline brute force saldırılarına karşı güvenli)
func (s *TravelyService) CreateToken(profile models.Profile) (string, error) {
	if profile.ID == "" {
		return "", ErrProfileIDRequired
	}

	// Load RSA private key
	privateKey, err := s.loadPrivateKey()
	if err != nil {
		return "", err
	}

	// Create the token with RS256 algorithm
	token := jwt.New(jwt.SigningMethodRS256)
	Claims := make(jwt.MapClaims)
	Claims["id"] = profile.ID
	Claims["Type"] = "Contact"
	Claims["Name"] = profile.FullName

	// Token expire duration: 20 minutes (recommended for security)
	AppContactTokenMinutes := s.Params.GetUint64("crypto.contact_token_expire_duration_minute")
	if AppContactTokenMinutes == 0 {
		AppContactTokenMinutes = 20 // Default 20 minutes if not set
	}
	AppContactTokenDuration := time.Duration(AppContactTokenMinutes) * time.Minute

	now := time.Now()
	Claims["exp"] = now.Add(AppContactTokenDuration).Unix()
	Claims["expd"] = now.Add(AppContactTokenDuration).Format("2006-01-02T15:04:05.000Z")
	Claims["iat"] = now.Unix()
	Claims["nbf"] = now.Unix() // Not Before - token bu zamandan önce kullanılamaz
	token.Claims = Claims

	// Sign with RSA private key
	tokenString, err := token.SignedString(privateKey)
	return tokenString, err
}

func (s *TravelyService) Register(form *models.Profile) error {

	if isExist, err := s.IsExistByEmail(form.Email); err != nil {
		return err
	} else if isExist {
		return ErrProfileAlreadyExist
	}

	if value, err := s.ValidatePhoneNo(form.Phone); err != nil {
		return err
	} else {
		form.Phone = value
	}

	if form.Locale == "" {
		form.Locale = "tr"
	}

	hashedPassword, err := security.HashPassword(form.Password)
	if err != nil {
		return err
	}

	profile := models.Profile{
		FirstName:       form.FirstName,
		LastName:        form.LastName,
		Email:           form.Email,
		UserName:        form.UserName,
		Phone:           form.Phone,
		FullName:        fmt.Sprintf("%s %s", form.FirstName, form.LastName),
		IsEmailVerified: false,
		Status:          string(models.ProfileStatusPending),
		RegisterDate:    time.Now(),
		Gender:          form.Gender,
		Locale:          form.Locale,
		Password:        hashedPassword,
	}

	if err := s.DB.Create(&profile).Error; err != nil {
		return err
	}
	return nil
}

func (s *TravelyService) IsExistByEmail(email string) (bool, error) {
	var count int64
	err := s.DB.Table("profiles").Where("email = ?", email).Count(&count).Error
	return count > 0, err
}

func (s *TravelyService) IsExistByUserName(userName string) (bool, error) {
	var count int64
	err := s.DB.Table("profiles").Where("user_name = ?", userName).Count(&count).Error
	return count > 0, err
}

// ValidatePhoneNo : Validate phone number
func (s *TravelyService) ValidatePhoneNo(Phone string) (string, error) {
	Phone = strings.ReplaceAll(Phone, " ", "")
	Phone = strings.ReplaceAll(Phone, "(", "")
	Phone = strings.ReplaceAll(Phone, ")", "")
	Phone = strings.ReplaceAll(Phone, "-", "")
	Phone = strings.ReplaceAll(Phone, "+", "")
	switch len(Phone) {
	case 10:
		Phone = "90" + Phone
	case 11:
		Phone = "90" + Phone[1:]
	}
	if len(Phone) != 12 {
		return Phone, ErrInvalidPhoneNo
	}
	Phone = Phone[1:]
	return Phone, nil
}

// LoginRequest : kullanıcı giriş bilgilerini temsil eden bir yapı türüdür. Giriş için kullanıcı adı ve şifre içerir.
type LoginRequest struct {
	UserName string `json:"user_name"`
	Password string `json:"password"`
}

// LoginResponse : bir oturum açma işleminin yanıtını temsil eder. Kullanıcının bilgilerini ve oturum durumunu içerir.
type LoginResponse struct {
	Profile        models.Profile `json:"profile"`
	Token          string         `json:"token"`
	ChangePassword bool           `json:"change_password,omitempty"`
}

// Login, kullanıcı adı ve şifreyi doğrular, kullanıcıya ait iletişim bilgilerini döndürür ve gerekli durumlarda OTP gönderir.
func (s *TravelyService) Login(req LoginRequest) (LoginResponse, error) {
	// Bruteforce check with attempt limit 5 times for 60 seconds
	redisKey := fmt.Sprintf("%s:login:attempt", url.QueryEscape(libs.CleanAllHiddenChars(req.UserName)))
	chargeAttemptTimeout := time.Duration(60) * time.Second // 60 saniye içinde
	penaltyAttempt := 5                                     // 5 defa login denemesi yapabilir
	extraPenaltyDuration := time.Duration(1) * time.Minute  // sonrasında her denemede 1 dakika ekle

	// Check if the key exists in the cache
	if value, errCache := s.CacheService.Get(redisKey); errCache != nil {
		// if the key does not exist in the cache, create the key and set the value to 1 for 30 seconds
		_ = s.CacheService.SetWithExpireDuration(redisKey, "1", chargeAttemptTimeout)
	} else {
		// attempt count is greater than 5 times in 30 seconds then return Too Many Attempts error
		if attempt, _ := strconv.Atoi(value); attempt >= penaltyAttempt {
			attempt++
			_ = s.CacheService.UpdateKeyValue(redisKey, strconv.Itoa(attempt))
			_ = s.CacheService.ExtendTTL(redisKey, extraPenaltyDuration)

			return LoginResponse{}, ErrTooManyAttempts
		} else {
			// increment the attempt count by 1 if it is less than 5 times in 30 seconds then update the cache
			attempt++
			_ = s.CacheService.UpdateKeyValue(redisKey, strconv.Itoa(attempt))
		}
	}

	var returnValue LoginResponse
	if isExist, err := s.IsExistByUserName(req.UserName); err != nil {
		return LoginResponse{}, err
	} else if !isExist {
		return LoginResponse{}, ErrLoginFailed
	}

	profile, err := s.GetByUserName(req.UserName)
	if err != nil {
		return LoginResponse{}, ErrLoginFailed
	}

	if ok := security.CheckPasswordHash(req.Password, profile.Password); !ok {
		return LoginResponse{}, ErrLoginFailed
	}

	returnValue.Token, err = s.CreateToken(profile)
	returnValue.ChangePassword = false

	// Set LastLoginTime
	err = s.SetLastLoginTime(&profile)
	if err != nil {
		return LoginResponse{}, err
	}

	returnValue.Profile = profile
	return returnValue, nil
}

func (s *TravelyService) GetByUserName(userName string) (profile models.Profile, err error) {
	err = s.DB.Where("user_name = ?", userName).First(&profile).Error
	return
}

// SetLastLoginTime bir kullanıcının son giriş zamanını günceller ve veritabanına kaydeder. Hata durumunda bir hata döner.
func (s *TravelyService) SetLastLoginTime(profile *models.Profile) (err error) {
	err = s.DB.Model(&profile).Update("last_login_time", profile.LastLoginTime).Error
	return
}
