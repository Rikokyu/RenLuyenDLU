BEGIN;

UPDATE activity
SET title = 'DEMO · Học bổng tài trợ ORION-DLU – nộp hồ sơ',
    detail = 'Hướng dẫn hoàn thiện và nộp hồ sơ xét học bổng tài trợ ORION-DLU. Sinh viên kiểm tra điều kiện và chuẩn bị hồ sơ theo hướng dẫn.',
    activity_category = 'Học thuật',
    participation_type = 'Tự nguyện',
    slot = 20,
    updated_at = CURRENT_TIMESTAMP
WHERE id = 20;

UPDATE activity
SET title = 'Buổi tư vấn hồ sơ học bổng ORION-DLU – định hướng và hướng dẫn',
    detail = 'Chương trình tư vấn trực tiếp về điều kiện, mẫu hồ sơ, tiêu chí xét chọn và quy trình nộp học bổng tài trợ ORION-DLU.',
    activity_category = 'Kỹ năng',
    participation_type = 'Tự nguyện',
    slot = 20,
    updated_at = CURRENT_TIMESTAMP
WHERE id = 21;

UPDATE activities
SET activity_name = 'DEMO · Học bổng tài trợ ORION-DLU – nộp hồ sơ',
    category_id = 1,
    description = 'Hướng dẫn hoàn thiện và nộp hồ sơ xét học bổng tài trợ ORION-DLU.',
    updated_at = CURRENT_TIMESTAMP
WHERE id = 20;

UPDATE activities
SET activity_name = 'Buổi tư vấn hồ sơ học bổng ORION-DLU – định hướng và hướng dẫn',
    category_id = 3,
    description = 'Chương trình tư vấn trực tiếp về điều kiện, mẫu hồ sơ, tiêu chí xét chọn và quy trình nộp học bổng tài trợ ORION-DLU.',
    updated_at = CURRENT_TIMESTAMP
WHERE id = 21;

UPDATE activity_period
SET name = 'Đợt nộp hồ sơ duy nhất',
    location = 'Phòng Công tác sinh viên',
    capacity = 20,
    updated_at = CURRENT_TIMESTAMP
WHERE id = 111;

UPDATE activity_period
SET name = 'Buổi tư vấn duy nhất',
    location = 'Hội trường tư vấn sinh viên',
    capacity = 20,
    updated_at = CURRENT_TIMESTAMP
WHERE id = 112;

UPDATE activity_sessions
SET session_name = 'Đợt nộp hồ sơ duy nhất',
    location = 'Phòng Công tác sinh viên',
    specific_location = 'Phòng Công tác sinh viên',
    capacity = 20,
    updated_at = CURRENT_TIMESTAMP
WHERE id = 111;

UPDATE activity_sessions
SET session_name = 'Buổi tư vấn duy nhất',
    location = 'Hội trường tư vấn sinh viên',
    specific_location = 'Hội trường tư vấn sinh viên',
    capacity = 20,
    updated_at = CURRENT_TIMESTAMP
WHERE id = 112;

UPDATE user_notification
SET message = 'Hoạt động nộp hồ sơ học bổng ORION-DLU đang diễn ra.'
WHERE related_activity_id = 20;

UPDATE user_notification
SET message = 'Buổi tư vấn hồ sơ học bổng ORION-DLU đang diễn ra.'
WHERE related_activity_id = 21;

COMMIT;
