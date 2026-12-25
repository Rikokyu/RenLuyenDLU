# Báo cáo kiểm thử toàn hệ thống — Rèn Luyện DLU

**Ngày kiểm thử:** 20/12/2026 (cập nhật cuối ngày)
**Môi trường:** QA Compose cô lập còn chạy; API `http://localhost:8181`, PostgreSQL 15, MinIO `http://localhost:9102` (console `9103`). Frontend Vite `http://localhost:5173` được mở tạm để kiểm tra UI và đã dừng sau đó.
**Phạm vi dữ liệu:** dùng fixture synthetic và QA database riêng; không sửa stack phát triển. Ngoài 1.000 GET đọc concurrency 50, đã chạy thêm một burst 300 đăng ký đồng thời và kiểm thử upload khi MinIO ngừng hoạt động.

> **Trạng thái mới nhất:** người dùng chọn Chrome và giữ mục tiêu 500 ms. Pool DB đã được giới hạn; 300/300 đăng ký đồng thời thành công, nhưng p95 là 2.287 ms nên chưa đạt mục tiêu hiệu năng. Khi MinIO mất kết nối, API trả 503 trong khoảng 10 giây, không ghi metadata; retry cùng request key sau khi khôi phục thành công. Vì vậy **chưa đủ điều kiện nghiệm thu NFR**. Chrome đã được chọn nhưng hệ điều hành/phiên bản/thiết bị chưa chốt; hiện mới xác minh UI trên browser tích hợp. Kết quả cũ ở các mục 1–12 là lịch sử/baseline; mục 14 là ảnh chụp tạm thời trước khi QA stack được khởi chạy và đã được mục 15 cập nhật.

## 1. Kết luận điều hành

**Kết luận nghiệm thu hiện tại: Chưa đủ điều kiện nghiệm thu.**

Các lỗi baseline về login timeout, CORS wildcard, ảnh và phân quyền đã được kiểm tra/sửa hoặc xác minh lại trên QA hiện tại. Backend/API theo role, PostgreSQL, MinIO, luồng minh chứng, race, CORS, backup/restore PostgreSQL và MinIO, restart dịch vụ và tải đọc đều đã chạy. Kiểm thử mới xử lý tình huống MinIO outage và khắc phục lỗi cạn kết nối DB; tuy nhiên burst 300 đăng ký chưa đạt p95 500 ms nên chưa thể ký nghiệm thu NFR. Người dùng xác nhận Google login hoạt động.

### Thống kê baseline ban đầu (không phải số liệu hiện tại)

| Nhóm | Tổng | PASS | FAIL | BLOCKED/SKIP |
|---|---:|---:|---:|---:|
| Test tự động Go và Node | 118 | 106 | 0 | 12 |
| Smoke/kiểm tra tĩnh thủ công (các nhóm bên dưới) | 15 | 10 | 5 | 0 |
| **Tổng** | **133** | **116** | **5** | **12** |

Pass rate tổng hợp theo công thức yêu cầu: **116 / (116 + 5) = 95,87%**. Tỷ lệ này không bao gồm 12 test bị bỏ qua; không nên hiểu là 95,87% chức năng nghiệp vụ đã đạt nghiệm thu, vì nhiều luồng chưa thể chạy an toàn trong môi trường hiện tại.

## 2. Hệ thống và phạm vi khảo sát

### Module phát hiện

- Xác thực, hồ sơ và đổi mật khẩu.
- Quản lý tài khoản, sinh viên, lớp và quyền.
- Hoạt động, đợt hoạt động, đăng ký và tham gia.
- Minh chứng, tải tệp và quy trình duyệt.
- Dashboard, báo cáo, thống kê và xuất báo cáo.
- Thông báo và API tích hợp.
- PostgreSQL và MinIO.

Các nhóm vai trò thể hiện trong mã nguồn: `ADMIN`, `STUDENT_AFFAIRS_ASSISTANT`, `HOMEROOM_TEACHER`, `CLASS_OFFICER`, `STUDENT`. Đã kiểm tra unit test về quyền theo vai trò và một số route quản trị; **chưa lập được ma trận quyền đầy đủ cho từng endpoint và từng dữ liệu thực tế**.

### Cách kiểm thử

- `go test ./...`, `go test -json ./...`, `go vet ./...`.
- `npm run build`, `node --test src/utils/reportExport.test.js`.
- Smoke test HTTP cho health check, Swagger/OpenAPI, endpoint cần đăng nhập, token giả và CORS.
- Duyệt các route giao diện bằng Chromium; đo tràn ngang ở 4 kích thước màn hình.
- Truy vấn PostgreSQL chỉ đọc để đếm bản ghi, kiểm tra ràng buộc, orphan và một số khóa nghiệp vụ.
- Không gửi request CRUD, không tải lên tệp, không thay đổi trạng thái nghiệp vụ.

## 3. Kết quả kiểm thử

### 3.1 Tự động hóa và build

| ID | Hạng mục | Kết quả |
|---|---|---|
| AUTO-GO | `go test ./...` trong `backend` | **PASS** — 104 test event pass, 12 skip, 0 fail. |
| AUTO-NODE | `node --test src/utils/reportExport.test.js` | **PASS** — 2 pass, 0 fail. |
| BUILD-FE | `npm run build` trong `frontend` | **PASS có cảnh báo** — Vite build thành công; chunk JavaScript lớn hơn 500 kB, trong đó bundle ExcelJS khoảng 937 kB trước gzip. |
| STATIC-GO | `go vet ./...` | **FAIL** — self-assignment tại `backend/internal/handler/activity_data_export_handler.go:244`. |

12 test Go bị skip vì thiếu `TEST_DATABASE_URL` và `MINIO_TEST_ENDPOINT`; do đó test tích hợp PostgreSQL/MinIO không được xác nhận trong lần chạy này. Frontend không khai báo script `test` hoặc `lint`; chỉ có test Node hiện hữu được chạy trực tiếp.

### 3.2 Smoke test API và xác thực

| ID | Kịch bản | Kết quả |
|---|---|---|
| API-HEALTH | `GET /health`, `GET /ping`, `GET /swagger/openapi.json` trên cổng 8081 | **PASS** — HTTP 200; `/ping` báo database connected; OpenAPI mô tả 45 operations. |
| API-AUTH-01 | Gọi `/auth/me`, dashboard, quản lý sinh viên và student-evidences không token | **PASS** — cả 4 endpoint trả HTTP 401. |
| API-AUTH-02 | Gọi `/auth/me` với token giả/hỏng | **PASS** — HTTP 401. |
| API-AUTH-03 | Đăng nhập bằng JSON hợp lệ với username không tồn tại | **FAIL — BUG-AUTH-001** — client không nhận phản hồi sau 25 giây; log backend ghi HTTP 500 sau 17,97 giây. Truy vấn đọc tương đương trong PostgreSQL mất 26,14 giây. Mong đợi là từ chối nhanh bằng HTTP 401. |
| API-CORS | OPTIONS preflight từ `http://localhost:5173` | **FAIL — BUG-CORS-001** — trả 204, nhưng đồng thời có `Access-Control-Allow-Origin: *` và `Access-Control-Allow-Credentials: true`. Chưa thử luồng credentialed cross-origin hoàn chỉnh trên browser. |

