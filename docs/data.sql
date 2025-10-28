INSERT INTO people (
    id, role, name, phone, provider, oauth_key
) VALUES (
             UNHEX(REPLACE('11111111-2222-3333-4444-555555555555','-','')),
             'TEACHER',
             '테스트 선생님',
             '010-9999-0001',
             NULL,
             NULL
         );

INSERT INTO academy (id, name, code)
VALUES (UNHEX(REPLACE('aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee','-','')), '테스트학원', '123456');

-- (선택) teacher_profile 매핑
INSERT INTO teacher_profile (person_id, academy_id, subject, is_owner, created_at, updated_at)
VALUES (
           UNHEX(REPLACE('11111111-2222-3333-4444-555555555555','-','')),
           UNHEX(REPLACE('aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee','-','')),
           '수학',
           1,
           NOW(), NOW()
       );