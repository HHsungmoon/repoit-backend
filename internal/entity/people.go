package entity

import "gorm.io/gorm"

type People struct {
	ID       UUID      `gorm:"column:id;type:binary(16);primaryKey"         json:"id"`
	Role     Role      `gorm:"column:role;type:enum('TEACHER','PARENT');not null" json:"role"`
	Name     *string   `gorm:"column:name"                                   json:"name,omitempty"`
	Phone    string    `gorm:"column:phone;size:20;not null;uniqueIndex"     json:"phone"`
	Provider *Provider `gorm:"column:provider;type:enum('kakao','naver')"    json:"provider,omitempty"`
	OAuthKey *string   `gorm:"column:oauth_key;size:120"                     json:"oauthKey,omitempty"`
	BaseTime
}

func (p *People) BeforeCreate(tx *gorm.DB) error { return SetIDIfZero(p) }
func (p *People) GetIDPtr() *UUID                { return &p.ID }
func (People) TableName() string                 { return "people" }
