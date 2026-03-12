package models

import (
	"time"

	"github.com/gofrs/uuid/v5"
	"gorm.io/gorm"
)

// Profile Sistemdeki kullanıcıları tanımlar
// swagger:model models.Profile
type Profile struct {
	ID              string    `json:"id,omitempty" gorm:"type:uuid;primary_key"`                                   //  ID
	FirstName       string    `json:"first_name" gorm:"type:varchar(100)"`                                         //  Adı
	LastName        string    `json:"last_name" gorm:"type:varchar(100)"`                                          //  Soyadı
	FullName        string    `json:"full_name" gorm:"type:varchar(100)"`                                          //  Tam isim
	UserName        string    `json:"user_name;uniqueIndex" gorm:"type:varchar(100)"`                              //  Kullanıcı Adı. Sisteme girişte bu kullanılabilir?
	DateOfBirth     time.Time `json:"date_of_birth"  gorm:"type:date;" example:"1975-02-03T00:00:00Z"`             // Doğum Tarihi
	Gender          string    `json:"gender" gorm:"type:varchar(50)" example:"male,female,not_specify"`            // Cinsiyet alphanumcodes type = gender
	Email           string    `json:"email"  gorm:"type:varchar(100);uniqueIndex" example:"fath.demmr@gmail.com"`  // E-Posta
	Password        string    `json:"password"  gorm:"type:varchar(100)"`                                          //  Şifre
	IsEmailVerified bool      `json:"is_email_verified" gorm:"type:boolean" example:"true"`                        //  E-Posta doğrulandı mı?
	Phone           string    `json:"phone" gorm:"type:varchar(100);uniqueIndex" example:"05325401194"`            // Telefon
	City            string    `json:"city" gorm:"type:varchar(100)" example:"İstanbul"`                            // Şehir
	Country         string    `json:"country" gorm:"type:varchar(100)" example:"Kadıköy"`                          // İlçe
	ProfilePicURL   string    `json:"profile_pic_url" gorm:"type:varchar(250)" `                                   // Profil Resmi URL
	MemberType      int       `json:"member_type" gorm:"" example:"1,2,3"`                                         // Üye Tipi 1: Deneme, 2: Aylık, 3:Yıllık
	MemberTypeName  string    `json:"member_type_name" gorm:"type:varchar(100)" example:"Deneme, Aylık, Yıllık"`   // Üye Tipi Adı
	ExpireDate      time.Time `json:"-" gorm:"-"`                                                                  //  Oturum süresinin son bulacağı süre
	ClientIP        string    `json:"-" gorm:"-"`                                                                  //  Oturum açıldığı IP Adresi
	Locale          string    `json:"locale" gorm:"type:varchar(10)" example:"tr"`                                 // bos olmasi turkce anlamina gelir. "en" ingilizce, "tr" turkce anlamina gelmektedir.
	LastOnlineTime  time.Time `json:"last_online_time" gorm:"" example:"Bu alanı göndermeyin"`                     // Son Çevrimiçi Zaman
	LastLatitude    float32   `json:"last_latitude" gorm:"default:0"`                                              // Son görüldüğü Enlem.
	LastLongitude   float32   `json:"last_longitude" gorm:"default:0"`                                             // Son görüldüğü Boylam.
	LastLoginTime   time.Time `json:"last_login_time"`                                                             //  Son giriş yaptığı zaman
	Status          string    `json:"status" gorm:"type:varchar(50)" example:"none,pending,approved,unauthorized"` // Durum
	RegisterDate    time.Time `json:"register_date" gorm:"type:date"`                                              // Kayıt Tarihi
	BaseGuidRecordFields
}

type ProfileStatus string

const (
	ProfileStatusNone         ProfileStatus = "none"
	ProfileStatusPending      ProfileStatus = "pending"
	ProfileStatusApproved     ProfileStatus = "approved"
	ProfileStatusUnauthorized ProfileStatus = "unauthorized"
	ProfileStatusNeedUpdate   ProfileStatus = "need_update"
)

func (p *Profile) BeforeCreate(tx *gorm.DB) (err error) {
	p.ValidateMemberType()
	id, _ := uuid.NewV7()
	if p.ID == "" {
		p.ID = id.String()
	}
	return
}

func (p *Profile) BeforeSave(tx *gorm.DB) (err error) {
	p.ValidateMemberType()
	return
}

func (p *Profile) ValidateMemberType() {
	switch p.MemberType {
	case 1:
		p.MemberTypeName = "Deneme"
	case 2:
		p.MemberTypeName = "Aylık"
	case 3:
		p.MemberTypeName = "Yıllık"
	default:
		p.MemberTypeName = ""
	}
}
