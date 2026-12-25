# Báo cáo schema database — Rèn Luyện DLU

**Trạng thái:** xác minh runtime một phần: `public.activity` được truy vấn trực tiếp; các bảng khác là source-defined, chưa xác minh trên PostgreSQL runtime.  
**Ngày audit:** 14/12/2026.  
**Phạm vi:** chỉ đọc; không chạy migration/seed và không sửa database/source.

## 1. Kết luận nguồn dữ liệu

Compose khai báo PostgreSQL 15, database mặc định lấy từ biến môi trường, cổng host `5434` → container `5432`, volume `postgres_data`, và mount `database/migrations` vào thư mục init của image. Backend đọc `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`. Source khởi động còn thực thi migration Go trong `backend/internal/app`, vì vậy migration SQL lúc khởi tạo **không phải nguồn duy nhất** của schema.

Không có Docker/PostgreSQL CLI trong môi trường audit nên không xác minh được container identity. Kết nối Go read-only tới `localhost:5434` xác nhận database `renluyen_dlu`, schema `public`, PostgreSQL `15.20`; chỉ bảng `public.activity` được đọc đầy đủ: 15 hàng, 16 cột, 5 constraints, 1 index. Không suy rộng kết quả này sang bảng khác. `database/backup/renluyen_dlu_demo.sql` là backup/source artifact, không chứng minh database hiện tại giống toàn bộ nội dung đó.

## 2. Các lớp schema trong source

### 2.1. Schema nghiệp vụ chính (tên bảng PostgreSQL thực tế sau khi identifier không quote được chuyển thành chữ thường)

DDL gốc là `database/migrations/create_table.sql`; trường bổ sung đến từ `zzz_013_add_student_management_fields.sql`, `012_add_password_changed.sql`, `zz_authentication.sql`, `backend/internal/app/app.go` và các migration Go khác.

