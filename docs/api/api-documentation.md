# API documentation

Base URL: `/api/v1`

See [Activity integration API](./activity-integration-api.md) for the Portal's paginated activity, registration, participation, evidence, attachment, and student class-history endpoints.

## Activity images

### `POST /activities/{id}/image`

Available to Admin, student affairs assistants, and the lecturer who owns the activity. Upload one JPEG, PNG, GIF, or WebP image as `multipart/form-data` using the `image` field. Images must not exceed 5 MB. The backend stores the image in the configured MinIO bucket; no database schema change is required.

### `GET /activities/{id}/image`

Returns the activity image with its image content type. The authenticated user must have access to the activity API. Returns `404` if no image has been uploaded.

## Activity attachments

### `POST /activities/{id}/attachments`

Available to Admin, student affairs assistants, and the lecturer who owns the activity. Upload between 1 and 10 files in `multipart/form-data`, using repeated `files` fields. Any file format is accepted; each file can be up to 20 MB. Files are stored in MinIO and their metadata is kept in `activity_attachment`. Pass `period_id` to associate the files with a specific activity period; omit it for shared activity attachments.

### `GET /activities/{id}/attachments`

Returns the activity's attachment metadata, including `id`, `periodId` when applicable, `filename`, `contentType`, `size`, and `downloadUrl`.

### `GET /activities/{id}/attachments/{attachmentID}`

Downloads one attachment as a file. The endpoint requires authentication and responds with `Content-Disposition: attachment`.

## Activity periods, drafts, and registration approval

### `GET /activities/semesters`

Returns available school years and semesters as `{ id, year, semester }` items. Activity creation and updates must provide the selected `schoolYearId`.

Activity mutations require `activityCategory` to be one of `Tình nguyện`, `Học thuật`, `Văn – Thể – Mỹ`, or `Kỹ năng`, and `participationType` to be `Bắt buộc` or `Tự nguyện`. They accept `isDraft`, `requiresApproval`, and a `periods` array. Each period contains `name`, `location`, `registrationBegin`, `registrationEnd`, `timeBegin`, `timeEnd`, positive `capacity`, and optionally `classAllocations` containing `{ "classCode": "ABC01", "capacity": 10 }` entries. Activity responses include each period's confirmed `registeredCount`. When any class allocations are configured for a period, only those classes may register, up to their per-class capacity. Period attachments are uploaded using the `period_id` parameter above. The parent activity's date range and capacity are derived from its periods. Drafts are returned only to activity managers; students cannot view or register for them.

### `POST /activities/{id}/registrations`

For activities with periods, send `{ "periodId": 123 }`. The student interface automatically selects the first period that is open, eligible for the student's class, and has capacity; API clients may still provide `periodId` explicitly. If `requiresApproval` is enabled, registrations start in status `2` (pending); pending registrations do not consume capacity. Otherwise they are confirmed with status `1`.

### `GET /activities/{id}/registrations`

Returns pending registrations to Admin, student affairs assistants, or the homeroom teacher who owns the activity.

### `PUT /activities/{id}/registrations/{registrationID}`

Request `{ "status": 1 }` to approve or `{ "status": 3 }` to reject. Approval consumes one place in the selected period and fails if that period is full.

## Evidence

The evidence API follows `Evidence.ID` and its foreign key `Evidence.IdAcRegis` to `Activity_Registration`. Registration then provides the student and activity. Student identity and contact fields are read from the related `"User"` row.

### `POST /student-evidences`

Submits one valid JPG or PNG image (maximum 5 MB and 20 megapixels) for an activity registration. The authenticated endpoint accepts `multipart/form-data` fields `registration_id`, `request_key`, and `file`. Image bytes are stored in MinIO; the filename and object key are stored with the `Evidence` record. Existing evidence encoded in the database remains readable.

MinIO is configured with `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET`, and `MINIO_USE_SSL`. For local development, Compose exposes MinIO on host port 9002 and its console on host port 9003 (container ports 9000 and 9001). The backend running inside Compose connects to `minio:9000`.

### `GET /evidences`

Returns evidence rows with the nested `registration.student.user`, `registration.student.class.major.faculty`, and `registration.activity` objects.

Optional query parameters:

| Parameter    | Meaning                                                                                        |
| ------------ | ---------------------------------------------------------------------------------------------- |
| `search`     | Match activity title, student code, or user's first/last name                                  |
| `status`     | Evidence status: `0` pending, `1` approved, `2` rejected                                       |
| `class_id`   | Filter by the student's class ID                                                               |
| `major_id`   | Filter by the student's major                                                                  |
| `faculty_id` | Filter by the student's faculty ID (class filter takes precedence when `class_id` is provided) |
| `from_date`  | Include registrations from this date (`YYYY-MM-DD`)                                            |
| `to_date`    | Include registrations through this date (`YYYY-MM-DD`)                                         |

Successful responses use `{ "status": "success", "message": "...", "data": [...] }`.

## Student management

`GET /manager/students` accepts optional `search`, `class_code`, `faculty`, `major_code`, and `status` filters. Student status is independent of the user account's active/locked status and is one of `STUDYING`, `LEAVE`, `RESERVED`, `SUSPENDED`, `GRADUATED`, or `OTHER`.

`PUT /manager/students/{id}/status` updates the academic status for the student code in `{ "status": "RESERVED" }`.

Creating or updating a student requires a seven-digit student code and an `@dlu.edu.vn` email. A non-empty phone number must contain exactly ten digits. Student names are split into the stored `firstname` and `lastname` fields by the backend. Birth country, province, ward/locality, and home address are persisted on the related user record.

`GET /manager/classes` includes each class's faculty and major code/name for dependent faculty → major → class selectors. Country and administrative-area choices in the management forms are loaded from public geographic APIs; Vietnam ward options use the Vietnam administrative-division API.

### `GET /evidences/filters`

Returns active faculties, majors, and classes from the database. The client narrows majors by faculty and classes by selected faculty and/or major.

### `GET /evidences/stats`

Returns `{ "total": 0, "pending": 0, "approved": 0, "rejected": 0 }` under `data`.

### `GET /evidences/detail?evidence_id={id}`

Returns one evidence row by its database primary key, including its registration, student, and activity.

### `PUT /evidences/status`

Request body:

```json
{
  "evidence_id": 1,
  "status": 1
}
```

`evidence_id` is the primary key from `Evidence.ID`; `status` must be `0`, `1`, or `2`.

### `PUT /evidences/approve`

Approves the displayed evidence rows in one request. The frontend sends the IDs of the rows currently loaded in the table:

```json
{
  "evidence_ids": [1, 2, 3]
}
```

The update is atomic: if an ID does not exist, none of the requested rows are changed.

### `POST /evidences`

Available to a student who is registered for the activity. The evidence can be submitted only from the activity start time until its end time. Resubmitting replaces the previous evidence and returns its review state to pending.

```json
{
  "activityId": 12,
  "data": "data:image/jpeg;base64,..."
}
```

Only JPEG and PNG image data URLs up to 5 MB are accepted.

### `GET /evidences/activity/{activityId}`

Returns a student's own evidence only after the activity has ended. The server verifies the authenticated account's active registration before returning the image data.

## Dashboard

### `GET /dashboard/overview`

Returns overview counts, scoped activities, and recent registration/evidence entries. Scope is derived from the authenticated account: all of the university for Admin, the assigned faculty for a student affairs assistant, or one assigned class for a homeroom teacher/class officer. The completion rate is the percentage of registrations for ended activities with approved evidence.