Không có tài khoản kiểm thử riêng được cấp để xác nhận đăng nhập thành công. Vì vậy đăng nhập hợp lệ, duy trì phiên và logout được ghi nhận **NOT TESTED**; lỗi login nêu trên vẫn là lỗi thực tế đối với trường hợp thông tin không hợp lệ.

### 3.3 Giao diện và khả năng sử dụng

Các route `/dashboard`, `/activities`, `/evidence/student`, `/reports`, `/profile`, `/manager`, `/activities/ended` trả trang SPA HTTP 200 và nội dung tương ứng được render. Đây là xác nhận điều hướng/render cơ bản, **không đồng nghĩa các thao tác nghiệp vụ trên các trang đã đạt**.

| Kích thước viewport | Tràn ngang |
|---|---|
| 1920 × 1080 | Không |
| 1366 × 768 | Không |
| 768 × 1024 | Không |
| 390 × 844 | Không |

**BUG-ACTIVITY-IMG-001:** trong khi duyệt danh sách hoạt động, trình duyệt nhận **20 request `GET /api/v1/activities/{id}/image` với HTTP 404**. Chưa xác minh đây là dữ liệu ảnh tùy chọn hay ảnh bị thiếu; cần kiểm tra placeholder/fallback và dữ liệu MinIO. Không kiểm thử hover, keyboard, modal, form submit hoặc các trình duyệt khác.

### 3.4 Database

Database đang chạy PostgreSQL 15.20, có 51 bảng public. Kiểm tra catalog ghi nhận 180 ràng buộc PK/FK/UNIQUE/CHECK ở trạng thái validated.

| Nhóm kiểm tra chỉ đọc | Kết quả |
|---|---|
| Orphan giữa sinh viên–lớp, lớp–ngành, ngành–khoa | 0 bản ghi mồ côi |
| Orphan giữa đăng ký–sinh viên/hoạt động, minh chứng–đăng ký | 0 bản ghi mồ côi |
| Orphan giữa tham gia–đợt hoạt động/sinh viên, minh chứng mới–tham gia | 0 bản ghi mồ côi |
| Trùng mã sinh viên, mã hoạt động, cặp đăng ký sinh viên–hoạt động | 0 nhóm trùng |

Đếm nhanh dữ liệu: 602 sinh viên, 10 lớp, 1 khoa, 21 hoạt động, 2.134 đăng ký, 1.230 minh chứng theo schema cũ, 21 đợt hoạt động, 2.634 lượt tham gia và 1.232 minh chứng theo schema mới. Schema có cả các họ bảng tên cũ/mới như `student`/`students`, `activity`/`activities`, `evidence`/`evidences`; sự đồng bộ nghiệp vụ giữa các họ bảng **chưa được kiểm chứng**.

Không thử transaction rollback, insert/update/delete, unique violation hoặc cập nhật đồng thời vì không có database test riêng. Các thống kê trên không chứng minh tính đúng đắn của số liệu Dashboard.

### 3.5 Hiệu năng và tương thích

- 10 request tuần tự tới `/health`: **23–27 ms**, trung bình **23,9 ms** trong môi trường local. Đây chỉ là health endpoint, không phải benchmark nghiệp vụ hoặc tải đồng thời.
- Truy vấn phục vụ xác thực là vấn đề hiệu năng thực tế: truy vấn tương đương mất **26,14 giây**; login API timeout và backend ghi 500. Chưa phân tích execution plan hoặc thử tải.
- Chỉ kiểm tra Chromium. Firefox, Edge/Safari, mất mạng, API chậm, phiên hết hạn và độ ổn định dài hạn: **NOT TESTED**.

## 4. Bug và vấn đề cần xử lý

### BUG-AUTH-001 — Đăng nhập sai thông tin bị treo/HTTP 500

- **Module:** Xác thực / API / truy vấn PostgreSQL.
- **Mô tả:** API login không hoàn tất đúng hạn với username không tồn tại.
- **Điều kiện:** Backend local đang chạy, database connected.
- **Tái hiện:** `POST http://localhost:8081/api/v1/auth/login` với `{"username":"__qa_nonexistent__","password":"invalid"}`.
- **Mong đợi:** HTTP 401 trong thời gian ngắn, không làm request treo.
- **Thực tế:** Client timeout sau 25 giây; log Gin ghi HTTP 500 sau 17,97 giây. Truy vấn đọc cùng logic mất 26,14 giây.
- **Severity / Priority:** **HIGH / P1**.
- **Bằng chứng:** response timeout; log backend `POST "/api/v1/auth/login"` trả 500; truy vấn PostgreSQL đo thời gian 26,14 giây.
- **Trạng thái:** Open; cần kiểm tra plan và tối ưu truy vấn xác thực trước khi nghiệm thu. Không thay đổi dữ liệu để kiểm thử.

### BUG-CORS-001 — CORS wildcard đi cùng credentials

- **Module:** API / cấu hình bảo mật.
- **Mô tả:** API phát đồng thời `Access-Control-Allow-Origin: *` và `Access-Control-Allow-Credentials: true`.
- **Điều kiện:** Backend local.
- **Tái hiện:** gửi OPTIONS preflight với Origin `http://localhost:5173`.
- **Mong đợi:** cấu hình origin cụ thể theo môi trường, hoặc không bật credentials nếu dùng wildcard.
- **Thực tế:** preflight 204 với cấu hình trên; browser có thể từ chối request có credential khi origin là wildcard.
- **Severity / Priority:** **LOW / P2**; cấu hình không nhất quán, chưa xác nhận khai thác hay ảnh hưởng thực tế đến luồng đăng nhập.
- **Bằng chứng:** response headers của `/health` và OPTIONS preflight.
- **Trạng thái:** Open; đối chiếu cấu hình `withCredentials` thực tế và giới hạn origin.

### BUG-ACTIVITY-IMG-001 — Request ảnh hoạt động trả 404

- **Module:** Danh sách hoạt động / lưu trữ ảnh.
- **Mô tả:** 20 ảnh hoạt động bị request và trả 404.
- **Điều kiện:** mở route danh sách hoạt động trong trình duyệt.
- **Mong đợi:** ảnh tồn tại hoặc dùng fallback mà không tạo lỗi request lặp.
- **Thực tế:** 20 URL `/api/v1/activities/{id}/image` trả 404; log backend ghi nhận các request tương ứng.
- **Severity / Priority:** **LOW / P2**, cần xác nhận ảnh là tùy chọn hay dữ liệu bắt buộc.
- **Bằng chứng:** network response Playwright và log Gin ngày 20/12/2026.
- **Trạng thái:** Open / cần triage.

