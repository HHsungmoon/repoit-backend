package entity

import (
	"database/sql/driver"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// BINARY(16) <-> Go 타입
type UUID [16]byte

func NewUUID() UUID {
	u := uuid.New()
	var out UUID
	copy(out[:], u[:])
	return out
}

func FromString(s string) (UUID, error) {
	u, err := uuid.Parse(s)
	if err != nil {
		return UUID{}, err
	}
	var out UUID
	copy(out[:], u[:])
	return out, nil
}

func (u UUID) String() string { return uuid.UUID(u).String() }

// database/sql
func (u UUID) Value() (driver.Value, error) { return u[:], nil }
func (u *UUID) Scan(src any) error {
	b, ok := src.([]byte)
	if !ok || len(b) != 16 {
		return fmt.Errorf("invalid UUID bytes")
	}
	copy(u[:], b)
	return nil
}

// GORM 힌트
func (UUID) GormDataType() string                               { return "bytes" }
func (UUID) GormDBDataType(db *gorm.DB, f *schema.Field) string { return "binary(16)" }

// ID 자동 채움용(선택)
type hasID interface{ GetIDPtr() *UUID }

func SetIDIfZero(value any) error {
	if v, ok := value.(hasID); ok {
		id := v.GetIDPtr()
		var zero UUID
		if *id == zero {
			*id = NewUUID()
		}
	}
	return nil
}
