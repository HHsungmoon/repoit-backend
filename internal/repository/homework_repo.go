package repository

import (
	"Repoit/internal/dto"
	"context"
	"gorm.io/gorm/clause"
	"time"

	"Repoit/internal/entity"
	"gorm.io/gorm"
)

type HomeworkRepository struct{ DB *gorm.DB }

func NewHomeworkRepository(db *gorm.DB) *HomeworkRepository { return &HomeworkRepository{DB: db} }

type HomeworkRow struct {
	ID       entity.UUID
	CourseID entity.UUID
	Content  string
	HwDate   string
	Note     *string
}

func (r *HomeworkRepository) Create(ctx context.Context, row map[string]any) error {
	return r.DB.WithContext(ctx).Table("homeworks").Create(row).Error
}

func (r *HomeworkRepository) FindByID(ctx context.Context, id entity.UUID) (*HomeworkRow, error) {
	var out HomeworkRow
	tx := r.DB.WithContext(ctx).
		Table("homeworks").
		Select("id, course_id, content, hw_date, note").
		Where("id = ? AND deleted_at IS NULL", id[:]).
		Scan(&out)
	if tx.Error != nil {
		return nil, tx.Error
	}
	var zero entity.UUID
	if out.ID == zero {
		return nil, nil
	}
	return &out, nil
}

func (r *HomeworkRepository) UpdateFields(ctx context.Context, id entity.UUID, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	fields["updated_at"] = time.Now()
	return r.DB.WithContext(ctx).
		Table("homeworks").
		Where("id = ? AND deleted_at IS NULL", id[:]).
		Updates(fields).Error
}

// 과제-학생 제출행 벌크 생성
func (r *HomeworkRepository) CreateSubmissions(ctx context.Context, hwID entity.UUID, studentIDs []entity.UUID) error {
	if len(studentIDs) == 0 {
		return nil
	}
	rows := make([]map[string]any, 0, len(studentIDs))
	for _, sid := range studentIDs {
		rows = append(rows, map[string]any{
			"homework_id":      hwID[:],
			"student_id":       sid[:],
			"has_private_hw":   false,
			"private_hw_title": nil,
			"submitted":        false,
			"submitted_at":     nil,
			"deleted_at":       nil,
		})
	}
	return r.DB.WithContext(ctx).Table("homework_submissions").Create(&rows).Error
}

type HomeworkSubmissionRow struct {
	HomeworkID  entity.UUID
	StudentID   entity.UUID
	Submitted   bool
	SubmittedAt *time.Time
}

// 토글을 트랜잭션+행잠금으로 안전하게 처리
func (r *HomeworkRepository) ToggleSubmission(
	ctx context.Context,
	hwID, studentID entity.UUID,
) (newSubmitted bool, newSubmittedAt *time.Time, err error) {

	err = r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1) 현재 상태를 잠그고 읽기
		var row HomeworkSubmissionRow
		if err := tx.
			Table("homework_submissions").
			Clauses(clause.Locking{Strength: "UPDATE"}). // FOR UPDATE
			Select("homework_id, student_id, submitted, submitted_at").
			Where("homework_id = ? AND student_id = ? AND deleted_at IS NULL", hwID[:], studentID[:]).
			Scan(&row).Error; err != nil {
			return err
		}
		var zero entity.UUID
		if row.HomeworkID == zero {
			// 존재하지 않으면 gorm.ErrRecordNotFound로 취급
			return gorm.ErrRecordNotFound
		}

		// 2) 토글 후 값 계산
		newSubmitted = !row.Submitted
		if newSubmitted {
			now := time.Now()
			newSubmittedAt = &now
		} else {
			newSubmittedAt = nil
		}

		// 3) 업데이트
		return tx.
			Table("homework_submissions").
			Where("homework_id = ? AND student_id = ? AND deleted_at IS NULL", hwID[:], studentID[:]).
			Updates(map[string]any{
				"submitted":    newSubmitted,
				"submitted_at": newSubmittedAt,
			}).Error
	})

	return
}

// 월 범위(YYYY-MM-01 ~ 말일)로 코스 과제 목록 조회
func (r *HomeworkRepository) ListByCourseAndDateRange(
	ctx context.Context,
	courseID entity.UUID,
	startDate, endDate string, // "YYYY-MM-DD"
) ([]entity.Homework, error) {
	var rows []entity.Homework
	tx := r.DB.WithContext(ctx).
		Where(`
            course_id = ? AND deleted_at IS NULL
            AND hw_date BETWEEN ? AND ?`,
			courseID[:], startDate, endDate,
		).
		Order("hw_date ASC, id ASC").
		Find(&rows)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return rows, nil
}

// 여러 과제에 대한 전체 제출 상태를 한 번에 가져오기
//   - 반환: hwID -> []dto.HomeworkSubmissionItem
func (r *HomeworkRepository) ListSubmissionsByHomeworkIDs(
	ctx context.Context,
	hwIDs []entity.UUID,
) (map[entity.UUID][]dto.HomeworkSubmissionItem, error) {

	if len(hwIDs) == 0 {
		return map[entity.UUID][]dto.HomeworkSubmissionItem{}, nil
	}
	idBytes := make([][]byte, 0, len(hwIDs))
	for _, id := range hwIDs {
		b := make([]byte, 16)
		copy(b, id[:])
		idBytes = append(idBytes, b)
	}

	type row struct {
		HwID           []byte  `gorm:"column:homework_id"`
		StudentID      []byte  `gorm:"column:student_id"`
		Submitted      bool    `gorm:"column:submitted"`
		SubmittedAt    *string `gorm:"column:submitted_at"`
		HasPrivateHW   bool    `gorm:"column:has_private_hw"`
		PrivateHWTitle *string `gorm:"column:private_hw_title"`
	}
	var rows []row

	tx := r.DB.WithContext(ctx).
		Table("homework_submissions hs").
		Select(`
            hs.homework_id,
            hs.student_id,
            hs.submitted,
            DATE_FORMAT(hs.submitted_at, '%Y-%m-%d %H:%i:%s') AS submitted_at,
            hs.has_private_hw,
            hs.private_hw_title`).
		Where("hs.deleted_at IS NULL AND hs.homework_id IN ?", idBytes).
		Order("hs.homework_id ASC, hs.student_id ASC").
		Scan(&rows)
	if tx.Error != nil {
		return nil, tx.Error
	}

	result := make(map[entity.UUID][]dto.HomeworkSubmissionItem, len(hwIDs))
	for _, rrow := range rows {
		var hw entity.UUID
		copy(hw[:], rrow.HwID)
		var st entity.UUID
		copy(st[:], rrow.StudentID)

		result[hw] = append(result[hw], dto.HomeworkSubmissionItem{
			StudentID: st.String(),
			Submitted: rrow.Submitted,
			SubmittedAt: func() *string {
				if rrow.SubmittedAt == nil {
					return nil
				}
				return rrow.SubmittedAt
			}(),
			HasPrivateHw:   rrow.HasPrivateHW,
			PrivateHwTitle: rrow.PrivateHWTitle,
		})
	}
	return result, nil
}
