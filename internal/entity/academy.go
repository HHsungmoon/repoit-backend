package entity

import "gorm.io/gorm"

type Academy struct {
	ID               UUID    `gorm:"column:id;type:binary(16);primaryKey" json:"id"`
	Name             string  `gorm:"column:name;size:80;not null"         json:"name"`
	Code             string  `gorm:"column:code;type:char(6);not null;uniqueIndex" json:"code"`
	CreatedByAdminID *UUID   `gorm:"column:created_by_admin_id;type:binary(16)"    json:"createdByAdminId,omitempty"`
	PhoneAcademy     *string `gorm:"column:phone_academy;size:20"         json:"phoneAcademy,omitempty"`
	PhoneOwner       *string `gorm:"column:phone_owner;size:20"           json:"phoneOwner,omitempty"`
	PhoneSubOwner    *string `gorm:"column:phone_subowner;size:20"        json:"phoneSubOwner,omitempty"`
	BaseTime
}

func (a *Academy) BeforeCreate(tx *gorm.DB) error { return SetIDIfZero(a) }
func (a *Academy) GetIDPtr() *UUID                { return &a.ID }
func (Academy) TableName() string                 { return "academy" }
