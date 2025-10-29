package service

import (
	"Repoit/internal/dto"
	"context"
	"errors"

	"Repoit/internal/entity"
	"Repoit/internal/repository"
	"gorm.io/gorm"
)

var (
	ErrAcademyNotFound = errors.New("academy not found")
	ErrRoleNotTeacher  = errors.New("role must be TEACHER")
	ErrNotOwner        = errors.New("not owner")
)

type TeacherService struct {
	DB        *gorm.DB
	Academies *repository.AcademyRepository
	Teachers  *repository.TeacherProfileRepository
}

func NewTeacherService(db *gorm.DB, ar *repository.AcademyRepository, tr *repository.TeacherProfileRepository) *TeacherService {
	return &TeacherService{DB: db, Academies: ar, Teachers: tr}
}

// person(=교사) → code 학원 소속 (멱등 upsert)
func (s *TeacherService) JoinAcademyByCode(
	ctx context.Context,
	personID entity.UUID,
	role entity.Role,
	code string,
	subject *string,
) (*entity.TeacherProfile, *entity.Academy, error) {
	if role != entity.RoleTeacher {
		return nil, nil, ErrRoleNotTeacher
	}

	ac, err := s.Academies.FindByCode(ctx, code)
	if err != nil {
		return nil, nil, err
	}
	if ac == nil {
		return nil, nil, ErrAcademyNotFound
	}

	var tp *entity.TeacherProfile

	// 트랜잭션으로 "첫 참가자=owner" 보장(베스트 에포트)
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1) 현재 학원 소속 교사 수
		cnt, err := s.Teachers.CountByAcademy(ctx, ac.ID)
		if err != nil {
			return err
		}

		isOwner := cnt == 0 // 첫 참가자면 true

		// 2) upsert
		tmp := &entity.TeacherProfile{
			PersonID:  personID,
			AcademyID: ac.ID,
			Subject:   subject, // nil이면 기존 유지
			IsOwner:   isOwner, // 첫 참가자면 owner
		}
		if err := s.Teachers.UpsertByPerson(ctx, tmp); err != nil {
			return err
		}
		tp = tmp
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return tp, ac, nil
}

// 오너 확인 → 전체 교사 리스트 조회
func (s *TeacherService) ListTeachersForOwner(ctx context.Context, ownerPID entity.UUID, academyID entity.UUID) ([]dto.TeacherBrief, error) {
	isOwner, err := s.Teachers.IsOwnerOfAcademy(ctx, ownerPID, academyID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrNotOwner
	}

	rows, err := s.Teachers.ListByAcademyWithPerson(ctx, academyID)
	if err != nil {
		return nil, err
	}

	out := make([]dto.TeacherBrief, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.TeacherBrief{
			PersonID: r.PersonID.String(),
			Name:     r.Name,
			Subject:  r.Subject,
			IsOwner:  r.IsOwner,
		})
	}
	return out, nil
}
