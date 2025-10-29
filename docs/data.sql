-- =========================================
-- Repoit seed data (idempotent)
-- =========================================

-- 0) ADMIN (email: admin1@repoit.com / password: 12345)
INSERT INTO admins (id, name, email, phone, password_hash)
VALUES (
           UNHEX(REPLACE('99999999-aaaa-bbbb-cccc-dddddddddddd','-','')),
           'Repoit Admin',
           'admin1@repoit.com',
           '010-0000-0000',
           '$2b$12$bkZTB4sgMThc3Wpj/wf4Ku32wQz1r33USDSr/rqLnIMZGk1N3zXg2' -- bcrypt(12345)
       )
ON DUPLICATE KEY UPDATE id = id;

-- 1) ACADEMIES
INSERT INTO academy (id, name, code, created_by_admin_id)
VALUES
    (UNHEX(REPLACE('11111111-1111-1111-1111-111111111111','-','')), '리포잇 강남', '111111',
     UNHEX(REPLACE('99999999-aaaa-bbbb-cccc-dddddddddddd','-',''))),
    (UNHEX(REPLACE('22222222-2222-2222-2222-222222222222','-','')), '리포잇 서초', '222222',
     UNHEX(REPLACE('99999999-aaaa-bbbb-cccc-dddddddddddd','-','')))
ON DUPLICATE KEY UPDATE id = id;

-- 2) PEOPLE (TEACHERS) — 총 10명
-- 기본 3명
INSERT INTO people (id, role, name, phone)
VALUES
    (UNHEX(REPLACE('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa','-','')), 'TEACHER', '홍길동', '010-9999-0001'),
    (UNHEX(REPLACE('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb','-','')), 'TEACHER', '이순신', '010-9999-0002'),
    (UNHEX(REPLACE('cccccccc-cccc-cccc-cccc-cccccccccccc','-','')), 'TEACHER', '김유신', '010-9999-0003'),
    (UNHEX(REPLACE('12121212-1111-2222-3333-444444444441','-','')), 'TEACHER', '박세준', '010-9999-0004'),
    (UNHEX(REPLACE('13131313-1111-2222-3333-444444444442','-','')), 'TEACHER', '최수진', '010-9999-0005'),
    (UNHEX(REPLACE('14141414-1111-2222-3333-444444444443','-','')), 'TEACHER', '한지민', '010-9999-0006'),
    (UNHEX(REPLACE('15151515-1111-2222-3333-444444444444','-','')), 'TEACHER', '오지현', '010-9999-0007'),
    (UNHEX(REPLACE('16161616-1111-2222-3333-444444444445','-','')), 'TEACHER', '장민호', '010-9999-0008'),
    (UNHEX(REPLACE('17171717-1111-2222-3333-444444444446','-','')), 'TEACHER', '서유리', '010-9999-0009'),
    (UNHEX(REPLACE('18181818-1111-2222-3333-444444444447','-','')), 'TEACHER', '김도현', '010-9999-0010')
ON DUPLICATE KEY UPDATE id = id;

-- 3) TEACHER_PROFILE (학원 소속 & 오너 지정)
-- 학원1: 홍길동(owner), 이순신 + 추가 5명
-- 학원2: 김유신(owner) + 추가 2명
INSERT INTO teacher_profile (person_id, academy_id, subject, is_owner)
VALUES
    -- 학원1(리포잇 강남)
    (UNHEX(REPLACE('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa','-','')),
     UNHEX(REPLACE('11111111-1111-1111-1111-111111111111','-','')), '영어', 1), -- owner
    (UNHEX(REPLACE('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb','-','')),
     UNHEX(REPLACE('11111111-1111-1111-1111-111111111111','-','')), '수학', 0),
    (UNHEX(REPLACE('12121212-1111-2222-3333-444444444441','-','')),
     UNHEX(REPLACE('11111111-1111-1111-1111-111111111111','-','')), '과학', 0),
    (UNHEX(REPLACE('13131313-1111-2222-3333-444444444442','-','')),
     UNHEX(REPLACE('11111111-1111-1111-1111-111111111111','-','')), '영어', 0),
    (UNHEX(REPLACE('14141414-1111-2222-3333-444444444443','-','')),
     UNHEX(REPLACE('11111111-1111-1111-1111-111111111111','-','')), '수학', 0),
    (UNHEX(REPLACE('17171717-1111-2222-3333-444444444446','-','')),
     UNHEX(REPLACE('11111111-1111-1111-1111-111111111111','-','')), '음악', 0),
    (UNHEX(REPLACE('18181818-1111-2222-3333-444444444447','-','')),
     UNHEX(REPLACE('11111111-1111-1111-1111-111111111111','-','')), '국어', 0),

    -- 학원2(리포잇 서초)
    (UNHEX(REPLACE('cccccccc-cccc-cccc-cccc-cccccccccccc','-','')),
     UNHEX(REPLACE('22222222-2222-2222-2222-222222222222','-','')), '국어', 1), -- owner
    (UNHEX(REPLACE('15151515-1111-2222-3333-444444444444','-','')),
     UNHEX(REPLACE('22222222-2222-2222-2222-222222222222','-','')), '사회', 0),
    (UNHEX(REPLACE('16161616-1111-2222-3333-444444444445','-','')),
     UNHEX(REPLACE('22222222-2222-2222-2222-222222222222','-','')), '과학', 0)
ON DUPLICATE KEY UPDATE person_id = person_id;

-- 4) STUDENTS (학원1에 2명)
INSERT INTO students (id, academy_id, name, birth, code, teacher_id)
VALUES
    (UNHEX(REPLACE('dddddddd-dddd-dddd-dddd-dddddddddddd','-','')),
     UNHEX(REPLACE('11111111-1111-1111-1111-111111111111','-','')),
     '김민수', '2012-03-15', '845210',
     UNHEX(REPLACE('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb','-',''))), -- 담당: 이순신
    (UNHEX(REPLACE('eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee','-','')),
     UNHEX(REPLACE('11111111-1111-1111-1111-111111111111','-','')),
     '박지은', '2013-07-02', '287541',
     UNHEX(REPLACE('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa','-',''))) -- 담당: 홍길동
ON DUPLICATE KEY UPDATE id = id;
