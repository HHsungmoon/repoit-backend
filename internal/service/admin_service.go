package service

import (
	"context"
	"errors"

	"Repoit/internal/entity"
	"Repoit/internal/repository"
	"Repoit/internal/security"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ----- 도메인 에러 -----
var (
	ErrInvalidAdminCredential = errors.New("invalid admin credential")
	ErrAcademyCodeExists      = errors.New("academy code already exists")
)

// ----- 헬퍼: uuid.UUID -> entity.UUID -----
func toEntityUUID(u uuid.UUID) entity.UUID {
	var x entity.UUID
	copy(x[:], u[:])
	return x
}

// ----- 헬퍼: 문자열 -> *string -----
func strptr(s string) *string { return &s }
func optStrptr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

type AdminService struct {
	DB        *gorm.DB
	Admins    *repository.AdminRepository
	Academies *repository.AcademyRepository
}

func NewAdminService(db *gorm.DB, a *repository.AdminRepository, ac *repository.AcademyRepository) *AdminService {
	return &AdminService{DB: db, Admins: a, Academies: ac}
}

// 관리자 부트스트랩(비밀번호 bcrypt 저장)
func (s *AdminService) BootstrapAdmin(ctx context.Context, name, email, phone, plainPass string) (*entity.Admin, error) {
	hash, err := security.HashPassword(plainPass)
	if err != nil {
		return nil, err
	}
	admin := &entity.Admin{
		ID:           toEntityUUID(uuid.New()),
		Name:         name,             // Name 이 string 이라고 가정
		Email:        strptr(email),    // Email 이 *string 인 엔티티에 맞춤
		Phone:        optStrptr(phone), // Phone 이 *string (nullable)
		PasswordHash: strptr(hash),     // PasswordHash 가 *string
	}
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.Admins.Create(ctx, admin)
	})
	if err != nil {
		return nil, err
	}
	return admin, nil
}

// 관리자 자격(이메일/비번) 검증 후 학원 생성
func (s *AdminService) CreateAcademyWithAdminCredential(
	ctx context.Context,
	adminEmail, adminPass, name, code, phoneA, phoneOwner, phoneSub string,
) (*entity.Academy, error) {

	admin, err := s.Admins.FindByEmail(ctx, adminEmail)
	if err != nil {
		return nil, err
	}
	if admin == nil || !security.CheckPassword(*admin.PasswordHash, adminPass) {
		return nil, ErrInvalidAdminCredential
	}

	exists, err := s.Academies.ExistsByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrAcademyCodeExists
	}

	ac := &entity.Academy{
		ID:               toEntityUUID(uuid.New()),
		Name:             name,                  // string
		Code:             code,                  // string(6)
		CreatedByAdminID: &admin.ID,             // entity.UUID
		PhoneAcademy:     optStrptr(phoneA),     // *string
		PhoneOwner:       optStrptr(phoneOwner), // *string
		PhoneSubOwner:    optStrptr(phoneSub),   // *string
	}
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.Academies.Create(ctx, ac)
	})
	if err != nil {
		return nil, err
	}
	return ac, nil
}
