package service

import (
	"context"
	"errors"
	"regexp"
	"time"

	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrCodeConflict    = errors.New("student code duplicated in academy")
	ErrStudentNotFound = errors.New("student not found")
)

type StudentService struct {
	DB       *gorm.DB
	Students *repository.StudentRepository
	Teachers *repository.TeacherProfileRepository
}

func NewStudentService(db *gorm.DB, sr *repository.StudentRepository, tr *repository.TeacherProfileRepository) *StudentService {
	return &StudentService{DB: db, Students: sr, Teachers: tr}
}

// ---- Birth 유효성 검증: "YYYY-MM-DD" 문자열 포인터 반환 ----
// 엔티티가 *string 이므로 여기서 *string 으로 맞춰줍니다.
var ymdRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func parseBirthYMDPtr(s *string) (*string, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	// 형식 먼저 검증
	if !ymdRe.MatchString(*s) {
		return nil, errors.New("birth must be YYYY-MM-DD")
	}
	// 실제 날짜로 파싱해 유효성 체크(2월 30일 같은 오류 방지)
	if _, err := time.Parse("2006-01-02", *s); err != nil {
		return nil, err
	}
	// 그대로 *string 반환
	return s, nil
}

// CREATE
func (s *StudentService) Create(ctx context.Context, ownerPID, academyID entity.UUID, req dto.CreateStudentRequest) (*entity.Student, error) {
	// 오너 검증
	ok, err := s.Teachers.IsOwnerOfAcademy(ctx, ownerPID, academyID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotOwner
	}

	// 담당 교사 소속 확인
	teacherPID, err := entity.FromString(req.TeacherPersonID)
	if err != nil {
		return nil, err
	}
	in, err := s.Teachers.ExistsInAcademy(ctx, teacherPID, academyID)
	if err != nil {
		return nil, err
	}
	if !in {
		return nil, ErrTeacherNotInAcademy
	}

	// code 중복 확인
	exists, err := s.Students.ExistsCodeInAcademy(ctx, academyID, req.Code, nil)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrCodeConflict
	}

	// birth 검증(*string)
	birth, err := parseBirthYMDPtr(req.Birth)
	if err != nil {
		return nil, err
	}

	stu := &entity.Student{
		ID:        toEntityUUID(uuid.New()),
		AcademyID: academyID,
		Name:      req.Name,
		Birth:     birth,
		Code:      req.Code,
		TeacherID: teacherPID,
	}
	if err := s.Students.Create(ctx, stu); err != nil {
		return nil, err
	}
	return stu, nil
}

// LIST
func (s *StudentService) List(ctx context.Context, ownerPID, academyID entity.UUID) ([]entity.Student, error) {
	ok, err := s.Teachers.IsOwnerOfAcademy(ctx, ownerPID, academyID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotOwner
	}
	return s.Students.ListByAcademy(ctx, academyID)
}

// UPDATE (partial)
func (s *StudentService) Update(ctx context.Context, ownerPID, academyID, studentID entity.UUID, req dto.UpdateStudentRequest) (*entity.Student, error) {
	ok, err := s.Teachers.IsOwnerOfAcademy(ctx, ownerPID, academyID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotOwner
	}

	// 존재/스코프 확인
	current, err := s.Students.FindByIDInAcademy(ctx, academyID, studentID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, ErrStudentNotFound
	}

	fields := map[string]any{}

	if req.Name != nil {
		fields["name"] = *req.Name
	}
	if req.Birth != nil {
		// *string 검증
		birth, err := parseBirthYMDPtr(req.Birth)
		if err != nil {
			return nil, err
		}
		fields["birth"] = birth
	}
	if req.Code != nil {
		// code 중복 체크
		exists, err := s.Students.ExistsCodeInAcademy(ctx, academyID, *req.Code, &current.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrCodeConflict
		}
		fields["code"] = *req.Code
	}
	if req.TeacherPersonID != nil {
		tid, err := entity.FromString(*req.TeacherPersonID)
		if err != nil {
			return nil, err
		}
		in, err := s.Teachers.ExistsInAcademy(ctx, tid, academyID)
		if err != nil {
			return nil, err
		}
		if !in {
			return nil, ErrTeacherNotInAcademy
		}
		fields["teacher_id"] = tid[:]
	}

	if err := s.Students.UpdateFields(ctx, studentID, fields); err != nil {
		return nil, err
	}

	// 최신값 재조회
	updated, err := s.Students.FindByIDInAcademy(ctx, academyID, studentID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// DELETE (soft)
func (s *StudentService) Delete(ctx context.Context, ownerPID, academyID, studentID entity.UUID) error {
	ok, err := s.Teachers.IsOwnerOfAcademy(ctx, ownerPID, academyID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotOwner
	}

	// 존재/스코프 확인
	cur, err := s.Students.FindByIDInAcademy(ctx, academyID, studentID)
	if err != nil {
		return err
	}
	if cur == nil {
		return ErrStudentNotFound
	}

	return s.Students.SoftDelete(ctx, studentID)
}
