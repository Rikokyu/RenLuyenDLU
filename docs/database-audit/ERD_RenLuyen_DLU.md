# ERD cơ sở dữ liệu Rèn Luyện DLU

Sơ đồ thể hiện các bảng nghiệp vụ chính theo tên vật lý trong PostgreSQL (tên không đặt trong dấu ngoặc kép được PostgreSQL chuyển thành chữ thường). Các đường nối là quan hệ FK trong migration/source. `"User"` là bảng có phân biệt hoa thường; sơ đồ gọi là `USER_ACCOUNT` để tránh nhầm với từ khóa.

## 1. Nghiệp vụ chính

```mermaid
erDiagram
    ROLE o|--o{ USER_ACCOUNT : idrole
    USER_ACCOUNT o|--o{ LECTURER : iduser
    USER_ACCOUNT o|--o{ STUDENT : iduser
    FACULTY o|--o{ MAJOR : idfaculty
    FACULTY o|--o{ LECTURER : idfaculty
    MAJOR o|--o{ CLASS : idmajor
    LECTURER o|--o{ CLASS : idlecturer
    CLASS o|--o{ STUDENT : idclass
    CLASS ||--o{ CLASS_YEAR : idclass
    SCHOOL_YEAR ||--o{ CLASS_YEAR : idyear
    STUDENT o|--o{ TRAININGPOINT : idstudent
    SCHOOL_YEAR o|--o{ TRAININGPOINT : idyear
    USER_ACCOUNT o|--o{ ACTIVITY : iduser
    SCHOOL_YEAR o|--o{ ACTIVITY : school_year_id
    ACTIVITY ||--o{ ACTIVITY_PERIOD : activity_id
    ACTIVITY_PERIOD ||--o{ PERIOD_CLASS_ALLOCATION : period_id
    CLASS ||--o{ PERIOD_CLASS_ALLOCATION : class_id
    STUDENT o|--o{ ACTIVITY_REGISTRATION : idstudent
    ACTIVITY o|--o{ ACTIVITY_REGISTRATION : idactivity
    ACTIVITY_PERIOD o|--o{ ACTIVITY_REGISTRATION : period_id
    ACTIVITY_REGISTRATION o|--o{ EVIDENCE : idacregis
    EVIDENCE ||--o| EVIDENCE_UPLOAD : evidence_id_pk
    EVIDENCE ||--o{ EVIDENCE_REVIEW : evidence_id
    USER_ACCOUNT ||--o{ EVIDENCE_REVIEW : reviewer_id
    ACTIVITY ||--o{ ACTIVITY_ATTACHMENT : activity_id
    ACTIVITY_PERIOD o|--o{ ACTIVITY_ATTACHMENT : period_id
    USER_ACCOUNT ||--o{ ACTIVITY_ATTACHMENT : created_by
    USER_ACCOUNT ||--o{ USER_NOTIFICATION : user_id
    ACTIVITY o|--o{ USER_NOTIFICATION : related_activity_id

    ROLE {
        bigint id PK
        text name
        integer status
    }
    USER_ACCOUNT {
        bigint id PK
        text email UK
        bigint idrole FK
        text responsiblefaculty
    }
    FACULTY {
        bigint id PK
        text faculty_code
        text name
    }
    MAJOR {
        bigint id PK
        text major_code
        bigint idfaculty FK
    }
    LECTURER {
        bigint id PK
        text lecturer_code
        bigint idfaculty FK
        bigint iduser FK
    }
    CLASS {
        bigint id PK
        text class_code
        bigint idmajor FK
        bigint idlecturer FK
    }
    STUDENT {
        bigint id PK
        text student_code
        bigint idclass FK
        bigint iduser FK
        text academic_status
    }
    SCHOOL_YEAR {
        bigint id PK
        text year
        integer semester
    }
    CLASS_YEAR {
        bigint idclass PK
        bigint idyear PK
        integer status
    }
    TRAININGPOINT {
        bigint id PK
        bigint idstudent FK
        bigint idyear FK
        integer lastscore
        integer status
    }
    ACTIVITY {
        bigint id PK
        text activity_code
        text title
        timestamp timebegin
        timestamp timeend
        integer slot
        integer status
        bigint iduser FK
        bigint school_year_id FK
        text activity_category
    }
    ACTIVITY_PERIOD {
        bigint id PK
        bigint activity_id FK
        text name
        timestamptz registration_begin
        timestamptz registration_end
        timestamptz time_begin
        timestamptz time_end
        integer capacity
    }
    PERIOD_CLASS_ALLOCATION {
        bigint period_id PK
        bigint class_id PK
        integer capacity
    }
    ACTIVITY_REGISTRATION {
        bigint id PK
        bigint idstudent FK
        bigint idactivity FK
        bigint period_id FK
        timestamp registeredat
        integer status
    }
    EVIDENCE {
        bigint id PK
        bigint idacregis FK
        timestamp submitat
        text data
        integer status
        text rejection_reason
    }
    EVIDENCE_UPLOAD {
        bigint evidence_id PK
        bigint created_by FK
        text filename
        text mime_type
        text object_key
        jsonb additional_images
    }
    EVIDENCE_REVIEW {
        bigint id PK
        bigint evidence_id FK
        bigint reviewer_id FK
        integer previous_status
        integer new_status
        text reason
        timestamptz reviewed_at
    }
    ACTIVITY_ATTACHMENT {
        bigint id PK
        bigint activity_id FK
        bigint period_id FK
        bigint created_by FK
        text object_key UK
    }
    USER_NOTIFICATION {
        bigint id PK
        bigint user_id FK
        bigint related_activity_id FK
        text event_key
        timestamptz created_at
        timestamptz read_at
    }
```