| Bảng | Cột (kiểu; `!` = NOT NULL; `?` = nullable; `PK`, `FK`, `UQ`, `DF`, `CK` ghi chú ràng buộc/default) | Ràng buộc/index khai báo trong source |
|---|---|---|
| `role` | `id BIGINT PK`; `name TEXT!`; `status INTEGER? DF 1` | PK; không có UNIQUE cho tên/mã vai trò. |
| `"User"` | `id BIGINT PK`; `firstname TEXT!`; `lastname TEXT!`; `gender TEXT!`; `dob DATE!`; `birthplace TEXT?`; `phone TEXT!`; `email TEXT! UQ`; `password TEXT!`; `status INTEGER? DF 1`; `idrole BIGINT? FK→role.id`; `responsiblefaculty TEXT! DF ''`; `password_changed BOOLEAN! DF false`; `birth_country TEXT! DF ''`; `birth_province TEXT! DF ''`; `birth_ward TEXT! DF ''`; `home_address TEXT! DF ''` | PK, unique email, FK `idrole`; các trường địa chỉ phát sinh từ migration. Email uniqueness hiện là so sánh theo collation thông thường, không thấy unique case-insensitive trong source. |
| `faculty` | `id BIGINT PK`; `faculty_code TEXT!`; `name TEXT!`; `status INTEGER? DF 1` | PK; không thấy unique `faculty_code`. |
| `major` | `id BIGINT PK`; `major_code TEXT!`; `name TEXT!`; `status INTEGER? DF 1`; `idfaculty BIGINT? FK→faculty.id` | PK/FK; không thấy unique `major_code`. |
| `lecturer` | `id BIGINT PK`; `lecturer_code TEXT!`; `idfaculty BIGINT? FK→faculty.id`; `iduser BIGINT? FK→"User".id` | PK/FK; chưa có unique cho mã giảng viên hoặc `iduser`. |
| `class` | `id BIGINT PK`; `class_code TEXT!`; `name TEXT!`; `status INTEGER? DF 1`; `idmajor BIGINT? FK→major.id`; `idlecturer BIGINT? FK→lecturer.id` | PK/FK; không thấy unique `class_code`. |
| `student` | `id BIGINT PK`; `student_code TEXT!`; `idclass BIGINT? FK→class.id`; `iduser BIGINT? FK→"User".id`; `is_in_class BOOLEAN! DF true`; `class_role_id INTEGER! DF 0`; `study_program_id TEXT! DF ''`; `academic_status TEXT! DF 'STUDYING' CK` | PK/FK; không thấy unique `student_code`/`iduser`. CHECK trạng thái học vụ chỉ có trong migration `zzz_013`; migration Go có helper cùng mục đích nhưng helper không được gọi trong `InitDatabase`. |
| `school_year` | `id BIGINT PK`; `year TEXT!`; `semester INTEGER!` | PK; không thấy unique tổ hợp năm/kỳ. |
| `class_year` | `idclass BIGINT! PK-part FK→class.id`; `idyear BIGINT! PK-part FK→school_year.id`; `status INTEGER? DF 1` | PK tổ hợp `(idclass,idyear)`, hai FK. |
| `trainingpoint` | `id BIGINT PK`; `scoreyourself INTEGER? DF 0`; `scoreclass INTEGER? DF 0`; `scorefaculty INTEGER? DF 0`; `lastscore INTEGER? DF 0`; `status INTEGER? DF 1`; `idstudent BIGINT? FK→student.id`; `idyear BIGINT? FK→school_year.id` | PK/FK; không thấy unique theo sinh viên/năm học hoặc CHECK miền điểm. |
| `post` | `id BIGINT PK`; `name TEXT!`; `status INTEGER? DF 1` | PK; không thấy unique tên/chức danh. |
| `user_post` | `iduser BIGINT! PK-part FK→"User".id`; `idpost BIGINT! PK-part FK→post.id` | PK tổ hợp và hai FK. |
| `activity` | `id BIGINT PK`; `activity_code TEXT!`; `title TEXT!`; `timebegin TIMESTAMP!`; `timeend TIMESTAMP! CK timeend>timebegin`; `slot INTEGER? CK slot>0`; `detail TEXT?`; `score INTEGER? DF 0`; `status INTEGER? DF 1`; `iduser BIGINT? FK→"User".id`; `is_draft BOOLEAN! DF false`; `requires_registration_approval BOOLEAN! DF false`; `allow_class_evidence_approval BOOLEAN! DF false`; `activity_category TEXT?`; `participation_type TEXT! DF 'Tự nguyện'`; `school_year_id BIGINT? FK→school_year.id` | PK/FK/CHECK; chưa thấy unique `activity_code`. Thời gian cốt lõi là `timestamp without time zone`; các đợt dùng `timestamptz`. |
| `activity_registration` | `id BIGINT PK`; `registeredat TIMESTAMP!`; `status INTEGER? DF 1`; `idstudent BIGINT? FK→student.id`; `idactivity BIGINT? FK→activity.id`; `period_id BIGINT? FK→activity_period.id ON DELETE SET NULL` | PK/FK; index `(period_id,status)`; không thấy unique `(idstudent,idactivity)` hoặc `(idstudent,period_id)`. |
| `evidence` | `id BIGINT PK` (runtime app gắn default sequence `evidence_id_seq`); `submitat TIMESTAMP? DF current_timestamp`; `data TEXT!`; `status INTEGER? DF 0`; `idacregis BIGINT? FK→activity_registration.id`; `rejection_reason TEXT! DF ''` | PK/FK; index `(idacregis)`, `(status,submitat ASC NULLS LAST,id)`; không thấy CHECK miền trạng thái. |
| `address` | `id BIGINT PK`; `number TEXT!`; `street TEXT!`; `ward TEXT?`; `district TEXT?`; `city TEXT?`; `status INTEGER? DF 1` | PK. |
| `address_detail` | `id BIGINT PK`; `building TEXT?`; `note TEXT?`; `idaddress BIGINT? FK→address.id` | PK/FK. |
| `address_activity` | `idactivity BIGINT! PK-part FK→activity.id`; `idadd_detail BIGINT! PK-part FK→address_detail.id` | PK tổ hợp và hai FK; đây là bảng nối N–N. |
| `permission` | `id BIGINT PK`; `name TEXT!` | PK. |
| `permission_detail` | `id BIGINT PK`; `actionname TEXT!`; `actioncode TEXT!`; `checkaction BOOLEAN? DF true`; `idpermission BIGINT? FK→permission.id` | PK/FK; không thấy unique `actioncode`. |
| `user_permission` | `iduser BIGINT! PK-part FK→"User".id`; `idpermission BIGINT! PK-part FK→permission.id`; `licensed BOOLEAN? DF true` | PK tổ hợp và hai FK. |

