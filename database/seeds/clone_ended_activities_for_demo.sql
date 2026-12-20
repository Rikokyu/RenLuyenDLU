BEGIN;

CREATE TEMP TABLE demo_activity_clone_map (
    source_id BIGINT PRIMARY KEY,
    clone_id BIGINT NOT NULL UNIQUE,
    target_start TIMESTAMP WITHOUT TIME ZONE NOT NULL
) ON COMMIT DROP;

DO $$
DECLARE
    source RECORD;
    clone_id BIGINT;
    clone_start TIMESTAMP WITHOUT TIME ZONE;
    clone_offset INTERVAL;
    local_now TIMESTAMP WITHOUT TIME ZONE :=
        CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Ho_Chi_Minh';
    clone_number INTEGER := 0;
    period RECORD;
    clone_period_id BIGINT;
    shifted_period_start TIMESTAMP WITH TIME ZONE;
    shifted_period_end TIMESTAMP WITH TIME ZONE;
BEGIN
    FOR source IN
        SELECT a.id, a.timebegin, a.timeend
        FROM activity a
        JOIN activities i ON i.id = a.id
        WHERE COALESCE(a.is_draft, FALSE) = FALSE
          AND (COALESCE(a.status, 0) = 0 OR a.timeend <= local_now)
          AND NOT EXISTS (
              SELECT 1
              FROM activities existing
              WHERE existing.activity_code = 'DEMO-' || a.activity_code || '-UPCOMING'
          )
        ORDER BY a.timeend, a.id
    LOOP
        clone_number := clone_number + 1;
        clone_id := nextval(pg_get_serial_sequence('activities', 'id'));
        clone_start := local_now::date
            + (clone_number * 3) * INTERVAL '1 day'
            + TIME '08:00';
        clone_offset := clone_start - source.timebegin;

        INSERT INTO activity (
            id, activity_code, title, timebegin, timeend, slot, detail, score,
            status, iduser, is_draft, requires_registration_approval,
            allow_class_evidence_approval, activity_category, participation_type,
            school_year_id, updated_at
        )
        SELECT
            clone_id, 'DEMO-' || a.activity_code || '-UPCOMING',
            'DEMO - ' || a.title, clone_start,
            clone_start + (a.timeend - a.timebegin), a.slot, a.detail, a.score,
            1, a.iduser, FALSE, a.requires_registration_approval,
            a.allow_class_evidence_approval, a.activity_category,
            a.participation_type, a.school_year_id, CURRENT_TIMESTAMP
        FROM activity a
        WHERE a.id = source.id;

        INSERT INTO activities (
            id, activity_code, activity_name, category_id, organizing_unit_id,
            participation_mode, description, objectives, status, created_by,
            created_at, updated_at
        )
        SELECT
            clone_id, 'DEMO-' || i.activity_code || '-UPCOMING',
            'DEMO - ' || i.activity_name, i.category_id, i.organizing_unit_id,
            i.participation_mode, i.description, i.objectives, 'published',
            i.created_by, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
        FROM activities i
        WHERE i.id = source.id;

        INSERT INTO demo_activity_clone_map(source_id, clone_id, target_start)
        VALUES (source.id, clone_id, clone_start);

        FOR period IN
            SELECT ap.*
            FROM activity_period ap
            WHERE ap.activity_id = source.id
            ORDER BY ap.id
        LOOP
            clone_period_id := nextval(pg_get_serial_sequence('activity_period', 'id'));
            shifted_period_start := period.time_begin + clone_offset;
            shifted_period_end := period.time_end + clone_offset;

            INSERT INTO activity_period (
                id, activity_id, name, location, registration_begin,
                registration_end, time_begin, time_end, capacity, updated_at
            )
            VALUES (
                clone_period_id, clone_id, period.name, period.location,
                local_now AT TIME ZONE 'Asia/Ho_Chi_Minh',
                (shifted_period_start - INTERVAL '1 hour') AT TIME ZONE 'Asia/Ho_Chi_Minh',
                shifted_period_start, shifted_period_end, period.capacity,
                CURRENT_TIMESTAMP
            );

            INSERT INTO activity_sessions (
                id, activity_id, session_name, academic_year, semester, capacity,
                location, specific_location, registration_start_at,
                registration_end_at, start_at, end_at, evidence_deadline_at,
                requires_evidence, status, created_at, updated_at
            )
            SELECT
                clone_period_id, clone_id, period.name, session.academic_year,
                session.semester, period.capacity, period.location,
                session.specific_location,
                local_now AT TIME ZONE 'Asia/Ho_Chi_Minh',
                (shifted_period_start - INTERVAL '1 hour') AT TIME ZONE 'Asia/Ho_Chi_Minh',
                shifted_period_start, shifted_period_end, shifted_period_end,
                session.requires_evidence, 'published', CURRENT_TIMESTAMP,
                CURRENT_TIMESTAMP
            FROM activity_sessions session
            WHERE session.id = period.id;

            INSERT INTO activity_period_class_allocation(period_id, class_id, capacity)
            SELECT clone_period_id, allocation.class_id, allocation.capacity
            FROM activity_period_class_allocation allocation
            WHERE allocation.period_id = period.id;

            INSERT INTO session_target_classes(session_id, class_id, capacity)
            SELECT clone_period_id, target.class_id, target.capacity
            FROM session_target_classes target
            WHERE target.session_id = period.id;
        END LOOP;
    END LOOP;

    PERFORM setval(
        pg_get_serial_sequence('activity_sessions', 'id'),
        GREATEST(COALESCE((SELECT MAX(id) FROM activity_sessions), 0), 1),
        TRUE
    );
END
$$;

WITH image_template AS (
    SELECT filename, mime_type, sha256, object_key, additional_images
    FROM evidence_upload
    WHERE evidence_id = 5
),
targets AS (
    SELECT e.id AS evidence_id, student.iduser AS created_by
    FROM evidence e
    JOIN activity_registration registration ON registration.id = e.idacregis
    JOIN activity activity ON activity.id = registration.idactivity
    JOIN student ON student.id = registration.idstudent
    LEFT JOIN evidence_upload upload ON upload.evidence_id = e.id
    WHERE e.status = 0
      AND activity.activity_code = 'ACT01'
      AND upload.evidence_id IS NULL
      AND NOT EXISTS (
          SELECT 1
          FROM evidence_upload assigned
          WHERE assigned.request_key LIKE 'demo-image-assignment-%'
      )
    ORDER BY e.id
    LIMIT 3
)
INSERT INTO evidence_upload (
    evidence_id, created_by, request_key, filename, mime_type, sha256,
    object_key, additional_images
)
SELECT
    targets.evidence_id, targets.created_by,
    'demo-image-assignment-' || targets.evidence_id,
    image_template.filename, image_template.mime_type, image_template.sha256,
    image_template.object_key, image_template.additional_images
FROM targets
CROSS JOIN image_template
ON CONFLICT (evidence_id) DO NOTHING;

COMMIT;
