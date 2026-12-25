package app

import (
	"fmt"

	"gorm.io/gorm"
)

func MigrateActivityIntegrationSchema(db *gorm.DB) error {
	var duplicateStudentCodeCount int64
	if err := db.Raw(`
		SELECT COUNT(*)
		FROM (
			SELECT student_code
			FROM student
			GROUP BY student_code
			HAVING COUNT(*) > 1
		) duplicate_codes
	`).Scan(&duplicateStudentCodeCount).Error; err != nil {
		return err
	}
	if duplicateStudentCodeCount > 0 {
		return fmt.Errorf("student_code must be unique for Portal integration; found %d duplicated values", duplicateStudentCodeCount)
	}

	statements := []string{
		`ALTER TABLE activity ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		`ALTER TABLE activity_period ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		`ALTER TABLE activity_registration ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		`ALTER TABLE evidence ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		`ALTER TABLE student ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		`ALTER TABLE student_classes ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		`ALTER TABLE activity_attachment ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		`ALTER TABLE activity_attachments ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		`ALTER TABLE participations ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		`ALTER TABLE participations ADD COLUMN IF NOT EXISTS registration_id BIGINT REFERENCES activity_registration(id)`,
		`ALTER TABLE participations ADD COLUMN IF NOT EXISTS is_assigned BOOLEAN NOT NULL DEFAULT FALSE`,
		`ALTER TABLE participations ALTER COLUMN registration_status DROP NOT NULL`,
		`UPDATE participations SET attendance_status = 'present', updated_at = CURRENT_TIMESTAMP
		 WHERE attendance_status = 'late'`,
		`DO $$
			DECLARE constraint_row RECORD;
			BEGIN
				IF EXISTS (
					SELECT 1
					FROM pg_constraint
					WHERE conrelid = 'participations'::regclass
					  AND contype = 'c'
					  AND pg_get_constraintdef(oid) ILIKE '%attendance_status%'
					  AND (
						pg_get_constraintdef(oid) NOT ILIKE '%excused%'
						OR pg_get_constraintdef(oid) ILIKE '%late%'
					  )
				) THEN
					FOR constraint_row IN
						SELECT conname
						FROM pg_constraint
						WHERE conrelid = 'participations'::regclass
						  AND contype = 'c'
						  AND pg_get_constraintdef(oid) ILIKE '%attendance_status%'
					LOOP
						EXECUTE format('ALTER TABLE participations DROP CONSTRAINT %I', constraint_row.conname);
					END LOOP;
				END IF;
				IF NOT EXISTS (
					SELECT 1
					FROM pg_constraint
					WHERE conrelid = 'participations'::regclass
					  AND contype = 'c'
					  AND pg_get_constraintdef(oid) ILIKE '%attendance_status%'
					  AND pg_get_constraintdef(oid) ILIKE '%excused%'
					  AND pg_get_constraintdef(oid) NOT ILIKE '%late%'
				) THEN
					ALTER TABLE participations
						ADD CONSTRAINT participations_attendance_status_check
						CHECK (attendance_status IN ('not_checked','present','absent','excused'));
				END IF;
			END;
			$$`,
		`UPDATE participations p
			SET registration_id = ar.id,
			    updated_at = CURRENT_TIMESTAMP
			FROM activity_registration ar
			WHERE p.registration_id IS NULL
			  AND p.id = ar.id
			  AND p.student_id = ar.idstudent`,
		`CREATE UNIQUE INDEX IF NOT EXISTS participations_registration_id_integration_uq
			ON participations(registration_id)
			WHERE registration_id IS NOT NULL`,
		`DO $$
			BEGIN
				IF EXISTS (
					SELECT 1
					FROM activity_registration ar
					JOIN activity legacy ON legacy.id = ar.idactivity
					LEFT JOIN participations p ON p.registration_id = ar.id
					WHERE legacy.activity_code IN (
						'ACT01','ACT02','ACT03','ACT04','ACT05','ACT06',
						'ACT07','ACT08','ACT09','ACT10','ACT11','ACT12',
						'ACT13','ACT14','ACT15','ACT16','ACT17','ACT18'
					)
					  AND (
						p.id IS NULL
						OR p.student_id <> ar.idstudent
						OR (ar.period_id IS NOT NULL AND p.session_id <> ar.period_id)
					  )
				) THEN
					RAISE EXCEPTION 'Every ACT01-ACT18 registration must have a matching participation link';
				END IF;
				IF EXISTS (
					SELECT 1
					FROM participations p
					JOIN activity_sessions session ON session.id = p.session_id
					JOIN activities target ON target.id = session.activity_id
					JOIN activity legacy ON legacy.id = target.id
					WHERE legacy.activity_code IN (
						'ACT01','ACT02','ACT03','ACT04','ACT05','ACT06',
						'ACT07','ACT08','ACT09','ACT10','ACT11','ACT12',
						'ACT13','ACT14','ACT15','ACT16','ACT17','ACT18'
					)
					  AND p.registration_id IS NULL
					  AND p.registration_status IS NOT NULL
				) THEN
					RAISE EXCEPTION 'Participation without registration must have an empty registration_status';
				END IF;
			END;
			$$`,
		`UPDATE participations p
			SET is_assigned = TRUE,
			    updated_at = CURRENT_TIMESTAMP
			FROM activity_sessions session
			JOIN activities target ON target.id = session.activity_id
			JOIN activity legacy ON legacy.id = target.id
			WHERE p.session_id = session.id
			  AND legacy.participation_type = 'Bắt buộc'
			  AND p.is_assigned IS DISTINCT FROM TRUE`,
		`UPDATE activities target
			SET status = CASE
			    WHEN legacy.status = 0 THEN 'cancelled'
			    WHEN legacy.is_draft THEN 'draft'
			    ELSE 'published' END,
			    updated_at = CURRENT_TIMESTAMP
			FROM activity legacy
			WHERE target.id = legacy.id
			  AND target.status IS DISTINCT FROM CASE
			    WHEN legacy.status = 0 THEN 'cancelled'
			    WHEN legacy.is_draft THEN 'draft'
			    ELSE 'published' END`,
		`UPDATE activity_sessions session
			SET status = CASE
			    WHEN legacy.status = 0 THEN 'cancelled'
			    WHEN legacy.is_draft THEN 'draft'
			    ELSE 'published' END,
			    updated_at = CURRENT_TIMESTAMP
			FROM activity legacy
			WHERE session.activity_id = legacy.id
			  AND session.status IS DISTINCT FROM CASE
			    WHEN legacy.status = 0 THEN 'cancelled'
			    WHEN legacy.is_draft THEN 'draft'
			    ELSE 'published' END`,
		`CREATE UNIQUE INDEX IF NOT EXISTS student_student_code_integration_uq ON student(student_code)`,
		`CREATE OR REPLACE FUNCTION set_activity_integration_updated_at()
			RETURNS TRIGGER AS $$
			BEGIN
				NEW.updated_at = CURRENT_TIMESTAMP;
				RETURN NEW;
			END;
			$$ LANGUAGE plpgsql`,
		`UPDATE evidence
			SET rejection_reason = CASE rejection_reason
				WHEN 'Minh ch?ng ch?a r? th?ng tin tham gia.' THEN 'Minh chứng chưa rõ thông tin tham gia.'
				WHEN 'Vui l?ng b? sung ?nh minh ch?ng ??y ??.' THEN 'Vui lòng bổ sung ảnh minh chứng đầy đủ.'
			END,
			    updated_at = CURRENT_TIMESTAMP
			WHERE rejection_reason IN (
				'Minh ch?ng ch?a r? th?ng tin tham gia.',
				'Vui l?ng b? sung ?nh minh ch?ng ??y ??.'
			)`,
		`UPDATE evidences
			SET rejection_reason = CASE rejection_reason
				WHEN 'Minh ch?ng ch?a r? th?ng tin tham gia.' THEN 'Minh chứng chưa rõ thông tin tham gia.'
				WHEN 'Vui l?ng b? sung ?nh minh ch?ng ??y ??.' THEN 'Vui lòng bổ sung ảnh minh chứng đầy đủ.'
			END,
			    updated_at = CURRENT_TIMESTAMP
			WHERE rejection_reason IN (
				'Minh ch?ng ch?a r? th?ng tin tham gia.',
				'Vui l?ng b? sung ?nh minh ch?ng ??y ??.'
			)`,
		`UPDATE evidence_review
			SET reason = CASE reason
				WHEN 'Minh ch?ng ch?a r? th?ng tin tham gia.' THEN 'Minh chứng chưa rõ thông tin tham gia.'
				WHEN 'Vui l?ng b? sung ?nh minh ch?ng ??y ??.' THEN 'Vui lòng bổ sung ảnh minh chứng đầy đủ.'
			END
			WHERE reason IN (
				'Minh ch?ng ch?a r? th?ng tin tham gia.',
				'Vui l?ng b? sung ?nh minh ch?ng ??y ??.'
			)`,
		`UPDATE evidence_reviews
			SET reason = CASE reason
				WHEN 'Minh ch?ng ch?a r? th?ng tin tham gia.' THEN 'Minh chứng chưa rõ thông tin tham gia.'
				WHEN 'Vui l?ng b? sung ?nh minh ch?ng ??y ??.' THEN 'Vui lòng bổ sung ảnh minh chứng đầy đủ.'
			END
			WHERE reason IN (
				'Minh ch?ng ch?a r? th?ng tin tham gia.',
				'Vui l?ng b? sung ?nh minh ch?ng ??y ??.'
			)`,
		`UPDATE activity
			SET activity_category = 'Công tác sinh viên',
			    participation_type = CASE
			        WHEN title ILIKE '%bắt buộc%' THEN 'Bắt buộc'
			        ELSE participation_type END,
			    detail = '<p><strong>Mục đích:</strong> Thông báo và hướng dẫn sinh viên tham gia bảo hiểm y tế bắt buộc đối với sinh viên toàn trường năm học 2026-2027.</p><p><strong>Đối tượng:</strong> Sinh viên đại học các khóa thuộc phạm vi Trường Đại học Đà Lạt.</p><p><strong>Hình thức:</strong> Ban cán sự cập nhật danh sách, sinh viên kiểm tra và nộp chứng từ theo hướng dẫn của Khoa Công nghệ Thông tin.</p><p><strong>Yêu cầu:</strong> Hoàn thành thông tin, kiểm tra trạng thái tham gia BHYT và nộp chứng từ đúng thời hạn được thông báo.</p>',
			    updated_at = CURRENT_TIMESTAMP
			WHERE activity_code = 'ACT16'
			  AND (activity_category = 'C?ng t?c sinh vi?n' OR detail LIKE '%M?c ??ch%')`,
		`UPDATE activities target
			SET description = legacy.detail,
			    updated_at = CURRENT_TIMESTAMP
			FROM activity legacy
			WHERE target.id = legacy.id
			  AND legacy.activity_code = 'ACT16'
			  AND legacy.detail LIKE '%Mục đích:%'
			  AND target.description IS DISTINCT FROM legacy.detail`,
		`UPDATE activity
			SET participation_type = 'Bắt buộc', updated_at = CURRENT_TIMESTAMP
			WHERE activity_code = 'ACT16'
			  AND title ILIKE '%bắt buộc%'
			  AND participation_type IS DISTINCT FROM 'Bắt buộc'`,
		`UPDATE activity a
			SET school_year_id = (
				SELECT sy.id
				FROM school_year sy
				WHERE sy.year = '2026-2027'
				  AND sy.semester = CASE
				      WHEN a.timebegin::date <= DATE '2026-12-29' THEN 1
				      WHEN a.timebegin::date >= DATE '2027-01-01' THEN 2
				      ELSE NULL END
				ORDER BY sy.id
				LIMIT 1
			),
			updated_at = CURRENT_TIMESTAMP
			WHERE a.activity_code IN (
				'ACT01','ACT02','ACT03','ACT04','ACT05','ACT06',
				'ACT07','ACT08','ACT09','ACT10','ACT11','ACT12',
				'ACT13','ACT14','ACT15','ACT16','ACT17','ACT18'
			)
			  AND EXISTS (
				SELECT 1 FROM school_year sy
				WHERE sy.year = '2026-2027'
				  AND sy.semester = CASE
				      WHEN a.timebegin::date <= DATE '2026-12-29' THEN 1
				      WHEN a.timebegin::date >= DATE '2027-01-01' THEN 2
				      ELSE NULL END
			  )`,
		`DO $$
			BEGIN
				IF EXISTS (
					SELECT 1
					FROM activity a
					LEFT JOIN school_year sy ON sy.id = a.school_year_id
					WHERE a.activity_code IN (
						'ACT01','ACT02','ACT03','ACT04','ACT05','ACT06',
						'ACT07','ACT08','ACT09','ACT10','ACT11','ACT12',
						'ACT13','ACT14','ACT15','ACT16','ACT17','ACT18'
					)
					  AND (
						sy.year IS DISTINCT FROM '2026-2027'
						OR sy.semester IS DISTINCT FROM CASE
							WHEN a.timebegin::date <= DATE '2026-12-29' THEN 1
							WHEN a.timebegin::date >= DATE '2027-01-01' THEN 2
							ELSE sy.semester END
						OR (
							a.timebegin::date BETWEEN DATE '2026-12-30' AND DATE '2026-12-31'
							AND (sy.semester IS NULL OR sy.semester NOT IN (1, 2))
						)
					  )
				) THEN
					RAISE EXCEPTION 'ACT01-ACT18 require matching 2026-2027 school_year rows for the configured semester mapping';
				END IF;
			END;
			$$`,
		`UPDATE activity_sessions session
			SET requires_evidence = TRUE,
			    updated_at = CURRENT_TIMESTAMP
			FROM activities target
			JOIN activity legacy ON legacy.id = target.id
			WHERE session.activity_id = target.id
			  AND legacy.activity_code IN (
				'ACT01','ACT02','ACT03','ACT04','ACT05','ACT06',
				'ACT07','ACT08','ACT09','ACT10','ACT11','ACT12',
				'ACT13','ACT14','ACT15','ACT16','ACT17','ACT18'
			  )
			  AND session.requires_evidence IS DISTINCT FROM TRUE`,
		`UPDATE participations p
			SET checked_in_at = session.start_at + (session.end_at - session.start_at) / 2,
			    updated_at = CURRENT_TIMESTAMP
			FROM activity_sessions session
			JOIN activities target ON target.id = session.activity_id
			JOIN activity legacy ON legacy.id = target.id
			WHERE p.session_id = session.id
			  AND legacy.activity_code IN (
				'ACT01','ACT02','ACT03','ACT04','ACT05','ACT06',
				'ACT07','ACT08','ACT09','ACT10','ACT11','ACT12',
				'ACT13','ACT14','ACT15','ACT16','ACT17','ACT18'
			  )
			  AND p.attendance_status = 'present'
			  AND p.checked_in_at IS NULL`,
		`WITH latest_evidence AS (
			SELECT DISTINCT ON (ev.participation_id)
			       ev.participation_id, ev.status, ev.submitted_at
			FROM evidences ev
			ORDER BY ev.participation_id, ev.submitted_at DESC NULLS LAST, ev.id DESC
		 ),
		 demo_participations AS (
			SELECT p.id, p.attendance_status, p.checked_in_at, ev.status AS latest_evidence_status
			FROM participations p
			JOIN activity_sessions session ON session.id = p.session_id
			JOIN activities target ON target.id = session.activity_id
			JOIN activity legacy ON legacy.id = target.id
			LEFT JOIN latest_evidence ev ON ev.participation_id = p.id
			WHERE legacy.activity_code IN (
				'ACT01','ACT02','ACT03','ACT04','ACT05','ACT06',
				'ACT07','ACT08','ACT09','ACT10','ACT11','ACT12',
				'ACT13','ACT14','ACT15','ACT16','ACT17','ACT18'
			)
		 )
		 UPDATE participations p
			SET completion_status = 'not_completed',
			    completed_at = NULL,
			    completed_by = NULL,
			    updated_at = CURRENT_TIMESTAMP
			FROM demo_participations demo
			WHERE p.id = demo.id
			  AND p.completion_status = 'completed'
			  AND (
				demo.attendance_status <> 'present'
				OR demo.checked_in_at IS NULL
				OR demo.latest_evidence_status IS DISTINCT FROM 'approved'
			  )`,
		`WITH latest_evidence AS (
			SELECT DISTINCT ON (ev.participation_id)
			       ev.participation_id, ev.status, ev.submitted_at
			FROM evidences ev
			ORDER BY ev.participation_id, ev.submitted_at DESC NULLS LAST, ev.id DESC
		 ),
		 demo_participations AS (
			SELECT p.id, p.attendance_status, p.checked_in_at, p.completed_at,
			       ev.status AS latest_evidence_status, ev.submitted_at, session.end_at
			FROM participations p
			JOIN activity_sessions session ON session.id = p.session_id
			JOIN activities target ON target.id = session.activity_id
			JOIN activity legacy ON legacy.id = target.id
			JOIN latest_evidence ev ON ev.participation_id = p.id AND ev.status = 'approved'
			WHERE legacy.activity_code IN (
				'ACT01','ACT02','ACT03','ACT04','ACT05','ACT06',
				'ACT07','ACT08','ACT09','ACT10','ACT11','ACT12',
				'ACT13','ACT14','ACT15','ACT16','ACT17','ACT18'
			)
		 )
		 UPDATE participations p
			SET completed_at = GREATEST(COALESCE(demo.submitted_at, demo.end_at), demo.checked_in_at),
			    updated_at = CURRENT_TIMESTAMP
			FROM demo_participations demo
			WHERE p.id = demo.id
			  AND p.completion_status = 'completed'
			  AND demo.attendance_status = 'present'
			  AND demo.checked_in_at IS NOT NULL
			  AND p.completed_at IS NULL`,
	}
	for _, tableName := range []string{
		"activity",
		"activity_period",
		"activity_registration",
		"evidence",
		"student",
		"student_classes",
		"activity_attachment",
		"activity_attachments",
		"participations",
		"evidences",
	} {
		triggerName := tableName + "_integration_updated_at"
		statements = append(statements,
			`DO $$
			BEGIN
				IF NOT EXISTS (
					SELECT 1 FROM pg_trigger
					WHERE tgname = '`+triggerName+`'
					  AND tgrelid = '`+tableName+`'::regclass
					  AND NOT tgisinternal
				) THEN
					EXECUTE 'CREATE TRIGGER "`+triggerName+`" BEFORE UPDATE ON "`+tableName+`"
						FOR EACH ROW EXECUTE FUNCTION set_activity_integration_updated_at()';
				END IF;
			END;
			$$`,
		)
	}
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return err
		}
	}
	return nil
}