`!`/`?` và default ở bảng trên phản ánh DDL source đã xem, không phải catalog đã truy vấn. Các cột runtime bổ sung được tổng hợp từ migration; hiện trạng cụ thể tùy volume đã được khởi tạo/migration vào thời điểm nào.

### 2.2. Bảng legacy/parallel được tạo trong migration

Các bảng dưới đây tồn tại trong init SQL `000_create_legacy_schema.sql` và `011_create_manager_roles_users.sql`, song song với mô hình singular/quoted ở trên. Repository nghiệp vụ hiện chủ yếu truy vấn `"User"`, `student`, `class`, `role`; không tìm thấy luồng repository hiện tại dùng `users`/`roles`/`students`/`classes` plural.

| Bảng | Cột (kiểu; `!` NOT NULL; ràng buộc) | Index/ràng buộc |
|---|---|---|
| `classes` | `code TEXT PK`; `faculty TEXT! DF ''`; `academic_year TEXT! DF ''`; `created_at TIMESTAMPTZ! DF now()`; `updated_at TIMESTAMPTZ! DF now()` | PK. |
| `students` | `student_id TEXT PK`; `class_code TEXT! FK→classes.code ON UPDATE CASCADE`; `gender TEXT! DF ''`; `birth_day DATE?`; `last_name TEXT! DF ''`; `first_name TEXT! DF ''`; `is_in_class BOOLEAN! DF true`; `birth_place TEXT! DF ''`; `class_role_id INTEGER! DF 0`; `study_program_id TEXT! DF ''`; `permanent_residence TEXT! DF ''`; `student_name TEXT! DF ''`; `synced_at TIMESTAMPTZ! DF now()` | PK/FK; index `idx_students_class_code(class_code)`. |
| `roles` | `id BIGINT PK identity`; `code TEXT! UQ`; `name TEXT!`; `created_at TIMESTAMPTZ! DF now()` | PK, unique code. |
| `users` | `id BIGINT PK identity`; `full_name TEXT!`; `username TEXT! UQ`; `email TEXT! UQ`; `password_hash TEXT!`; `role_id BIGINT! FK→roles.id`; `unit TEXT! DF ''`; `class_code TEXT? FK→classes.code ON UPDATE CASCADE ON DELETE SET NULL`; `student_id TEXT? UQ/FK→students.student_id ON UPDATE CASCADE ON DELETE SET NULL`; `status BOOLEAN! DF true`; `last_login TIMESTAMPTZ?`; `created_at TIMESTAMPTZ! DF now()`; `updated_at TIMESTAMPTZ! DF now()` | PK, unique username/email/student_id; indexes `idx_users_role_id(role_id)`, `idx_users_class_code(class_code)`. |

### 2.3. Bảng do migration Go lúc backend khởi động tạo/cập nhật

