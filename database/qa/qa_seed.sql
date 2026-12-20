-- Synthetic-only fixtures for the isolated QA stack.
BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;

INSERT INTO role (id, name, status) VALUES
    (1, 'Admin', 1),
    (2, 'Trợ lý công tác sinh viên', 1),
    (3, 'Giảng viên chủ nhiệm / Ban cán sự', 1),
    (4, 'Sinh viên', 1);

INSERT INTO "User" (
    id, firstname, lastname, gender, dob, birthplace, phone, email, password,
    status, idrole, responsiblefaculty, password_changed
) VALUES
    (91001, 'QA', 'Admin', 'Khác', '2000-01-01', 'QA', '0000000001', 'qa-admin@example.invalid', crypt(:'qa_seed_password', gen_salt('bf', 10)), 1, 1, '', TRUE),
    (91002, 'QA', 'Assistant', 'Khác', '2000-01-02', 'QA', '0000000002', 'qa-assistant@example.invalid', crypt(:'qa_seed_password', gen_salt('bf', 10)), 1, 2, 'QA Faculty', TRUE),
    (91003, 'QA', 'Teacher', 'Khác', '2000-01-03', 'QA', '0000000003', 'qa-teacher@example.invalid', crypt(:'qa_seed_password', gen_salt('bf', 10)), 1, 3, 'QA Faculty', TRUE),
    (91004, 'QA', 'Class Officer', 'Khác', '2000-01-04', 'QA', '0000000004', 'qa-officer@example.invalid', crypt(:'qa_seed_password', gen_salt('bf', 10)), 1, 3, 'QA Faculty', TRUE),
    (91005, 'QA', 'Student', 'Khác', '2000-01-05', 'QA', '0000000005', 'qa-student@example.invalid', crypt(:'qa_seed_password', gen_salt('bf', 10)), 1, 4, 'QA Faculty', TRUE);

INSERT INTO faculty (id, faculty_code, name, status)
VALUES (93001, 'QA-FAC', 'QA Faculty', 1);

INSERT INTO major (id, major_code, name, status, idfaculty)
VALUES (93002, 'QA-MAJOR', 'QA Major', 1, 93001);

INSERT INTO lecturer (id, lecturer_code, idfaculty, iduser)
VALUES (93003, 'QA-LECTURER', 93001, 91003);

INSERT INTO class (id, class_code, name, status, idmajor, idlecturer)
VALUES (93004, 'QA-CLASS', 'QA Class', 1, 93002, 93003);

INSERT INTO student (id, student_code, idclass, iduser)
VALUES
    (93005, 'QA-OFFICER', 93004, 91004),
    (93006, 'QA-STUDENT', 93004, 91005);

INSERT INTO post (id, name, status)
VALUES (93007, 'Lớp trưởng', 1);

INSERT INTO user_post (iduser, idpost)
VALUES (91004, 93007);

INSERT INTO school_year (id, year, semester)
VALUES (93008, '2026-2027', 1);

INSERT INTO class_year (idclass, idyear, status)
VALUES (93004, 93008, 1);

INSERT INTO activity (
    id, activity_code, title, timebegin, timeend, slot, detail, score,
    status, iduser, is_draft, requires_registration_approval,
    activity_category, participation_type, school_year_id
) VALUES (
    94001, 'QA-ACT-001', 'QA Activity',
    CURRENT_TIMESTAMP + INTERVAL '2 days',
    CURRENT_TIMESTAMP + INTERVAL '3 days',
    20, 'Synthetic QA fixture', 0, 1, 91001, FALSE, FALSE,
    'Học thuật', 'Tự nguyện', 93008
);

INSERT INTO activity_period (
    id, activity_id, name, registration_begin, registration_end,
    time_begin, time_end, capacity, location
) VALUES (
    95001, 94001, 'QA Session',
    CURRENT_TIMESTAMP - INTERVAL '1 day',
    CURRENT_TIMESTAMP + INTERVAL '1 day',
    CURRENT_TIMESTAMP + INTERVAL '2 days',
    CURRENT_TIMESTAMP + INTERVAL '3 days',
    20, 'QA Location'
);

SELECT setval(pg_get_serial_sequence('activity_period', 'id'), 95001, TRUE);

INSERT INTO activity_period_class_allocation (period_id, class_id, capacity)
VALUES (95001, 93004, 20);

INSERT INTO activity_registration (id, registeredat, status, idstudent, idactivity, period_id)
VALUES
    (96001, CURRENT_TIMESTAMP, 1, 93006, 94001, 95001),
    (96002, CURRENT_TIMESTAMP, 1, 93005, 94001, 95001);

COMMIT;
