package link

import (
	"crypto/rand"
	"fmt"

	"gorm.io/gorm"
)

type Link struct {
	gorm.Model
	Url  string `json:"url"`
	Hash string `json:"hash" gorm:"uniqueIndex"`
}

//	func NewLink(url string) *Link {
//		return &Link{
//			Url:  url,
//			Hash: RandStringCrypto(8),
//		}
//	}
func MustRandStringCrypto(n int) string {
	s, err := RandStringCrypto(n)
	if err != nil {
		panic(err)
	}
	return s
}

func NewLink(url string) *Link {
	return &Link{
		Url:  url,
		Hash: MustRandStringCrypto(8),
	}
}

func (link *Link) GenerateHash() {
	link.Hash = MustRandStringCrypto(8)
}
func RandStringCrypto(n int) (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	b := make([]byte, n) // сюда запишем итоговые символы

	// tmp — случайные байты из crypto/rand
	tmp := make([]byte, n)

	// читаем n байт настоящей криптостойкой случайности
	if _, err := rand.Read(tmp); err != nil {
		return "", err
	}

	// маппим каждый случайный байт в индекс алфавита
	for i := range b {
		b[i] = alphabet[int(tmp[i])%len(alphabet)]
	}
	return string(b), nil
}

func (l *Link) String() string {
	return fmt.Sprintf("Link{Url: %s, Hash: %s}", l.Url, l.Hash)
}
