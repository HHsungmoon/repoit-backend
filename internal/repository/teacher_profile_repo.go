package repository

import (
	"context"

	"Repoit/internal/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TeacherProfileRepository struct{ DB *gorm.DB }

func NewTeacherProfileRepository(db *gorm.DB) *TeacherProfileRepository {
	return &TeacherProfileRepository{DB: db}
}

// person_id(PK) 기준 UPSERT. subject는 제공 시 갱신.
func (r *TeacherProfileRepository) UpsertByPerson(
	ctx context.Context, tp *entity.TeacherProfile,
) error {
	assign := map[string]interface{}{
		"academy_id": tp.AcademyID,
		"is_owner":   tp.IsOwner,
	}
	if tp.Subject != nil {
		assign["subject"] = tp.Subject
	}
	return r.DB.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "person_id"}}, // PK
			DoUpdates: clause.Assignments(assign),
		}).
		Create(tp).Error
}

// 조회(선택)
func (r *TeacherProfileRepository) FindByPerson(ctx context.Context, pid entity.UUID) (*entity.TeacherProfile, error) {
	var tp entity.TeacherProfile
	if err := r.DB.WithContext(ctx).
		Where("person_id = ? AND deleted_at IS NULL", pid[:]).
		First(&tp).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &tp, nil
}

func (r *TeacherProfileRepository) CountByAcademy(ctx context.Context, academyID entity.UUID) (int64, error) {
	var n int64
	err := r.DB.WithContext(ctx).
		Model(&entity.TeacherProfile{}).
		Where("academy_id = ? AND deleted_at IS NULL", academyID[:]).
		Count(&n).Error
	return n, err
}

type TeacherWithPerson struct {
	PersonID entity.UUID
	Name     string
	Subject  *string
	IsOwner  bool
}

// 학원 내 모든 교사 + 사람 이름까지 JOIN해서 조회
func (r *TeacherProfileRepository) ListByAcademyWithPerson(ctx context.Context, academyID entity.UUID) ([]TeacherWithPerson, error) {
	var out []TeacherWithPerson
	err := r.DB.WithContext(ctx).
		Table("teacher_profile AS tp").
		Select("tp.person_id, p.name, tp.subject, tp.is_owner").
		Joins("JOIN people p ON p.id = tp.person_id AND p.deleted_at IS NULL").
		Where("tp.academy_id = ? AND tp.deleted_at IS NULL", academyID[:]).
		Scan(&out).Error
	return out, err
}

// owner 검증용 (person이 해당 academy의 owner인가?)
func (r *TeacherProfileRepository) IsOwnerOfAcademy(ctx context.Context, personID, academyID entity.UUID) (bool, error) {
	var n int64
	err := r.DB.WithContext(ctx).
		Table("teacher_profile").
		Where("person_id = ? AND academy_id = ? AND is_owner = 1 AND deleted_at IS NULL", personID[:], academyID[:]).
		Count(&n).Error
	return n > 0, err
}

// 오너의 소속 학원 ID 조회 (없으면 ok=false)
func (r *TeacherProfileRepository) FindOwnerAcademyIDByPerson(ctx context.Context, personID entity.UUID) (entity.UUID, bool, error) {
	type row struct{ AcademyID entity.UUID }
	var out row
	tx := r.DB.WithContext(ctx).
		Table("teacher_profile").
		Select("academy_id").
		Where("person_id = ? AND is_owner = 1 AND deleted_at IS NULL", personID[:]).
		Limit(1).
		Scan(&out)
	if tx.Error != nil {
		return entity.UUID{}, false, tx.Error
	}
	var zero entity.UUID
	return out.AcademyID, out.AcademyID != zero, nil
}

// 특정 교사가 해당 academy에 소속되어 있는지?
func (r *TeacherProfileRepository) ExistsInAcademy(ctx context.Context, personID, academyID entity.UUID) (bool, error) {
	var n int64
	err := r.DB.WithContext(ctx).
		Table("teacher_profile").
		Where("person_id = ? AND academy_id = ? AND deleted_at IS NULL", personID[:], academyID[:]).
		Count(&n).Error
	return n > 0, err
}
