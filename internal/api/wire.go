package api

import (
	"Repoit/internal/api/handler"
	"Repoit/internal/repository"
	"Repoit/internal/service"

	"gorm.io/gorm"
)

func wireAuthHandlers(db *gorm.DB) *handler.AuthHandlers {
	return &handler.AuthHandlers{
		People: repository.NewPeopleRepository(db),
	}
}

func wirePeopleHandlers(db *gorm.DB) *handler.PeopleHandlers {
	peopleRepo := repository.NewPeopleRepository(db)
	peopleSvc := service.NewPeopleService(db, peopleRepo)
	return &handler.PeopleHandlers{Service: peopleSvc}
}

func wireAdminHandlers(db *gorm.DB) *handler.AdminHandlers {
	ar := repository.NewAdminRepository(db)
	cr := repository.NewAcademyRepository(db)
	as := service.NewAdminService(db, ar, cr)
	return &handler.AdminHandlers{Svc: as}
}

func wireTeacherHandlers(db *gorm.DB) *handler.TeacherHandlers {
	ar := repository.NewAcademyRepository(db)
	tr := repository.NewTeacherProfileRepository(db)
	ts := service.NewTeacherService(db, ar, tr)
	return &handler.TeacherHandlers{Svc: ts}
}

func wireOwnerHandlers(db *gorm.DB) *handler.OwnerHandlers {
	ar := repository.NewAcademyRepository(db)
	tr := repository.NewTeacherProfileRepository(db)
	ts := service.NewTeacherService(db, ar, tr)
	return &handler.OwnerHandlers{Svc: ts}
}

func wireOwnerCourseHandlers(db *gorm.DB) *handler.OwnerCourseHandlers {
	tr := repository.NewTeacherProfileRepository(db)
	cr := repository.NewCourseRepository(db)
	cs := service.NewCourseService(db, cr, tr)
	return &handler.OwnerCourseHandlers{
		CourseSvc: cs,
		TPRepo:    tr,
	}
}

func wireOwnerStudentHandlers(db *gorm.DB) *handler.OwnerStudentHandlers {
	tr := repository.NewTeacherProfileRepository(db)
	sr := repository.NewStudentRepository(db)
	ss := service.NewStudentService(db, sr, tr)
	return &handler.OwnerStudentHandlers{
		Svc:    ss,
		TPRepo: tr,
	}
}
