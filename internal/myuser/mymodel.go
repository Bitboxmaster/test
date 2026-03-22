package myuser

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Email    string `gorm:"index" json:"email"`
	Password string `json:"-"`
	Name     string `json:"name"`
}
