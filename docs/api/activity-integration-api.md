# Activity integration API

These read-only endpoints provide a stable, paginated contract for the Portal. They use snake_case, expose the Portal student code as a string, and join related IDs rather than relying on numeric internal student IDs.

The per-table files under `docs/API JSON` are legacy export snapshots; use these endpoints for the normalized, linked API contract.

## Authentication

Configure `ACTIVITY_INTEGRATION_API_KEY` in the project `.env` with a random value of at least 32 characters and send it as `X-API-KEY`. Docker Compose passes this value to the backend. When configured, this key grants access only to the integration endpoints below; it does not replace JWT authentication for the rest of the application. When unset, these endpoints require a Bearer token for an Admin or student affairs assistant.

## Endpoints

All endpoints return `{ "success": true, "message": "...", "page": 1, "page_size": 100, "total": 0, "data": [] }`.

## Apidog response snapshots

UTF-8 response examples captured from the running integration API are in `docs/API JSON/integration-endpoints/`. Files use `page_size=500`; files ending in `.page-NNN.json` represent that exact page, and the complete dataset spans all page files for that endpoint. `student-class-history.sample.json` is an example for one enrolled student; substitute the desired `student_code` in the path when calling the endpoint. These snapshots contain no API key.

| Endpoint | Data |
| --- | --- |
| `GET /api/v1/integration/activities` | Activities, `activity_id`, `school_year_id`, `year_study`, `term_id`, `start_time`, `end_time`, category/participation/academic-period validity flags, and `activity_status` with its legacy numeric `activity_status_code`. |
| `GET /api/v1/integration/activity-periods` | Periods linked to their activity by `activity_id`; includes `period_id`, `start_time`, and `end_time`. |
| `GET /api/v1/integration/activity-registrations` | Legacy registration rows with `registration_id`, matching `participation_id`, `activity_id`, `period_id`, `student_id`, and `student_code`. |
| `GET /api/v1/integration/participations` | Participation state plus `is_assigned`, activity/period/student identifiers, nullable registration identifiers/status, and class code from the linked class-history row. |
| `GET /api/v1/integration/evidences` | Evidence metadata/status linked to the registration/participation, activity, period, and `student_code`. |
| `GET /api/v1/integration/activity-attachments` | File metadata and activity/period IDs. Storage keys and file contents are not exposed. |
| `GET /api/v1/integration/students` | Student code, full name, internal ID, and current class identifiers. |
| `GET /api/v1/integration/students/{student_code}/class-history` | Class-history rows keyed by `student_class_history_id` and `student_id`, with `class_code`. |

Supported query parameters are `page` (default 1), `page_size` (default 100, maximum 500), `activity_id`, `student_code`, `search`, `year_study` (`YYYY-YYYY`; the Portal currently uses `2025-2026` and `2026-2027`), `term_id` (`HK01`, `HK02`, or `HK03`), and `updated_since` (RFC3339). Applicability depends on the resource; unsupported filters return `400` rather than being ignored. Each row includes `updated_at`; the database maintains it on updates. For existing legacy rows that had no modification timestamp, the first migration initializes `updated_at` to migration time because the original edit time is unavailable.

## Relationships and state values

- `student_code` is the Portal identity. Internal `student_id` and `id` fields are database keys, not student numbers. Values are returned as stored; clients must not trim, recase, or numerically parse the student code.
- The database enforces uniqueness of `student.student_code`; the migration checks this before the Portal contract is activated.
- `registration_id` is an explicit foreign key from each participation to its legacy registration. `participation_id` remains the target participation key; the API does not infer the relationship from coincidentally equal IDs.
- `period_id` points to `activity_period.id` / `activity_sessions.id`. `activity_id` is included directly on each period, registration, participation, evidence, and attachment response; clients do not need to infer it from a numeric ID.
- `year_study` comes from `school_year.year`; `term_id` is derived from its semester (`1 → HK01`, `2 → HK02`, `3 → HK03`). An empty year or null term means the source activity has no linked school year. Activity rows expose `academic_period_valid` so the Portal can detect these missing/invalid links.
- For the ACT01–ACT18 demo data, year and term are assigned to `2026-2027` based on the confirmed academic calendar: HK01 ends on 2026-12-29 and HK02 starts on 2027-01-01. The activity start date determines the term; dates 2026-12-30 and 2026-12-31 are the inter-term break and must be assigned explicitly if an activity is later scheduled on either date.
- `activity_status` maps legacy code `1 → active` and `0 → cancelled`; `activity_status_code` preserves the original integer for clients that need it.
- Registration status codes map as `1 → approved`, `2 → pending`, `3 → rejected`; other legacy values map to `cancelled`. Participation states use `registration_status` (`pending`, `approved`, `waitlisted`, `cancelled`, `rejected`, or `null` when the student has no registration), `attendance_status` (`not_checked`, `present`, `absent`, `excused`), and `completion_status` (`not_completed`, `completed`, `cancelled`). Evidence states are `pending`, `approved`, `rejected`, or `revision_required`.
- `is_assigned` indicates a student required or explicitly assigned to an activity. Every student included in a mandatory activity has a participation row even without a registration; such rows have `is_assigned: true`, `registration_id: null`, `registration_status: null`, and `registered_at: null`. Voluntary registrations have participation rows with `is_assigned: false`.
- Participation rows include `state_warnings` for stored contradictions: present without `checked_in_at`, completed without present attendance, completed without `completed_at`, and (when the period requires evidence) completed without approved evidence. Demo periods require evidence; their completion status is retained only when attendance is present and the latest evidence is approved. Missing demo check-in times are set to the midpoint of the period; missing completion times use the approved evidence submission time, bounded below by check-in time. Rows without approved evidence are marked `not_completed`.
- `participation_type` is returned verbatim with `participation_type_valid`; valid values are `Bắt buộc` and `Tự nguyện`. The known mandatory-insurance activity ACT16 is corrected to `Bắt buộc`. Other invalid source values are not silently treated as optional. Cancelled activities remain visible in the integration endpoint as `activity_status: "cancelled"` so consumers can exclude their attendance from absence calculations.

Responses are JSON encoded as UTF-8. The migration repairs the known corrupted rejection reasons and the ACT16 category/detail from the canonical demo seed. Other text already stored with replacement question marks cannot be reconstructed by encoding conversion; correct those source records explicitly.