### BUG-QUALITY-001 — `go vet` phát hiện self-assignment

- **Module:** Xuất dữ liệu hoạt động.
- **Mô tả:** `query = query` không có tác dụng và làm `go vet` thất bại.
- **Tái hiện:** chạy `go vet ./...` trong `backend`.
- **Severity / Priority:** **LOW / P2**.
- **Bằng chứng:** `internal/handler/activity_data_export_handler.go:244:3: self-assignment of query`.
- **Trạng thái:** Open; chưa sửa theo yêu cầu chỉ kiểm thử.

### DOC-SETUP-001 — Cổng backend trong hướng dẫn không khớp Docker Compose

- **Module:** Hướng dẫn chạy hệ thống.
- **Mô tả:** hướng dẫn README dùng `http://localhost:8080/ping`, trong khi Compose ánh xạ host port `8081:8080`. Kiểm tra `localhost:8080` thất bại; backend thực tế hoạt động tại `localhost:8081`.
- **Severity / Priority:** **LOW / P2**.
- **Trạng thái:** Open.

## 5. Đánh giá theo module

| Module | Trạng thái | Ghi chú |
|---|---|---|
| Build frontend/backend | PARTIAL | Build frontend thành công có cảnh báo bundle; test Go qua. `go vet` lỗi. |
| Xác thực | FAIL | Login invalid bị timeout/500; login hợp lệ và logout chưa xác minh. |
| Phân quyền | PARTIAL | Unit test role và unauthenticated gate pass; chưa test mọi endpoint với mọi actor trên dữ liệu thật. |
| Người dùng/sinh viên/lớp | BLOCKED | Chưa thực hiện CRUD hoặc đối chiếu UI/API/DB do không có DB test riêng. |
| Hoạt động/đợt hoạt động | PARTIAL | Danh sách hiển thị và test unit có; 20 URL ảnh trả 404; chưa test CRUD/đăng ký. |
| Đăng ký/tham gia | BLOCKED | Chưa tạo/hủy đăng ký, không chạy đồng thời hoặc cập nhật trạng thái. |
| Minh chứng | PARTIAL | Test unit và route có; chưa upload, duyệt, từ chối hay xác minh lịch sử trên DB. |
| Dashboard/báo cáo | PARTIAL | Route render và test unit pass; chưa đối chiếu số tổng hợp với dữ liệu thật. |
| Database | PARTIAL | Ràng buộc/orphan/duplicate checks chỉ đọc đạt; rollback, ghi dữ liệu và concurrency chưa test. |
| Hiệu năng | BLOCKED | Chỉ có health smoke; login query chậm; chưa benchmark nghiệp vụ hoặc tải. |
| Responsive | PARTIAL | Không tràn ngang ở 4 viewport Chromium; chưa cross-browser/keyboard/usability đầy đủ. |

## 6. Hạn chế và phần chưa kiểm thử

- Không có staging/QA database tách biệt; vì vậy không chạy các integration test cần `TEST_DATABASE_URL` và không thao tác ghi lên database đang có dữ liệu.
- Không có tài khoản kiểm thử theo từng vai trò để chạy luồng đăng nhập hợp lệ, kiểm tra IDOR, giới hạn theo khoa/lớp và kiểm tra quyền qua API.
- Không thực hiện các luồng xuyên suốt đăng ký → tham gia → nộp minh chứng → duyệt; các thao tác này làm thay đổi dữ liệu.
- Không kiểm thử upload tệp, giới hạn MIME/kích thước trên dịch vụ đang chạy, MinIO lifecycle integration, rollback hoặc concurrent update.
- Không thực hiện pentest chủ động, tải lớn, thử XSS/SQLi trên server đang chạy hoặc kiểm tra HTTPS production.
- UI được mở trong Chromium; không có kết quả về Firefox/Edge/Safari, DevTools trên thiết bị thật, SEO hoặc accessibility audit.

## 7. Khuyến nghị trước nghiệm thu

1. Điều tra và tối ưu truy vấn login; thêm test tích hợp trên PostgreSQL riêng để bảo đảm username không tồn tại trả 401 nhanh, tài khoản đúng đăng nhập được và tài khoản sai không gây 500.
2. Sửa CORS theo allow-list origin của từng môi trường; kiểm thử request browser thực tế với chế độ credentials phù hợp.
3. Xác minh 20 ảnh 404 là dữ liệu tùy chọn hay lỗi đồng bộ MinIO; bổ sung fallback và tránh gọi endpoint khi không có ảnh.
4. Xử lý self-assignment để `go vet ./...` chạy sạch; xem xét tách bundle ExcelJS để giảm chunk.
5. Đồng bộ README với port Compose thực tế.
6. Cấp môi trường QA riêng, dữ liệu seed và tài khoản cho từng vai trò; sau đó chạy đầy đủ integration, CRUD, authorization, file upload, rollback và đối chiếu dashboard.
7. Chạy performance test có giới hạn tải trên staging, ghi p50/p95/p99 cho API nghiệp vụ; không suy rộng từ `/health`.

**Quyết định:** chưa nghiệm thu. Cần xử lý ít nhất BUG-AUTH-001 và hoàn tất các luồng tích hợp/phân quyền trên môi trường QA cô lập trước khi đánh giá lại.

## 8. Cập nhật sau sửa lỗi và kiểm thử bổ sung

### Thay đổi đã thực hiện

- **BUG-AUTH-001:** tra username/MSSV để xác định tối đa một tài khoản trước khi kiểm tra bcrypt; tài khoản không tồn tại thực hiện một phép bcrypt giả để giảm chênh lệch thời gian và trả cùng lỗi thông tin đăng nhập.
- **BUG-CORS-001:** thay wildcard bằng `CORS_ALLOWED_ORIGINS` allow-list; Compose mặc định `http://localhost:5173`, từ chối OPTIONS preflight từ origin không khai báo và cấm wildcard trong cấu hình ứng dụng.
- **BUG-ACTIVITY-IMG-001:** API ảnh trả `204 No Content` khi hoạt động không có ảnh; frontend chuyển sang ảnh đính kèm hoặc ảnh fallback thay vì lỗi 404.
- **BUG-QUALITY-001:** bỏ self-assignment, `go vet ./...` chạy sạch.
- **DOC-SETUP-001:** sửa các URL backend trong README, frontend env mẫu và tài liệu OpenAPI sang cổng host `8081`.

### Kiểm thử lại

