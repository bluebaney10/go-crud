package models

import "gorm.io/gorm"

type Post struct {
	gorm.Model
	Title    string `gorm:"unique"`
	Body string
}