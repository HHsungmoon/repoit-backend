-- schema.sql — Repoit MVP v2 (MySQL 8.x)
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

CREATE DATABASE IF NOT EXISTS repoit_mvp
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_0900_ai_ci;
USE repoit_mvp;

-- 1) people (로그인 주체: 교사/학부모)
CREATE TABLE people (
                        id BINARY(16) NOT NULL,
                        role ENUM('TEACHER','PARENT') NOT NULL,
                        name VARCHAR(50) NULL,
                        phone VARCHAR(20) NOT NULL,
                        provider ENUM('kakao','naver') NULL,
                        oauth_key VARCHAR(120) NULL,
                        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                        updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                        deleted_at DATETIME NULL DEFAULT NULL,
                        PRIMARY KEY (id),
                        UNIQUE KEY ux_people_phone (phone),
                        UNIQUE KEY ux_people_provider_oauth (provider, oauth_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2) admins (운영자: 학원 생성/코드 관리)
CREATE TABLE admins (
                        id BINARY(16) NOT NULL,
                        name VARCHAR(50) NOT NULL,
                        email VARCHAR(120) NULL,
                        phone VARCHAR(20) NULL,
                        password_hash VARCHAR(200) NULL,
                        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                        updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                        deleted_at DATETIME NULL DEFAULT NULL,
                        PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 3) academy (학원)
CREATE TABLE academy (
                         id BINARY(16) NOT NULL,
                         name VARCHAR(80) NOT NULL,
                         code CHAR(6) NOT NULL,              -- 숫자 6자리 (유니크)
                         created_by_admin_id BINARY(16) NULL,
                         phone_academy VARCHAR(20) NULL,
                         phone_owner VARCHAR(20) NULL,
                         phone_subowner VARCHAR(20) NULL,
                         created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                         updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                         deleted_at DATETIME NULL DEFAULT NULL,
                         PRIMARY KEY (id),
                         UNIQUE KEY ux_academy_code (code),
                         KEY ix_academy_created_by_admin (created_by_admin_id),
                         CONSTRAINT fk_academy_created_by_admin
                             FOREIGN KEY (created_by_admin_id) REFERENCES admins (id)
                                 ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 4) teacher_profile (교사 소속/프로필)
CREATE TABLE teacher_profile (
                                 person_id BINARY(16) NOT NULL,      -- PK = people.id (교사)
                                 academy_id BINARY(16) NOT NULL,
                                 subject VARCHAR(50) NULL,
                                 is_owner TINYINT(1) NOT NULL DEFAULT 0,
                                 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                 updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                                 deleted_at DATETIME NULL DEFAULT NULL,
                                 PRIMARY KEY (person_id),
                                 KEY ix_teacher_profile_academy (academy_id),
                                 CONSTRAINT fk_teacher_profile_person
                                     FOREIGN KEY (person_id) REFERENCES people (id)
                                         ON UPDATE CASCADE,
                                 CONSTRAINT fk_teacher_profile_academy
                                     FOREIGN KEY (academy_id) REFERENCES academy (id)
                                         ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 5) students (학생; 로그인 주체 아님)
CREATE TABLE students (
                          id BINARY(16) NOT NULL,
                          academy_id BINARY(16) NOT NULL,
                          name VARCHAR(50) NOT NULL,
                          birth DATE NULL,
                          code CHAR(6) NOT NULL,                       -- 학부모 연결용 6자리 (유니크)
                          teacher_id BINARY(16) NOT NULL,              -- 등록/담당 교사 people.id
                          created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                          updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                          deleted_at DATETIME NULL DEFAULT NULL,
                          PRIMARY KEY (id),
                          UNIQUE KEY ux_student_code (code),
                          KEY ix_student_academy (academy_id),
                          KEY ix_student_teacher (teacher_id),
                          CONSTRAINT fk_student_academy
                              FOREIGN KEY (academy_id) REFERENCES academy (id)
                                  ON UPDATE CASCADE,
                          CONSTRAINT fk_student_teacher
                              FOREIGN KEY (teacher_id) REFERENCES people (id)
                                  ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 6) courses (수업)
CREATE TABLE courses (
                         id BINARY(16) NOT NULL,
                         academy_id BINARY(16) NOT NULL,
                         teacher_person_id BINARY(16) NOT NULL,       -- 담당 교사 people.id
                         name VARCHAR(60) NOT NULL,
                         created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                         updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                         deleted_at DATETIME NULL DEFAULT NULL,
                         PRIMARY KEY (id),
                         KEY ix_course_academy (academy_id),
                         KEY ix_course_teacher (teacher_person_id),
                         CONSTRAINT fk_course_academy
                             FOREIGN KEY (academy_id) REFERENCES academy (id)
                                 ON UPDATE CASCADE,
                         CONSTRAINT fk_course_teacher_person
                             FOREIGN KEY (teacher_person_id) REFERENCES people (id)
                                 ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 7) course_schedules (수업 회차: 날짜 단위)
CREATE TABLE course_schedules (
                                  id BINARY(16) NOT NULL,
                                  course_id BINARY(16) NOT NULL,
                                  class_date DATE NOT NULL,                      -- 회차 날짜
                                  start_time TIME NOT NULL,
                                  end_time TIME NOT NULL,
                                  homework_title VARCHAR(100) NULL,              -- 회차 기본 과제 제목
                                  is_canceled TINYINT(1) NOT NULL DEFAULT 0,     -- ★ 신규: 회차 취소 여부
                                  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                                  deleted_at DATETIME NULL DEFAULT NULL,
                                  PRIMARY KEY (id),
                                  UNIQUE KEY ux_course_schedule_unique (course_id, class_date), -- 같은 코스 같은 날 1회차
                                  KEY ix_schedule_course (course_id),
                                  CONSTRAINT fk_course_schedule_course
                                      FOREIGN KEY (course_id) REFERENCES courses (id)
                                          ON UPDATE CASCADE,
                                  CONSTRAINT chk_schedule_time CHECK (start_time < end_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 8) enrollments (수업-학생 매핑; 다대다)
CREATE TABLE enrollments (
                             course_id BINARY(16) NOT NULL,
                             student_id BINARY(16) NOT NULL,
                             joined_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                             deleted_at DATETIME NULL DEFAULT NULL,
                             PRIMARY KEY (course_id, student_id),
                             KEY ix_enroll_student (student_id),
                             CONSTRAINT fk_enroll_course
                                 FOREIGN KEY (course_id) REFERENCES courses (id)
                                     ON UPDATE CASCADE,
                             CONSTRAINT fk_enroll_student
                                 FOREIGN KEY (student_id) REFERENCES students (id)
                                     ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 9) homeworks (과제 마스터: 코스별/날짜별 과제)
--   - 요일 정책(월~금 기본, 주말 선택)은 애플리케이션에서 생성 규칙으로 보장
CREATE TABLE homeworks (
                           id BINARY(16) NOT NULL,
                           course_id BINARY(16) NOT NULL,
                           hw_date DATE NOT NULL,                 -- 과제 날짜
                           content VARCHAR(50) NOT NULL,          -- 수업 내용/요약(50자)
                           note VARCHAR(200) NULL,                -- 선택 메모
                           created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                           updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                           deleted_at DATETIME NULL DEFAULT NULL,
                           PRIMARY KEY (id),
                           UNIQUE KEY ux_homework_unique (course_id, hw_date),
                           KEY ix_hw_course (course_id),
                           CONSTRAINT fk_hw_course
                               FOREIGN KEY (course_id) REFERENCES courses (id)
                                   ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 10) homework_submissions (학생별 과제 제출 여부)
--   - 수업 참여중(등록)인 학생 전체를 기준으로 생성 권장 (애플리케이션에서 보장)
CREATE TABLE homework_submissions (
                                      homework_id BINARY(16) NOT NULL,
                                      student_id BINARY(16) NOT NULL,
                                      submitted TINYINT(1) NOT NULL DEFAULT 0,
                                      submitted_at DATETIME NULL,
                                      deleted_at DATETIME NULL DEFAULT NULL,
                                      PRIMARY KEY (homework_id, student_id),
                                      KEY ix_hw_sub_student (student_id),
                                      CONSTRAINT fk_hw_sub_homework
                                          FOREIGN KEY (homework_id) REFERENCES homeworks (id)
                                              ON UPDATE CASCADE,
                                      CONSTRAINT fk_hw_sub_student
                                          FOREIGN KEY (student_id) REFERENCES students (id)
                                              ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 11) journals_week (주간 일지: 금요일 기준)
--   - 금요일마다 1회 생성: (student_id, course_id, week_ending_date) 유니크
--   - 날짜 규칙(week_ending_date가 금요일)은 애플리케이션 레벨에서 보장 권장
CREATE TABLE journals_week (
                               id BINARY(16) NOT NULL,
                               student_id BINARY(16) NOT NULL,
                               course_id BINARY(16) NOT NULL,
                               week_ending_date DATE NOT NULL,             -- 해당 주 금요일
                               summary VARCHAR(500) NULL,                  -- 주간 요약
                               note VARCHAR(500) NULL,
                               created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                               updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                               deleted_at DATETIME NULL DEFAULT NULL,
                               PRIMARY KEY (id),
                               UNIQUE KEY ux_journal_week_unique (student_id, course_id, week_ending_date),
                               KEY ix_jw_student (student_id),
                               KEY ix_jw_course (course_id),
                               CONSTRAINT fk_jw_student
                                   FOREIGN KEY (student_id) REFERENCES students (id)
                                       ON UPDATE CASCADE,
                               CONSTRAINT fk_jw_course
                                   FOREIGN KEY (course_id) REFERENCES courses (id)
                                       ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 12) journals_month (월간 일지: 매월 1일 기준)
--   - 월 1회 생성: (student_id, course_id, month_start) 유니크
--   - month_start는 해당 월의 1일(YYYY-MM-01)로 보관 (애플리케이션에서 보장)
CREATE TABLE journals_month (
                                id BINARY(16) NOT NULL,
                                student_id BINARY(16) NOT NULL,
                                course_id BINARY(16) NOT NULL,
                                month_start DATE NOT NULL,                  -- 해당 월의 1일
                                summary VARCHAR(1000) NULL,                 -- 월간 요약
                                note VARCHAR(1000) NULL,
                                created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                                deleted_at DATETIME NULL DEFAULT NULL,
                                PRIMARY KEY (id),
                                UNIQUE KEY ux_journal_month_unique (student_id, course_id, month_start),
                                KEY ix_jm_student (student_id),
                                KEY ix_jm_course (course_id),
                                CONSTRAINT fk_jm_student
                                    FOREIGN KEY (student_id) REFERENCES students (id)
                                        ON UPDATE CASCADE,
                                CONSTRAINT fk_jm_course
                                    FOREIGN KEY (course_id) REFERENCES courses (id)
                                        ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 13) parent_students (학부모-자녀 연결)
CREATE TABLE parent_students (
                                 person_id BINARY(16) NOT NULL,                 -- 학부모 people.id
                                 student_id BINARY(16) NOT NULL,
                                 linked_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                 deleted_at DATETIME NULL DEFAULT NULL,
                                 PRIMARY KEY (person_id, student_id),
                                 KEY ix_parent_student_student (student_id),
                                 CONSTRAINT fk_parent_student_person
                                     FOREIGN KEY (person_id) REFERENCES people (id)
                                         ON UPDATE CASCADE,
                                 CONSTRAINT fk_parent_student_student
                                     FOREIGN KEY (student_id) REFERENCES students (id)
                                         ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

SET FOREIGN_KEY_CHECKS = 1;