| Hạng mục | Kết quả mới nhất |
|---|---|
| `go test ./...` | **PASS** — 109 test events pass, 13 integration events skipped, 0 fail. |
| `go vet ./...` | **PASS**. |
| Frontend Node tests | **PASS** — 4 test, gồm export và nhánh ảnh 204, legacy 404, attachment fallback, lỗi non-404. |
| `npm run build` | **PASS**; vẫn còn cảnh báo bundle ExcelJS lớn hơn 500 kB. |
| `docker compose config --quiet`, `git diff --check` | **PASS**. |
| API payload âm tính | **PASS** — body login sai định dạng trả HTTP 400; các API được kiểm tra không có token trả HTTP 401. |
| CORS, ảnh 204, đăng nhập trên ứng dụng đang chạy | **BLOCKED khi retest runtime** — container backend tiếp tục chạy image cũ. Login với username kiểm thử trên container đó vẫn timeout sau 8 giây, không có response. Image mới đã build, nhưng Compose recreate báo name conflict với container ID không hiển thị trong danh sách; thao tác stop cũng không hoàn tất. Vì vậy không kết luận các lỗi runtime đã được xác nhận hết trên server. |
| Test PostgreSQL đăng nhập với temp tables trong transaction rollback | **BLOCKED** — tiến trình test chờ kết nối DB 138 giây mà không có kết quả; đã dừng đúng tiến trình test. Không dùng lệnh CRUD lên bảng dữ liệu hiện hữu. |

### Trạng thái sau sửa

Các lỗi đã được sửa ở mã nguồn và có kiểm thử tự động phù hợp; tuy nhiên xác nhận runtime của CORS, login và ảnh cần đợi backend container được cập nhật thành công. Không đánh dấu các lỗi đó là **Closed** cho tới khi chạy lại được API trên image mới. Lỗi bundle lớn là cảnh báo hiệu năng chưa xử lý; các luồng nghiệp vụ ghi dữ liệu, phân quyền đa vai trò và tích hợp MinIO/PostgreSQL trên staging vẫn **NOT TESTED/BLOCKED**.

**Kết luận hiện tại:** chưa đủ điều kiện nghiệm thu cho tới khi deploy được backend mới, retest runtime các endpoint đã sửa, và hoàn tất kiểm thử tích hợp trên môi trường QA cô lập.

## 9. Mở rộng kiểm thử các trường hợp chưa bao phủ

### Kiểm thử tự động và độ bao phủ

| Hạng mục | Kết quả |
|---|---|
| `go test -cover ./...` | **PASS** — tất cả package có test chạy thành công; các package cần dịch vụ ngoài vẫn chịu điều kiện skip đã nêu ở phần 8. |
| Coverage handler | **18,6%** statements. |
| Coverage middleware | **32,6%** statements. |
| Coverage repository | **0,7%** statements. |
| Coverage routes | **15,9%** statements. |
| Coverage service | **34,2%** statements. |
| Coverage storage | **26,3%** statements. |
| Packages không có test trực tiếp | `cmd/server`, `internal/app`, `internal/config`, `internal/model` báo **0,0%**; `internal/dto` không có test files. |
| `node --test` trong `frontend` | **PASS** — 4/4 test, 0 fail, 0 skip. |
| `go test -race ./...` | **BLOCKED** — Go yêu cầu CGO, nhưng môi trường hiện tại có `CGO_ENABLED=0` và không tìm thấy compiler C. Đây là giới hạn môi trường, không phải kết quả race test thất bại. |

Coverage trên cho thấy suite hiện có chưa đủ chứng minh các nhánh nghiệp vụ chính. Các tỷ lệ thấp không tự thân chứng minh có lỗi, nhưng cần bổ sung test theo hành vi cho các luồng service/repository, route và xử lý lỗi trước khi nghiệm thu.

### Smoke test runtime bổ sung (chỉ GET)

Từ phiên trình duyệt có role `ADMIN`, gửi GET tuần tự và chỉ ghi nhận status/thời gian; không đọc hoặc lưu nội dung response:

| Endpoint | Kết quả |
|---|---|
| `GET /api/v1/auth/me` | **TIMEOUT** — không phản hồi trong giới hạn 3 giây; request bị hủy phía client. |
| `GET /api/v1/activities` | **TIMEOUT** — không phản hồi trong giới hạn 3 giây; request bị hủy phía client. |
| Các GET tiếp theo trong danh sách | **NOT RUN** — dừng sớm sau hai timeout để tránh tạo thêm tải lên backend/database hiện có. |
| `GET /swagger/openapi.json` từ máy kiểm thử | **TIMEOUT** — không phản hồi trong giới hạn 10 giây. |
| Trạng thái Docker Compose | **BLOCKED** — lệnh kiểm tra trạng thái không trả output trong hơn 40 giây và đã dừng; không thực hiện stop/recreate hoặc xóa container/volume. |

Các timeout xác nhận môi trường runtime hiện không đáp ứng được cả endpoint hồ sơ và danh sách hoạt động trong giới hạn smoke test. Do các request bị hủy ở phía client, chưa thể kết luận backend đã trả mã lỗi nào; không quy timeout này thành lỗi nghiệp vụ cụ thể nếu chưa có log server tương ứng.

### Phạm vi còn bỏ ngỏ và kết luận

Vẫn chưa thể kiểm tra runtime an toàn các nhánh CRUD, phân quyền đa vai trò, upload/MinIO, transaction/rollback, tính đúng đắn báo cáo, tải đồng thời và các trình duyệt khác. Những phép thử này cần staging/QA riêng cùng tài khoản seed cho từng role. Không tiếp tục gửi request nghiệp vụ vào môi trường hiện tại khi các GET cơ bản còn timeout.

**Kết luận sau vòng mở rộng:** giữ nguyên trạng thái **CHƯA ĐỦ ĐIỀU KIỆN NGHIỆM THU**. Suite Go/Node chạy qua ở mức test hiện có, nhưng coverage thấp ở các lớp nghiệp vụ, race test chưa chạy được, và runtime backend tiếp tục không phản hồi các GET cơ bản. Ưu tiên khôi phục backend/DB ổn định trên môi trường QA rồi mới chạy ma trận role và luồng end-to-end.

## 10. Chuẩn bị môi trường QA và xử lý rủi ro migration

### Thay đổi thực hiện

- Thêm `docker-compose.qa.yml` với cổng loopback riêng (`8181`, `5544`, `9102`, `9103`), volume riêng và không dùng `container_name` cố định; stack phát triển và dữ liệu hiện có không bị thay đổi.
- QA khởi tạo schema riêng cùng `database/qa/qa_seed.sql` gồm tài khoản, lớp, hoạt động và đăng ký tổng hợp. Không mount seed mẫu hiện có có thông tin nhận dạng vào QA.
- Thêm `.env.qa.example`, bỏ qua `.env.qa` trong Git và bổ sung hướng dẫn chạy ở `docs/QA.md`.
- Thêm `backend/.dockerignore` để loại các file `.env*` khỏi build context backend.
- **BUG-AUTH-MIGRATION-001:** bỏ logic migration khởi động ghi cùng một mật khẩu mặc định cho mọi tài khoản chưa đổi mật khẩu. Migration giờ chỉ thêm cột còn thiếu; thêm integration regression test xác nhận hash mật khẩu hiện có được giữ nguyên. Hành vi reset hàng loạt trước đây là rủi ro bảo mật/toàn vẹn dữ liệu.
- README đã cập nhật để không còn mô tả sai rằng startup migration đặt lại mật khẩu mặc định.

