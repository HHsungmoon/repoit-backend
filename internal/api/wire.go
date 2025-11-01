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

func wireTeacherSchedulesHandlers(db *gorm.DB) *handler.TeacherSchedulesHandlers {
	cr := repository.NewCourseRepository(db) // 이미 있으면 재사용
	sr := repository.NewCourseScheduleRepository(db)
	ts := service.NewTeacherScheduleService(cr, sr)
	return &handler.TeacherSchedulesHandlers{Svc: ts}
}

func wireTeacherCoursesHandlers(db *gorm.DB) *handler.TeacherCoursesHandlers {
	courseRepo := repository.NewCourseRepository(db)
	scheduleRepo := repository.NewCourseScheduleRepository(db)
	svc := service.NewTeacherCourseService(courseRepo, scheduleRepo)
	return &handler.TeacherCoursesHandlers{Svc: svc}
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

func wireTeacherScoresHandlers(db *gorm.DB) *handler.TeacherScoresHandlers {
	courseRepo := repository.NewCourseRepository(db)
	enrollRepo := repository.NewEnrollmentRepository(db)
	monthRepo := repository.NewMonthScoreRepository(db)

	assessSvc := &service.AssessmentService{
		Enrolls:  enrollRepo,
		MonthRep: monthRepo,
		Courses:  courseRepo,
	}
	return &handler.TeacherScoresHandlers{Avc: assessSvc}
}