| Bảng | Cột và ràng buộc trong source | Index |
|---|---|---|
| `app_migrations` | `name TEXT PK`; `applied_at TIMESTAMPTZ! DF now()` | PK. |
| `evidence_review` | `id BIGINT PK identity`; `evidence_id BIGINT! FK→evidence.id`; `reviewer_id BIGINT! FK→"User".id`; `reviewed_at TIMESTAMPTZ! DF current_timestamp`; `previous_status INTEGER!`; `new_status INTEGER!`; `reason TEXT!` | `(evidence_id,id DESC)`. Không có CHECK cho trạng thái. |
| `evidence_upload` | `evidence_id BIGINT PK/FK→evidence.id ON DELETE CASCADE`; `created_by BIGINT! FK→"User".id`; `request_key TEXT!`; `filename TEXT!`; `mime_type TEXT! CK jpeg/png`; `sha256 TEXT!`; `content BYTEA? CK octet_length 1..5242880`; `object_key TEXT?`; `additional_images JSONB! DF []` | Unique `(created_by,request_key)`. `content` được cho phép NULL khi chuyển sang lưu object MinIO. |
| `activity_attachment` | `id BIGINT PK identity`; `activity_id BIGINT! FK→activity.id ON DELETE CASCADE`; `created_by BIGINT! FK→"User".id`; `filename TEXT!`; `content_type TEXT!`; `file_size BIGINT! CK 1..20971520`; `object_key TEXT! UQ`; `created_at TIMESTAMPTZ! DF current_timestamp`; `period_id BIGINT? FK→activity_period.id ON DELETE CASCADE` | `(activity_id,id)`, `(period_id,id)`. |
| `activity_period` | `id BIGINT PK identity`; `activity_id BIGINT! FK→activity.id ON DELETE CASCADE`; `name TEXT!`; `registration_begin TIMESTAMPTZ!`; `registration_end TIMESTAMPTZ! CK end>=begin`; `time_begin TIMESTAMPTZ!`; `time_end TIMESTAMPTZ! CK end>begin`; `capacity INTEGER! CK >0`; `location TEXT! DF ''` | `(activity_id,id)`. |
| `activity_period_class_allocation` | `period_id BIGINT! PK-part/FK→activity_period.id ON DELETE CASCADE`; `class_id BIGINT! PK-part/FK→class.id ON DELETE CASCADE`; `capacity INTEGER! CK >0` | Composite PK `(period_id,class_id)`; PK index serves both key columns in this order. |
| `user_notification` | `id BIGINT PK identity`; `user_id BIGINT! FK→"User".id ON DELETE CASCADE`; `event_key TEXT!`; `related_activity_id BIGINT? FK→activity.id ON DELETE CASCADE`; `title TEXT!`; `message TEXT!`; `target_url TEXT!`; `created_at TIMESTAMPTZ! DF current_timestamp`; `read_at TIMESTAMPTZ?` | Unique `(user_id,event_key)`; `(user_id,created_at DESC,id DESC)`. |

## 3. Quan hệ được khai báo

Các FK chính: `User→role`; `major→faculty`; `lecturer→faculty,User`; `class→major,lecturer`; `student→class,User`; `class_year→class,school_year`; `trainingpoint→student,school_year`; `user_post→User,post`; `activity→User,school_year`; `activity_registration→student,activity,activity_period`; `evidence→activity_registration`; `address_detail→address`; `address_activity→activity,address_detail`; `permission_detail→permission`; `user_permission→User,permission`; `evidence_review→evidence,User`; `evidence_upload→evidence,User`; `activity_attachment→activity,User,activity_period`; `activity_period→activity`; `activity_period_class_allocation→activity_period,class`; `user_notification→User,activity`; cùng nhóm plural `users→roles,classes,students` và `students→classes`.

Các PK tổ hợp: `class_year(idclass,idyear)`, `user_post(iduser,idpost)`, `address_activity(idactivity,idadd_detail)`, `user_permission(iduser,idpermission)`, `activity_period_class_allocation(period_id,class_id)`. Không có enum/custom type trong DDL đã khảo sát; status/state phần lớn là integer/text không có CHECK.

## 4. Index được khai báo trong source

