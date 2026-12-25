# Đề xuất cải tiến Database — chưa áp dụng

Đây là phương án mục tiêu, không phải migration đã chạy. Trước khi thay đổi cần có schema-only dump, backup, thống kê duplicate/orphan, xác nhận quy tắc nghiệp vụ và kế hoạch rollback.

## 1. Nguồn dữ liệu chuẩn

1. Chốt bộ bảng chính hiện backend dùng: `"User"`, `role`, `faculty`, `major`, `lecturer`, `class`, `student`, `activity`, `activity_period`, `activity_registration`, `evidence`, `evidence_upload`, `evidence_review`.
2. Kiểm tra `classes/students/roles/users` plural và các bảng legacy như `Address`, `Post`, `Permission` trong runtime; lập mapping/dữ liệu cần giữ. Chỉ archive sau khi xác minh không còn consumer, FK, report hoặc lịch sử cần bảo tồn.
3. Tách bootstrap schema, migration versioned và demo seed. Loại `DROP ... CASCADE` khỏi đường triển khai thông thường; seed demo chỉ chạy rõ ràng trong dev.
4. Dùng một công cụ migration/version registry xuyên suốt, có kiểm tra checksum và thứ tự deploy; không phụ thuộc init scripts cho volume mới.

## 2. Giữ, chỉnh, bổ sung

| Hạng mục | Đề xuất | Lý do / tác động |
|---|---|---|
| User/profile | Giữ một bảng tài khoản `app_user` (đổi tên chỉ trong migration có kế hoạch) và profile sinh viên/giảng viên riêng; role code ổn định, email chuẩn hóa. | Tránh hai hệ users/roles và ràng buộc scope bằng chuỗi khoa. Cần map IDs và giữ tương thích API. |
| Cơ cấu trường | Giữ Faculty–Major–Class–Student; thêm FK `responsible_faculty_id`; quyết định quan hệ GVCN và lớp theo niên khóa/học kỳ. | Tham chiếu khoa ổn định, không dùng tên khoa tự do. |
| Activity | Giữ activity + periods + class allocations; thêm unique activity code và CHECK domain/status khi dữ liệu được làm sạch. | Hỗ trợ nhiều đợt và phân bổ theo lớp như source hiện tại. |
| Registration | Chọn invariant duy nhất dựa trên nghiệp vụ: một đăng ký/sinh viên/đợt hoặc một đăng ký/sinh viên/hoạt động; thêm UNIQUE phù hợp. | DB bảo vệ chống trùng cả khi có nhiều writer; có thể cần xử lý duplicate cũ trước. |
| Evidence | Giữ evidence riêng với file metadata; mô hình submission/version nếu cho nộp lại nhiều lần; giữ review history bất biến. | Làm rõ một đăng ký có một hay nhiều phiên bản minh chứng; không trộn trạng thái đăng ký và duyệt minh chứng. |
| Reviewer assignment | Nếu cần phân công tường minh, thêm `activity_reviewer_assignment(activity_id, class_id, reviewer_user_id, assigned_by, created_at, active)` với FK và unique phù hợp. | Hiện scope được suy ra từ role/activity/class; bảng mới tạo auditability và quản trị giao việc. Chỉ triển khai khi nghiệp vụ yêu cầu. |
| Training score | Xác định score snapshot/history theo student + school year/semester; CHECK miền điểm; lưu nguồn/actor/thời điểm quyết định. | DDL hiện lưu nhiều score columns nhưng không thể hiện duy nhất/kỳ hạn xử lý. Không áp đặt giới hạn điểm nếu chưa có quy chế. |
| Files | Giữ MinIO object key/sha256/size/mime metadata, unique object key; xử lý object/database bằng retry/outbox hoặc reconciliation. | DB FK không thể bảo đảm object tồn tại trong MinIO. |
| Notifications/audit | Giữ in-app notification; nếu cần truy vết nghiệp vụ, thêm audit log append-only với actor/entity/action/time và metadata đã lọc nhạy cảm. | Notification hiện không phải audit trail; không ghi secret hoặc nội dung nhạy cảm không cần thiết. |
| Permissions | Hoặc dùng role-based authorization trong code làm nguồn chuẩn và bỏ phần bảng quyền không dùng; hoặc triển khai role-permission/scope thực sự. | Hiện schema `user_permission` và runtime role checks không cùng mô hình. |

## 3. Ràng buộc/index theo truy vấn

- Sau kiểm tra dữ liệu, cân nhắc unique mã `student_code`, `class_code`, `activity_code`, `faculty_code`, `major_code`, `lecturer_code`.
- Thêm unique registration theo invariant đã chốt; unique `(student_id, school_year_id[, semester])` cho training score chỉ khi không cần nhiều phiên bản.
- Thêm CHECK miền cho `activity.status`, `registration.status`, `evidence.status`, `trainingpoint.status/score` sau khi map mọi giá trị hiện hữu.
- Đánh giá index cho `student(iduser)`, `student(idclass)`, `activity_registration(idstudent,idactivity)`, `class(idmajor,idlecturer)`, `major(idfaculty)`, `activity(iduser,school_year_id)` bằng `EXPLAIN`; giữ index sort/filter hiện hữu nếu truy vấn chứng minh dùng.
- Tránh index trùng với prefix/cùng thứ tự hoặc index trên dữ liệu ít chọn lọc nếu không có bằng chứng hiệu năng.

## 4. Kế hoạch migration an toàn

1. Lấy schema-only dump và catalog snapshot read-only; đo dung lượng; backup dữ liệu và thử restore.
2. Lập báo cáo duplicate/orphan/invalid status (SELECT); chốt quy tắc với chủ nghiệp vụ.
3. Tạo migration additive: cột/FK/index mới có thể nullable trước; backfill theo batch; kiểm chứng đối soát.
4. Chuyển code đọc/ghi sang schema chuẩn, chạy dual-read/compare nếu cần; không ghi song song thiếu cơ chế chống lệch.
5. Thêm UNIQUE/CHECK/FK sau khi dữ liệu sạch; đặt lock/timeouts và lịch deploy phù hợp.
6. Chỉ archive/drop bảng cũ trong migration riêng sau thời gian xác nhận, có backup/rollback và phê duyệt triển khai.
7. Kiểm tra health, API, quyền, report và theo dõi lỗi; cập nhật ERD/model/DTO/tài liệu.

## 5. Thứ tự ưu tiên

**P0:** xác minh runtime schema và tránh chạy bootstrap có DROP trên volume đang có dữ liệu.  
**P1:** hợp nhất nguồn dữ liệu plural/singular; migration versioned; FK/unique cho đăng ký và IDs.  
**P2:** trạng thái và điểm có CHECK; scope khoa dạng FK; reviewer assignment nếu nghiệp vụ cần.  
**P3:** tối ưu index dựa trên truy vấn/EXPLAIN và dọn legacy sau xác minh.