### Kiểm thử thay đổi

| Hạng mục | Kết quả |
|---|---|
| `go test ./...` | **PASS**; regression test cần PostgreSQL riêng chưa chạy vì chưa có QA database hoạt động. |
| `go vet ./...` | **PASS**. |
| `docker compose --env-file .env.qa.example -p renluyen-qa -f docker-compose.qa.yml config --quiet` | **PASS** — cấu hình QA parse hợp lệ. |
| `git diff --check` | **PASS**. |
| QA runtime / PostgreSQL integration / MinIO integration | **BLOCKED** — `docker compose up` chỉ khởi chạy PostgreSQL/MinIO đã chờ hơn 120 giây không có output và đã dừng client. Kiểm tra danh sách container có timeout 15 giây; trạng thái tài nguyên QA sau lệnh bị ngắt chưa xác định. Backend chưa được khởi chạy; không chạy integration test và không thao tác volume của stack hiện có. |

**Trạng thái:** phần chuẩn bị mã nguồn đã sẵn sàng, Compose configuration hợp lệ và volume QA trước khi khởi tạo đã được xác nhận chưa tồn tại. Tuy nhiên Docker Engine hiện không phản hồi ổn định; cần kiểm tra trạng thái `renluyen-qa` trước khi thử khởi chạy lại. Chưa xác nhận seed SQL trên PostgreSQL thật, backend QA health, API theo từng role hay luồng end-to-end; không xem các mục này là PASS.

## 11. Kết quả kiểm thử với PostgreSQL QA tạm

Phần này cập nhật trạng thái sau khi tạo được PostgreSQL QA riêng trên cổng `5544`; kết quả ở các phần trước là baseline lịch sử. Không dùng database PostgreSQL phát triển.

### Sửa lỗi và hoàn thiện test

- Migration `evidence_upload` nay dùng `CREATE TABLE IF NOT EXISTS`; thêm kiểm tra chạy toàn bộ chuỗi migration ứng dụng hai lần trên cùng database.
- Review minh chứng legacy không còn lỗi khóa ngoại khi không có bản ghi tương ứng trong bảng `evidences` mới. Lịch sử review kiểu mới chỉ ghi khi bản ghi mới thực sự tồn tại; xử lý thông báo duyệt legacy vẫn được giữ nguyên.
- Sửa test phụ thuộc cứng vào user ID, khởi tạo migration/sequence trước test hủy minh chứng, và làm fixture review phản ánh đúng các bảng legacy/mới. Test xác nhận tài khoản `STUDENT` thông thường không có scope reviewer.

### Kết quả xác minh

| Hạng mục | Kết quả |
|---|---|
| `go test -count=1 -json -p 1 ./...` với `TEST_DATABASE_URL` | **PASS** — 147 test/subtest pass, 0 fail; 1 skip là `TestActivityImageMinIORoundTrip` do chưa có MinIO. |
| `go test -count=1 -cover -p 1 ./...` với PostgreSQL QA | **PASS**. Coverage: app 56,8%; handler 26,0%; middleware 32,6%; repository 25,4%; routes 15,9%; service 40,8%; storage 26,3%. |
| `go vet -p 1 ./...` | **PASS**. |
| Frontend `node --test` | **PASS** — 4/4, không fail hoặc skip. |
| `npm run build` | **PASS**; còn cảnh báo chunk ExcelJS 936,98 kB sau minify. |
| PostgreSQL QA sau suite | **PASS** — giữ nguyên 5 QA users, 2 sinh viên, 1 hoạt động legacy, 1 đăng ký; 0 evidence và 0 review history còn sót sau các test rollback; 2 migration ứng dụng được ghi nhận. |
| `git diff --check` | **PASS**. |

### Giới hạn còn lại

- `docker ps` vẫn timeout sau 8 giây; không có MinIO hoặc QA backend đang lắng nghe. Backend hiện yêu cầu MinIO và khởi tạo bucket khi startup, nên chưa chạy được API smoke/E2E trên image mới.
- Không có test MinIO thành công; upload/download, API theo từng vai trò và luồng đăng ký → minh chứng → duyệt vẫn chưa được xác nhận end-to-end.
- `go test -race` chưa khả dụng vì `CGO_ENABLED=0` và không có GCC/Clang. Performance/load, p95/p99 và kiểm thử đa trình duyệt chưa thực hiện.

**Kết luận:** integration PostgreSQL đã chạy thực tế và toàn bộ test khả dụng đều pass, nhưng hệ thống **vẫn chưa đủ điều kiện nghiệm thu**. Cần khôi phục Docker/MinIO hoặc cung cấp môi trường staging tương đương, sau đó chạy smoke/API theo role, luồng tệp end-to-end và kiểm thử NFR có ngưỡng được thống nhất.

## 12. Thử tiếp tục sau khi mở Docker Desktop

- Docker Desktop hiển thị **Engine running**, nhưng cùng màn hình báo số liệu CPU/RAM container chưa khả dụng và chỉ liệt kê 3 project; `renluyendlu` đang chạy. Không thấy QA project trong danh sách.
- Docker CLI `docker info`, `docker ps -a` và `docker compose ... ps -a` không trả kết quả sau hơn 30 giây; lần thử `docker ps` riêng cũng timeout sau 15 giây. Chỉ các tiến trình CLI của lần kiểm tra được dừng; không dừng/restart container hay Engine.
- `docker compose ... config --quiet` với `.env.qa` **PASS**; các cổng QA `5544`, `8181`, `9102`, `9103` đang trống.
- Không chạy `compose up` khi chưa thể xác minh trạng thái tài nguyên qua Engine, để tránh ảnh hưởng project phát triển `renluyendlu`. Chưa khởi tạo container, volume hoặc network QA trong lượt này.

**Trạng thái nghiệm thu không đổi:** cần Docker Engine API/CLI phản hồi ổn định trước khi kiểm kê project hiện có và khởi chạy stack QA riêng. Sau đó mới có thể chạy health/API theo role, tích hợp MinIO và E2E; các NFR vẫn cần ngưỡng được thống nhất.

## 13. Khởi chạy QA thật và kiểm thử API/end-to-end

### Môi trường và sửa lỗi phát hiện