- PK/UNIQUE tạo index ngầm: các khóa chính, `"User".email`, `roles.code`, `users.username/email/student_id`, `evidence_upload(created_by,request_key)`, `activity_attachment.object_key`, `user_notification(user_id,event_key)`.
- `students(class_code)` — migration legacy plural.
- `users(role_id)`, `users(class_code)` — migration legacy plural.
- `evidence_review(evidence_id,id DESC)`, `evidence(idacregis)`, `evidence(status,submitat ASC NULLS LAST,id)`.
- `activity_attachment(activity_id,id)`, `activity_attachment(period_id,id)`.
- `activity_period(activity_id,id)`, `activity_registration(period_id,status)`.
- `user_notification(user_id,created_at DESC,id DESC)`.

PostgreSQL không tự tạo index cho mọi FK. Source không khai báo index riêng cho một số đường join thường thấy như `student(iduser/idclass)`, `activity_registration(idstudent/idactivity)`, `evidence(idacregis)` đã có, `class(idmajor/idlecturer)`, `major(idfaculty)`, `activity(iduser/school_year_id)`. Trước khi thêm index cần kiểm tra catalog và `EXPLAIN (ANALYZE, BUFFERS)` trên dữ liệu đại diện; audit này chưa có runtime hoặc thống kê truy vấn.

## 5. Đối chiếu model và nghiệp vụ

- Go models phần lớn ánh xạ các bảng singular/quoted như `"User"`, `student`, `class`, `activity`, `activity_registration`, `evidence`; DTO/report structs không phải bảng.
- Một số cột được thêm bằng migrations không thể hiện trong model tương ứng (ví dụ các trường mới trên `student`, `activity`, `evidence`). Điều đó không chứng minh lỗi runtime nếu truy vấn dùng raw SQL/DTO, nhưng làm schema drift khó phát hiện.
- `app_migrations` được dùng để ghi dấu migration evidence/object-storage. Các migration khác `CREATE/ALTER ... IF NOT EXISTS` không có một version registry thống nhất.
- Schema có cả `classes/students/users/roles` plural và `class/student/"User"/role` singular; chúng là các bảng độc lập, không phải alias.
- MinIO chứa object file; database giữ metadata/object key. Quan hệ MinIO không thể là FK PostgreSQL.
- Phân công reviewer theo scope hiện suy ra từ `activity_registration`, activity settings và vai trò/lớp trong truy vấn; không thấy bảng assignment reviewer độc lập trong source.

## 6. Dữ liệu và metadata chưa thể xuất

| Thuộc tính | Kết quả |
|---|---|
| Tổng số bảng runtime | Chưa xác minh; chỉ `public.activity` được truy vấn từ catalog. |
| `public.activity` | Đã truy vấn runtime: 15 hàng, 16 cột, 5 constraints, 1 index. Toàn bộ cấu trúc và hàng dữ liệu được xuất tại [`../activities_table_export.json`](../activities_table_export.json). |
| Các bảng khác: số hàng | Chưa xác minh. |
| Kích thước bảng/index | Chưa xác minh; cần `pg_total_relation_size` trên server. |
| Comment bảng/cột | Source không khai báo comment DB trong các migrations đã khảo sát; catalog runtime chưa đọc. |
| Thời điểm tạo bảng | Không được PostgreSQL lưu mặc định; chỉ có thể suy luận từ migration/log triển khai, không thể xác nhận từ schema. |
| Orphan rows / duplicate data / trạng thái ngoài miền | Chưa kiểm tra dữ liệu thật; cần SELECT an toàn trên DB read-only. |

## 7. File liên quan

- DDL nguồn/tái dựng: [`database_schema.sql`](database_schema.sql)
- ERD source-defined: [`database_erd.dbml`](database_erd.dbml)
- Phát hiện: [`database_audit_issues.md`](database_audit_issues.md)
- Đề xuất: [`database_improvement_proposal.md`](database_improvement_proposal.md)
- ERD mục tiêu: [`database_proposed_erd.dbml`](database_proposed_erd.dbml)
