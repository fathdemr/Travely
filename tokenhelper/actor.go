package tokenhelper

import "time"

// Actor Kullanıcı tipleri ile ilgili işlemler için kullanılacak. database'de bir tablo ile ilişkili olmayacak.
type Actor struct {
	ID string `json:"id"`
	//Type            string `json:"type"` --> Bu kısmı sonradan düşün
	Name            string `json:"name"`
	ClientIpAddress string `json:"client_ip_address"`
	ExpireDate      time.Time
}