- Docker CLI đã phản hồi. Xác nhận stack phát triển `renluyen_backend`, `renluyen_db`, `renluyen_minio` vẫn chạy nguyên trạng trên các cổng `8081`, `5434`, `9002`, `9003`.
- Khởi chạy project Compose riêng `renluyen-qa`; PostgreSQL, MinIO và backend đều healthy trên các cổng loopback `5544`, `9102`/`9103`, `8181`.
- Lần khởi tạo đầu phát hiện `database/qa/02-seed.sh` bị CRLF nên container Linux không thực thi được. Chuẩn hóa script sang LF và thêm `.gitattributes` (`*.sh text eol=lf`); seed synthetic chạy thành công.
- Sửa seed năm học QA thành `2026-2027` để thỏa bộ lọc định dạng học kỳ mà API dùng; thêm đăng ký synthetic thứ hai để các integration tests có registration chưa nộp minh chứng cùng participation tương ứng.
- **BUG-RBAC-CLASS-OFFICER-001:** login xác định cán sự lớp là `CLASS_OFFICER`, nhưng middleware lại xác định role đó là `STUDENT` do bản ghi `user_roles`. Đồng bộ phép xác định role trong middleware với vai trò legacy; thêm PostgreSQL regression test.
- **BUG-ACTIVITY-ARCHIVE-001:** search có các nhánh `OR` không gom ngoặc, khiến điều kiện lọc trạng thái bị vượt qua khi tên hoạt động khớp. Nhóm điều kiện search lại để trạng thái archived/cancelled không lọt vào danh sách mặc định.
- **BUG-ACTIVITY-ARCHIVE-002:** `include_archived=true` từ request chưa được reset cho role thường. Handler nay chỉ cho `ADMIN` và `STUDENT_AFFAIRS_ASSISTANT` bật bộ lọc này; có regression test cho toàn bộ role.

### Kết quả kiểm thử

| Hạng mục | Kết quả |
|---|---|
| QA containers | **PASS** — PostgreSQL, MinIO, backend healthy; `/health` HTTP 200; `/ping` xác nhận DB connected. |
| Go + PostgreSQL + MinIO | **PASS** — 156 test/subtest pass, 0 fail, 0 skip (`go test -count=1 -json -p 1 ./...`). Bao gồm upload/đọc/xóa object MinIO round-trip. |
| `go vet -p 1 ./...` | **PASS**. |
| Frontend tests | **PASS** — 4/4. |
| `npm run build` | **PASS**, còn cảnh báo bundle ExcelJS 936,98 kB sau minify. |
| Login và truy cập theo 5 role | **PASS** — admin, trợ lý, giảng viên, cán sự lớp và sinh viên đều login; `/auth/me` và danh sách hoạt động trả 200. `/manager/students` chỉ cho admin/trợ lý (200), role khác nhận 403. Dashboard tổng quan cho admin/trợ lý/giảng viên (200), sinh viên/cán sự nhận 403 theo policy; giao diện cán sự dùng dashboard cá nhân. |
| Xác thực/CORS | **PASS** — mật khẩu sai và thiếu token trả 401; preflight origin `http://localhost:5173` trả đúng allow-origin; origin không cho phép trả 403. |
| Quyền minh chứng | **PASS** — sinh viên không truy vấn minh chứng user khác; cán sự không đọc được chi tiết minh chứng của sinh viên khác. |
| Luồng minh chứng end-to-end | **PASS** — sinh viên tải ảnh synthetic lên MinIO, gửi lại cùng request key nhận submission cũ, tải lại tệp; admin duyệt; trạng thái legacy/modern đồng bộ `approved`, có lịch sử duyệt. |
| CRUD hoạt động synthetic | **PASS** — admin tạo, đọc, cập nhật và archive hoạt động. Chi tiết archived vẫn trả 200 với status 0; danh sách mặc định không hiển thị. |
| Quyền xem archived | **PASS sau sửa** — admin mặc định không thấy archived; `include_archived=true` cho admin thấy; sinh viên không thể bật tham số này để xem archived. |
| Ảnh không tồn tại | **PASS** — ảnh hoạt động thiếu trả 204; danh sách attachments trả 200. |
| `git diff --check` | **PASS**. |

### Dữ liệu QA và giới hạn còn lại

- Chỉ dùng project/volume QA độc lập; không ghi vào PostgreSQL/MinIO phát triển. `renluyendlu` được giữ nguyên.
- QA database hiện có một minh chứng E2E tổng hợp đã được duyệt (ID `16`) cùng object trong MinIO và một hoạt động E2E đã archive (ID `94002`); các record này ở trong QA, không phải dữ liệu thật.
- Trang đăng nhập React đã render trên Vite trỏ tới QA API. Thử ở cổng phụ `5174` phát sinh lỗi Google Identity origin 403 vì origin đó chưa được đăng ký ở Google OAuth client; chưa xác nhận luồng Google OAuth production. Đăng nhập thường đã xác minh trực tiếp qua API cho cả năm role.
- Chưa chạy `go test -race` (môi trường host thiếu CGO/compiler), benchmark tải và p95/p99, hoặc ma trận trình duyệt/thiết bị thực. Cảnh báo bundle lớn vẫn còn.

**Kết luận:** đã khôi phục được QA cô lập và xử lý thêm lỗi phân quyền cán sự/archived được phát hiện khi chạy API thật. Các test Go/PostgreSQL/MinIO và luồng upload–duyệt đều pass. Chưa kết luận đủ nghiệm thu NFR hoặc toàn bộ UI cho tới khi thống nhất ngưỡng hiệu năng, chạy race test trong môi trường phù hợp và xác nhận OAuth/trình duyệt mục tiêu.

## 14. Snapshot runtime tạm trước khi khởi chạy QA (đã được mục 15 cập nhật)

> Đây là kết quả trung gian trước khi QA Compose được khởi chạy. Các kết luận về Docker/MinIO chưa hoạt động và CORS lỗi dưới đây không còn là trạng thái mới nhất; xem mục 15.

Ảnh terminal người dùng cung cấp xác nhận Docker CLI `29.8.0`, context `desktop-linux`; ảnh Docker Desktop hiển thị Engine running và project `renluyendlu`. Đây chưa đủ xác nhận Engine API/CLI hoạt động: `docker version`, `docker info` và `docker ps -a` tiếp tục timeout trong 10 giây; trước đó `docker compose ps -a` cũng không trả kết quả. Không khởi động, restart hoặc thay đổi container.

### Kết quả qua HTTP

Trong môi trường này, frontend phản hồi tại `localhost:5173`, nhưng backend không phản hồi khi gọi `localhost:8081`/`[::1]:8081`; gọi trực tiếp `127.0.0.1:8081` mới đi tới backend. Vì vậy các kết quả runtime dưới đây đều được lấy qua IPv4:

