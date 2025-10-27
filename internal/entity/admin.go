package entity

import "gorm.io/gorm"

type Admin struct {
	ID           UUID    `gorm:"column:id;type:binary(16);primaryKey" json:"id"`
	Name         string  `gorm:"column:name;size:50;not null"         json:"name"`
	Email        *string `gorm:"column:email;size:120"                json:"email,omitempty"`
	Phone        *string `gorm:"column:phone;size:20"                 json:"phone,omitempty"`
	PasswordHash *string `gorm:"column:password_hash;size:200"        json:"-"`
	BaseTime
}

func (a *Admin) BeforeCreate(tx *gorm.DB) error { return SetIDIfZero(a) }
func (a *Admin) GetIDPtr() *UUID                { return &a.ID }
func (Admin) TableName() string                 { return "admins" }
