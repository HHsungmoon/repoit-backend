package api

import (
	"Repoit/internal/api/handler"
	"Repoit/internal/repository"
	"Repoit/internal/service"

	"gorm.io/gorm"
)

func wireAuthHandlers(db *gorm.DB) *handler.AuthHandlers {
	// People
	peopleRepo := repository.NewPeopleRepository(db)
	peopleSvc := service.NewPeopleService(db, peopleRepo)

	// Teacher join-by-code 용 서비스
	academyRepo := repository.NewAcademyRepository(db)
	tpRepo := repository.NewTeacherProfileRepository(db)
	teacherSvc := service.NewTeacherService(db, academyRepo, tpRepo)

	return &handler.AuthHandlers{
		PeopleRepo: peopleRepo,
		PeopleSvc:  peopleSvc,
		TeacherSvc: teacherSvc,
	}
}

func wireAdminHandlers(db *gorm.DB) *handler.AdminHandlers {
	ar := repository.NewAdminRepository(db)
	cr := repository.NewAcademyRepository(db)
	as := service.NewAdminService(db, ar, cr)
	return &handler.AdminHandlers{Svc: as}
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

func wireOwnerEnrollmentHandlers(db *gorm.DB) *handler.OwnerEnrollmentHandlers {
	tr := repository.NewTeacherProfileRepository(db)
	cr := repository.NewCourseRepository(db)
	sr := repository.NewStudentRepository(db)
	er := repository.NewEnrollmentRepository(db)
	es := service.NewEnrollmentService(er, cr, sr, tr)
	return &handler.OwnerEnrollmentHandlers{
		Svc: es,
		TP:  tr,
	}
}
func wireTeacherSchedulesHandlers(db *gorm.DB) *handler.TeacherSchedulesHandlers {
	cr := repository.NewCourseRepository(db) // 이미 있으면 재사용
	sr := repository.NewCourseScheduleRepository(db)
	ts := service.NewTeacherScheduleService(cr, sr)
	return &handler.TeacherSchedulesHandlers{Svc: ts}
}

func wireTeacherCoursesHandlers(db *gorm.DB) *handler.TeacherCoursesHandlers {
	cr := repository.NewCourseRepository(db)
	ts := service.NewTeacherCourseService(cr)
	return &handler.TeacherCoursesHandlers{Svc: ts}
}

func wireTeacherHomeworksHandlers(db *gorm.DB) *handler.TeacherHomeworksHandlers {
	cr := repository.NewCourseRepository(db)
	er := repository.NewEnrollmentRepository(db)
	hr := repository.NewHomeworkRepository(db)
	sv := service.NewTeacherHomeworkService(cr, er, hr)
	return &handler.TeacherHomeworksHandlers{Svc: sv}
}

func wireTeacherJournalsWeekHandlers(db *gorm.DB) *handler.TeacherJournalsWeekHandlers {
	cr := repository.NewCourseRepository(db)
	er := repository.NewEnrollmentRepository(db)
	jr := repository.NewJournalWeekRepository(db)
	sv := service.NewTeacherJournalWeekService(cr, er, jr)
	return &handler.TeacherJournalsWeekHandlers{Svc: sv}
}

func wireTeacherJournalsMonthHandlers(db *gorm.DB) *handler.TeacherJournalsMonthHandlers {
	cr := repository.NewCourseRepository(db)
	er := repository.NewEnrollmentRepository(db)
	jmr := repository.NewJournalMonthRepository(db)

	svc := service.NewTeacherJournalMonthService(cr, er, jmr)
	return &handler.TeacherJournalsMonthHandlers{Svc: svc}
}
