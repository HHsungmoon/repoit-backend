package service

import (
	"Repoit/internal/entity"
	"github.com/google/uuid"
)

// Go uuid.UUID -> entity.UUID([16]byte)로 복사
func toEntityUUID(u uuid.UUID) entity.UUID {
	var out entity.UUID
	copy(out[:], u[:])
	return out
}

// entity.UUID -> []byte (INSERT map에 넣을 때 편의)
func toBinary(u entity.UUID) []byte {
	b := make([]byte, 16)
	copy(b, u[:])
	return b
}