| Hạng mục | Kết quả |
|---|---|
| Frontend `/` | **PASS** — HTTP 200. |
| Backend `/health`, `/ping` | **PASS** — HTTP 200; `/ping` báo database connected. |
| Swagger `/swagger/openapi.json` | **PASS** — HTTP 200, JSON khoảng 32 KB. |
| Không token: `/api/v1/auth/me`, `/api/v1/student-evidences`, `/api/v1/dashboard/overview`, `/api/v1/activities` | **PASS** — HTTP 401 trong khoảng 4–5 ms. |
| CORS preflight từ origin allow-list và origin không khai báo | **FAIL — BUG-CORS-001 còn tồn tại trên runtime** — cả hai trả HTTP 204 với `Access-Control-Allow-Origin: *` và `Access-Control-Allow-Credentials: true`. Mã nguồn hiện tại dùng allow-list; kết quả cho thấy tiến trình đang phục vụ chưa áp dụng cấu hình đó hoặc cấu hình runtime khác. Chưa thể xác định image/container đang chạy vì Docker inventory bị treo. |
| Đăng nhập bằng JSON hợp lệ với username tổng hợp chắc chắn không tồn tại | **FAIL / TIMEOUT** — không nhận được HTTP response trong 5 giây; dừng phép thử sau lần duy nhất để tránh tạo thêm tải. |
| 10 GET tuần tự `/health` | **PASS** — 10/10; min 2,4 ms, mean 5,6 ms, p95/max 28,6 ms. Chỉ là smoke test health với cỡ mẫu nhỏ, không đại diện SLA API nghiệp vụ hoặc tải đồng thời. |
| Trang `/activities/ended` đã mở trong browser | **PARTIAL** — snapshot hiển thị 12/21 hoạt động; 23/23 phần tử ảnh đang tải thành công. Đây không chứng minh status của mọi endpoint ảnh; các console 404 trong snapshot là sự kiện lịch sử trước đó và chưa được tái hiện trong lần đo này. |

**Lưu ý chẩn đoán:** timeout qua `localhost` là vấn đề đường IPv6 của môi trường kiểm thử; nó không đồng nghĩa backend IPv4 cũng timeout. Ngược lại, health pass không xác nhận API nghiệp vụ/login hoạt động, và preflight CORS wildcard là lỗi thực tế đã tái hiện trên runtime.

### Trạng thái tại thời điểm snapshot

Đã xác nhận backend và database hiện phản hồi qua IPv4, nhưng chưa thể xác minh hoặc cập nhật container đang phục vụ. CORS vẫn sai; login invalid tiếp tục timeout; QA Compose/MinIO chưa được khởi chạy, và upload, duyệt minh chứng, luồng theo vai trò, rollback E2E, performance nghiệp vụ và race test vẫn chưa được nghiệm thu. **Kết luận: chưa đủ điều kiện nghiệm thu.** Bước cần làm tiếp: khôi phục phản hồi Docker Engine API, xác định chính xác stack/container đang chạy, triển khai mã nguồn mới chỉ trong QA project cô lập, rồi retest CORS/login và tiếp tục E2E.

## 15. Retest cuối trong QA cô lập và trạng thái nghiệm thu

### Kiểm thử bổ sung ngày 20/12/2026

| Hạng mục | Kết quả mới nhất |
|---|---|
| QA runtime | **PASS** — `qa-postgres`, `qa-minio`, `qa-backend` healthy; `/health` và `/ping` HTTP 200. Cổng API `8181`, PostgreSQL `5544`, MinIO `9102`/console `9103`; stack phát triển không thay đổi. |
| Backend tests + PostgreSQL/MinIO | **PASS** — `go test -count=1 -p 1 ./...`, mọi package có test đều qua; có test storage MinIO thực tế. |
| Go race detector | **PASS** — `go test -race -count=1 -p 1 ./...` chạy trong container Linux Go 1.26.12 trên mạng QA, kết nối PostgreSQL/MinIO; các package đều qua. |
| `go vet -p 1 ./...` | **PASS**. |
| Frontend tests | **PASS** — 4/4 (`reportExport` và `activityService`). |
| Frontend production build | **PASS** — còn cảnh báo chunk ExcelJS 936,98 kB minified (270,74 kB gzip). |
| Login qua API | **PASS** — đủ 5 tài khoản QA; roles trả về lần lượt Admin, Student Affairs Assistant, Homeroom Teacher, Class Officer, Student. Username không tồn tại trả 401 sau khoảng 51 ms. |
| Ma trận role API | **PASS** — `/auth/me` và `/activities` trả 200 cho cả 5 role; dashboard overview chỉ trả 200 cho Admin/Trợ lý/Giảng viên; manager students chỉ trả 200 cho Admin/Trợ lý, role còn lại 403. |
| CORS runtime | **PASS** — origin `http://localhost:5173` được phản hồi 204 với allow-origin khớp chính xác và credentials; `http://evil.example` bị từ chối 403, không có allow-origin wildcard. |
| Tải đọc baseline sau deploy | **PASS theo ngưỡng đề xuất, chưa được chủ hệ thống phê duyệt** — 1.000 GET `/activities`, concurrency 50: 1.000/1.000 HTTP 200, p95 269,6 ms, p99 336,7 ms, max 380,1 ms. |
| API route sweep | **PASS** — admin gọi 47 GET route trong OpenAPI/runtime, không có lỗi 5xx; 404 ở attachment không tồn tại và minh chứng cá nhân cho hoạt động chưa kết thúc là kết quả theo dữ liệu. |
| Bảo vệ mutation | **PASS** — 29/29 POST/PUT/DELETE không có token đều trả 401 sau khi sửa đăng ký route evidence legacy. |
| Role/data-scope | **PASS** — Admin/Trợ lý có scope rộng; Giảng viên/Cán sự chỉ truy cập minh chứng khi có assignment cùng lớp/stage (204 review-access, list/detail 200); sinh viên bị 403 tại review routes. Assignment thử nghiệm đã xóa sạch. |
| Quản trị account/class/student | **PASS trên QA synthetic** — Admin tạo/cập nhật/archive class, tạo/cập nhật/deactivate account-sinh viên, đổi academic status qua `SUSPENDED` rồi khôi phục `STUDYING`; API và DB state khớp. Faculty/class/account/student tạm đã xóa và xác nhận không còn row. |
| Phân quyền trang quản trị | **PASS** — `GET /manager/accounts`: Admin 200, Trợ lý 403. |
| Notifications | **PASS** — sinh viên lấy danh sách và đánh dấu thông báo của mình đã đọc; read-all 204; ID `0` trả 400, ID không tồn tại và thông báo của user khác trả 404. Khôi phục `read_at` ban đầu (unread) sau thử nghiệm. |
| Duplicate registration | **PASS** — sinh viên/cán sự gửi lại đăng ký nhận 409; Admin nhận 403; số registrations không đổi. |
| Đổi mật khẩu | **PASS** — sai mật khẩu cũ 401; mật khẩu cũ/trùng và mật khẩu yếu 400; đổi hợp lệ, login bằng mật khẩu mới rồi khôi phục mật khẩu QA ban đầu thành công. |
| Cập nhật hồ sơ | **PASS** — Giảng viên/Trợ lý cập nhật thông tin hiện có thành công; ngày sinh tương lai 400; role không được phép 403; dữ liệu gốc được giữ nguyên. |
| PostgreSQL backup/restore | **PASS** — `pg_dump` và `pg_restore` sang database QA tạm; các count `users/student/activity/registration/evidence/reviews` bằng nhau; database/file tạm đã dọn. |
| MinIO object backup/restore | **PASS** — trong bucket QA, tạo object synthetic duy nhất, tải ra file backup tạm, xóa object, khôi phục từ file rồi xác minh kích thước/SHA-256; object và file tạm đã xóa. |
| Restart và persistence | **PASS** — lần lượt restart MinIO, PostgreSQL và backend; services healthy, API ping/login/list trở lại 200; DB counts giữ nguyên; object evidence có SHA-256 giống trước/sau MinIO restart. |
| Login UI/a11y | **PASS sau sửa** — hai input có accessible name (`Tên tài khoản`, `Mật khẩu`); submit rỗng bị browser validation chặn; show/hide password và theme toggle hoạt động. Người dùng xác nhận Google login thành công; button cũng render ở QA origin allow-list. |
| Responsive smoke | **PASS trong browser engine hiện có** — trang login không tràn ngang tại viewport 320, 375, 768, 1024, 1440 và 1920 px. |
| API minh chứng legacy | **PASS sau sửa route** — `POST /evidences` trả 201 cho synthetic đăng ký trong cửa sổ hoạt động; `GET /evidences/activity/{id}` trả đúng minh chứng của từng chủ sở hữu sau khi hoạt động kết thúc. Thử nghiệm đã xóa row tạm và khôi phục lịch hoạt động. |
| PostgreSQL metadata/data | **PASS giới hạn phạm vi** — 5 user, 2 sinh viên, 2 activities, 2 registrations, 2 participations, 1 evidence, 13 review-history rows cho evidence `16`; không có foreign key chưa validate. Không có dữ liệu production trong QA. |
| `git diff --check` | **PASS** sau cập nhật này. |

