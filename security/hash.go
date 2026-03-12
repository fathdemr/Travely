package security

import "golang.org/x/crypto/bcrypt"

// HashPassword parolayı hashler
func HashPassword(password string) (string, error) {
	// bcrypt.DefaultCost = 10
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash girilen parola ve hash'i karşılaştırır
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
