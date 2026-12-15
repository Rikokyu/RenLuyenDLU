# Database audit — Rèn Luyện DLU

## Phạm vi và giới hạn xác minh

Đợt audit này chỉ đọc source code/cấu hình và thực hiện một truy vấn PostgreSQL chỉ đọc. Không chạy container, migration, seed, hoặc lệnh ghi lên PostgreSQL. Trong môi trường audit không có `docker`, `psql` hay `pg_dump`; backend Go driver kết nối được endpoint `localhost:5434` và xác minh riêng `public.activity` (15 hàng, 16 cột, 5 constraints, 1 index) trong transaction `READ ONLY`. Không xác minh được container identity; endpoint/schema của các bảng còn lại, kích thước, dữ liệu mồ côi và các bảng khác vẫn chưa được kiểm tra runtime.

Các tài liệu dưới đây là **đối chiếu schema được khai báo trong source** (SQL bootstrap/migration và migration Go lúc khởi động) với model/repository. Chúng không phải bản dump đã xác minh từ database đang chạy. Mọi số lượng bản ghi/dung lượng/thời điểm tạo đều ghi là chưa xác minh; PostgreSQL không lưu thời điểm tạo bảng mặc định.

## Tệp

- `database_schema_report.md`: catalog bảng/cột, ràng buộc, index và đối chiếu source.
- `database_schema.sql`: DDL tái dựng từ source để tham khảo, không phải file dump và không được chạy như migration.
- `database_erd.dbml`: ERD theo ràng buộc được khai báo trong source; không tự vẽ FK suy luận.
- `database_audit_issues.md`: phát hiện, mức độ, bằng chứng và hướng xử lý.
- `database_improvement_proposal.md`: đề xuất cải tiến, chưa áp dụng.
- `database_proposed_erd.dbml`: ERD mục tiêu đề xuất, tách biệt với schema hiện có.
- `../activities_table_export.json`: schema constraints/index và toàn bộ dữ liệu của `public.activity` đã đọc trực tiếp từ database ở chế độ chỉ đọc.

## Cách xác minh bản database đang chạy

Trên máy có quyền truy cập PostgreSQL, dùng tài khoản chỉ đọc và xuất `pg_dump --schema-only` cùng các truy vấn `information_schema`/`pg_catalog` để xác minh PK/FK/check/index/comment. Thống kê hàng và dung lượng cần lấy riêng bằng truy vấn `SELECT`. Không đưa dữ liệu sinh viên, thông tin xác thực hay password hash vào báo cáo. So sánh DDL đó với các migration sau đó mới được đổi nhãn “source-defined” sang “runtime-verified”.

## Nguồn đã khảo sát

`docker-compose.yml`, `backend/internal/config/config.go`, `backend/internal/app/*.go`, `database/migrations/*.sql`, `database/backup/renluyen_dlu_demo.sql`, `backend/internal/model/*.go`, `backend/internal/repository/*.go` và các truy vấn trong handler/service. Không đọc nội dung file `.env` hoặc các biến bí mật.