`USER_ACCOUNT` tương ứng bảng PostgreSQL `"User"`. `PERIOD_CLASS_ALLOCATION` tương ứng `activity_period_class_allocation`. `EVIDENCE_UPLOAD.evidence_id` vừa là PK vừa là FK, nên mỗi evidence có tối đa một bản ghi metadata upload. Tệp thật được lưu trong MinIO; ERD chỉ thể hiện khóa object trong database.

## 2. Bảng phụ trợ và bộ bảng legacy

```mermaid
erDiagram
    USER_ACCOUNT ||--o{ USER_POST : iduser
    POST ||--o{ USER_POST : idpost
    ADDRESS o|--o{ ADDRESS_DETAIL : idaddress
    ACTIVITY ||--o{ ADDRESS_ACTIVITY : idactivity
    ADDRESS_DETAIL ||--o{ ADDRESS_ACTIVITY : idadd_detail
    PERMISSION o|--o{ PERMISSION_DETAIL : idpermission
    USER_ACCOUNT ||--o{ USER_PERMISSION : iduser
    PERMISSION ||--o{ USER_PERMISSION : idpermission

    CLASSES ||--o{ STUDENTS : class_code
    ROLES ||--o{ USERS : role_id
    CLASSES o|--o{ USERS : class_code
    STUDENTS o|--o| USERS : student_id

    POST {
        bigint id PK
        text name
        integer status
    }
    USER_POST {
        bigint iduser PK
        bigint idpost PK
    }
    ADDRESS {
        bigint id PK
        text number
        text street
        text ward
        text district
        text city
    }
    ADDRESS_DETAIL {
        bigint id PK
        bigint idaddress FK
        text building
        text note
    }
    ADDRESS_ACTIVITY {
        bigint idactivity PK
        bigint idadd_detail PK
    }
    PERMISSION {
        bigint id PK
        text name
    }
    PERMISSION_DETAIL {
        bigint id PK
        bigint idpermission FK
        text actionname
        text actioncode
        boolean checkaction
    }
    USER_PERMISSION {
        bigint iduser PK
        bigint idpermission PK
        boolean licensed
    }
    APP_MIGRATIONS {
        text name PK
        timestamptz applied_at
    }
    CLASSES {
        text code PK
        text faculty
        text academic_year
    }
    STUDENTS {
        text student_id PK
        text class_code FK
        text first_name
        text last_name
    }
    ROLES {
        bigint id PK
        text code UK
        text name
    }
    USERS {
        bigint id PK
        bigint role_id FK
        text class_code FK
        text student_id FK, UK
        text username UK
        text email UK
    }
```

Các bảng `classes`, `students`, `roles`, `users` là một bộ legacy riêng, khác với `class`, `student`, `role`, `"User"`; không nên gộp hai nhóm trên sơ đồ thành cùng một bảng. `app_migrations` không có quan hệ FK. Những kết nối của nó với phần còn lại không được suy luận.

## 3. Lưu ý về lực lượng quan hệ

Đường nối thể hiện FK, không phải mọi quy tắc duy nhất nghiệp vụ. Ví dụ, FK `activity_registration.idstudent` không có UNIQUE ở DDL source, vì vậy ERD thể hiện một sinh viên có thể có nhiều dòng đăng ký; database chưa tự bảo đảm chỉ một đăng ký trên mỗi hoạt động/đợt. `student.iduser` cũng chưa có UNIQUE nên quan hệ trong database là một-nhiều, dù nghiệp vụ có thể kỳ vọng một hồ sơ sinh viên cho một tài khoản.

## 4. Mức độ xác minh

`public.activity` đã được đọc trực tiếp từ PostgreSQL bằng transaction `READ ONLY`; cấu trúc và 15 bản ghi được lưu tại [`activities_table_export.json`](../activities_table_export.json). Các bảng còn lại trong sơ đồ được dựng từ migration SQL/Go và chưa được so sánh với catalog database đang chạy. Bản DBML đầy đủ nằm tại [`database_erd.dbml`](database_erd.dbml).