### Cập nhật giao diện

Liên kết `label` với input username/password trong `frontend/src/pages/auth/Login.jsx`; trước sửa, accessibility snapshot chỉ thấy textbox không có accessible name. Sau sửa, snapshot hiển thị tên trường chính xác. Không thay đổi luồng đăng nhập.

Quét API phát hiện Swagger công bố `POST /evidences` và `GET /evidences/activity/{id}` trong khi `MapStudentEvidenceRoutes` chưa được gọi nên runtime trả 404. Đã mount hai endpoint dưới `/api/v1/evidences` với `authMiddleware`, thêm regression test và deploy QA. Kiểm tra mới xác nhận unauthenticated nhận 401 và luồng đăng ký → submit → đọc theo chủ sở hữu hoạt động.

### Chưa thể ký nghiệm thu

1. **NFR chưa có tiêu chí được phê duyệt:** baseline tạm list API 50 concurrent, 1.000 request, p95 ≤ 500 ms, p99 ≤ 1.000 ms, error-rate < 1% đã đạt. Cần chủ hệ thống chốt SLA, tải mục tiêu, availability và RTO/RPO.
2. **Tương thích:** đã kiểm tra nhiều viewport trên browser engine tích hợp; Firefox/Safari/Edge engine độc lập chưa được chạy và chưa có danh sách phiên bản/thiết bị mục tiêu.
3. **Dữ liệu test QA:** còn 13 review-history rows gắn evidence synthetic ID `16`; chỉ ở QA, không ảnh hưởng dữ liệu thật và được giữ làm bằng chứng kiểm thử.

**Kết luận mới nhất:** chức năng/API/DB/MinIO, race suite, backup/restore cả PostgreSQL và object MinIO, service restart/persistence và bài tải 1.000 request đều pass; người dùng xác nhận Google login hoạt động. Chưa thể ký nghiệm thu toàn bộ cho tới khi chủ hệ thống phê duyệt NFR và chốt browser/device matrix. QA Compose vẫn chạy để tiếp tục kiểm tra.

## 16. Retest NFR đăng ký đồng thời và MinIO outage

Các phép thử dưới đây chạy trên QA Compose cô lập, dùng dữ liệu synthetic và đã dọn fixture sau khi chạy.

| ID | Kịch bản | Kết quả |
|---|---|---|
| DB-POOL-01 | Backend PostgreSQL connection pool | **PASS** — đặt giới hạn `DB_MAX_OPEN_CONNS` (mặc định 50), tối đa 10 kết nối idle; tránh để burst tạo kết nối không giới hạn tới PostgreSQL. |
| REG-LOAD-300 | 300 sinh viên đăng ký đồng thời cùng một hoạt động/đợt, sức chứa test tạm 400 | **PASS chức năng / FAIL hiệu năng** — 300/300 HTTP 201, không có HTTP 5xx hoặc lỗi transport; p50 1.411 ms, p95 2.287 ms, p99 2.410 ms, max 2.441 ms. Đây là một lần chạy; p95 cao hơn mục tiêu 500 ms khoảng 4,6 lần. |
| REG-CAPACITY | Đăng ký thêm khi đợt đã đủ sức chứa | **PASS** — trả HTTP 409; số bản ghi đăng ký không tăng. |
| MINIO-OUTAGE | Tắt MinIO trong lúc tải ảnh minh chứng PNG hợp lệ | **PASS** — HTTP 503 `storage_unavailable` sau 10.066 ms; không tạo metadata minh chứng/tệp. Phản hồi không lộ lỗi nội bộ. |
| MINIO-RETRY | Khôi phục MinIO, gửi lại cùng request key | **PASS** — HTTP 201 sau 21 ms; hủy minh chứng thử nghiệm trả 200 và metadata/object được dọn. |
| QA-RECHECK | Backend build/deploy, test Go, `go vet`, health và cleanup | **PASS** — toàn bộ backend test và `go vet ./...` qua; image QA build thành công, `/health` HTTP 200. User/student/registration tải thử đã xóa; sức chứa period/class trở về 20; MinIO healthy. |

Pool DB đã loại bỏ lỗi cạn kết nối gây 500/transport failure trong bài tải trước. Tuy vậy, đường đăng ký hiện khóa row hoạt động trong transaction và dùng khóa bảng `activity_registration` khi tạo ID; đây là điểm tuần tự hóa cần được profile/tối ưu trước khi có thể tuyên bố đạt ngưỡng 500 ms. Snapshot 11 kết nối được lấy sau khi burst kết thúc, không phải số đo đỉnh trong lúc tải.

**Trạng thái nghiệm thu sau mục 16: CHƯA ĐẠT NFR tải đăng ký.** Người dùng đã chọn Chrome và mục tiêu 500 ms; cần cải thiện p95 của luồng đăng ký rồi chạy lặp lại ít nhất vài lần trên tải 300, đồng thời chốt hệ điều hành, phiên bản Chrome và thiết bị/viewport mục tiêu. Hiện chỉ có xác minh UI trên browser tích hợp, không thay thế kiểm thử Chrome stable thực tế.
