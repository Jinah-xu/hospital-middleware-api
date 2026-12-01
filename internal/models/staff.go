package models

import "gorm.io/gorm"

type Staff struct {
	gorm.Model `json:"-"`

	Username string `gorm:"unique" json:"username"`

	Password string `json:"-"`

	Hospital string `json:"hospital"`
}
