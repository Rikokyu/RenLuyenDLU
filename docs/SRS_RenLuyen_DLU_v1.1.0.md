# ĐẶC TẢ YÊU CẦU PHẦN MỀM (SRS)

## Website quản lý hoạt động rèn luyện sinh viên – Trường Đại học Đà Lạt

**Phiên bản:** 1.1.0  
**Trạng thái:** Bản cập nhật theo phạm vi phân công và mã nguồn trong workspace  
**Ngày:** 08/12/2026  
**Tài liệu đầu vào:** SRS_RenLuyen_DLU_v1.0.0, Phân công công việc.docx, Đề cương đồ án chuyên ngành và mã nguồn hiện có.

> Tài liệu này mô tả hệ thống hiện tại, không xác nhận rằng mọi mục tiêu trong đề cương đã hoàn thành. Phân công là căn cứ chính để xác định phạm vi nhóm đang thực hiện; đề cương là mục tiêu tham chiếu. Nội dung mã nguồn được dùng để làm rõ các chức năng đã có ngoài phần mô tả ngắn trong bảng phân công. Những điểm không thể xác nhận chỉ từ mã nguồn được ghi là cần kiểm chứng.

## Lịch sử thay đổi

| Phiên bản | Ngày         | Nội dung                                                                                                                                                                        |
| --------- | ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1.0.0     | Theo bản gốc | Đặc tả rộng theo mục tiêu đề cương, gồm nhiều chức năng định hướng chưa thuộc phạm vi triển khai hiện tại.                                                                      |
| 1.1.0     | 08/10/2026   | Giới hạn và hiệu chỉnh yêu cầu theo phân công, cấu trúc giao diện, API, dịch vụ và cơ sở dữ liệu đang có trong workspace; tách rõ chức năng hiện tại và mục tiêu ngoài phạm vi. |

## 1. Giới thiệu

### 1.1 Mục đích

Đặc tả các chức năng và ràng buộc của website Rèn Luyện DLU đang được nhóm xây dựng. Tài liệu phục vụ thống nhất phạm vi, phát triển giao diện/API/cơ sở dữ liệu, rà soát kết quả với phân công và nhận diện phần còn thiếu so với đề cương.

### 1.2 Phạm vi sản phẩm

Hệ thống web tập trung vào quản lý tài khoản có vai trò, hoạt động sinh viên, minh chứng tham gia, dashboard, hồ sơ/lịch sử cá nhân và báo cáo thống kê. Phạm vi được thể hiện trong phân công gồm:

- Giao diện điều hướng Sidebar/Topbar, đăng nhập, phân quyền và tạo tài khoản phía quản trị.
- Dashboard, danh sách hoạt động và hồ sơ/lịch sử.
- Trang minh chứng và báo cáo thống kê.
- Các phần frontend, backend và cơ sở dữ liệu tương ứng.

Mã nguồn còn có đăng ký hoạt động, nộp và theo dõi minh chứng, quản lý danh sách sinh viên/lớp, hồ sơ tài khoản, đổi mật khẩu, xuất báo cáo Excel và một số luồng hỗ trợ. Các luồng này được đặc tả ở đây khi có bằng chứng trong mã nguồn; sự hiện diện trong mã nguồn không đồng nghĩa đã được nghiệm thu theo đề cương.

### 1.3 Ngoài phạm vi phiên bản này

- Tích hợp email, thông báo đẩy hoặc thông báo trong ứng dụng.
- Đồng bộ với hệ thống thông tin sinh viên/SIS hoặc cổng Đoàn-Hội.
- Quy trình xét điểm rèn luyện theo học kỳ đầy đủ, khiếu nại điểm và phê duyệt nhiều cấp.
- Quản lý đợt/campaign độc lập, điểm danh tại chỗ/QR, xác nhận vắng có phép, hoặc biên bản tham gia chuẩn hóa.
- Phân tích cảnh báo điểm rèn luyện chính thức theo quy chế nhà trường.
- Nhật ký kiểm toán toàn hệ thống, lịch sử quyết định duyệt đầy đủ, thông báo và chính sách lưu trữ chính thức.
- Các yêu cầu về tải, hiệu năng, khả năng sẵn sàng và khả năng tiếp cận chưa có tiêu chí đo/nghiệm thu được xác nhận.

### 1.4 Thuật ngữ

| Thuật ngữ   | Ý nghĩa trong tài liệu                                                                     |
| ----------- | ------------------------------------------------------------------------------------------ |
| Hoạt động   | Sự kiện rèn luyện có thông tin thời gian, số chỗ, mô tả, điểm và trạng thái.               |
| Đăng ký     | Bản ghi gắn sinh viên với hoạt động. Trong lược đồ hiện có dùng `Activity_Registration`.   |
| Minh chứng  | Tệp/hình ảnh sinh viên nộp liên quan đến hoạt động và trạng thái xử lý.                    |
| Trợ lý CTSV | Vai trò `STUDENT_AFFAIRS_ASSISTANT`, có quyền quản trị nghiệp vụ theo phân quyền hệ thống. |
| GVCN        | Vai trò `HOMEROOM_TEACHER`.                                                                |
| Ban cán sự  | Vai trò `CLASS_OFFICER`; mã nguồn cho phép một số luồng hoạt động và dashboard.            |
| FR / NFR    | Yêu cầu chức năng / phi chức năng.                                                         |

## 2. Tổng quan

### 2.1 Bối cảnh và kiến trúc

Ứng dụng gồm giao diện React/Vite, REST API viết bằng Go/Gin và cơ sở dữ liệu PostgreSQL. MinIO được cấu hình làm object storage cho ảnh hoạt động và tệp minh chứng. Frontend gọi API phiên bản `/api/v1`; các tuyến nghiệp vụ cần đăng nhập dùng JWT. Có tích hợp đăng nhập Google tùy cấu hình môi trường.

### 2.2 Nhóm người dùng

| Vai trò                                   | Khả năng chính hiện có                                                                                                          |
| ----------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| Quản trị viên (`ADMIN`)                   | Truy cập chức năng quản trị, tài khoản/vai trò, hoạt động, minh chứng, dashboard và báo cáo theo quyền backend.                 |
| Trợ lý CTSV (`STUDENT_AFFAIRS_ASSISTANT`) | Quản lý nghiệp vụ được phân quyền; xem dashboard, tài khoản/dữ liệu quản lý, hoạt động, minh chứng và báo cáo.                  |
| Giảng viên chủ nhiệm (`HOMEROOM_TEACHER`) | Truy cập dashboard, hoạt động và minh chứng theo các tuyến được cấp; một số thao tác hoạt động và hồ sơ được hỗ trợ.            |
| Ban cán sự lớp (`CLASS_OFFICER`)          | Truy cập dashboard và các luồng hoạt động/đăng ký/minh chứng được backend cho phép. Quyền theo phạm vi lớp cần kiểm chứng thêm. |
| Sinh viên (`STUDENT`)                     | Xem dashboard, hoạt động, đăng ký hoạt động, xem/nộp/hủy minh chứng của bản thân, xem hồ sơ và lịch sử.                         |

Vai trò phía ứng dụng là role-based; giao diện ẩn/hiện tuyến theo vai trò nhưng backend vẫn là nơi thực thi kiểm soát truy cập. Việc đối chiếu chi tiết ma trận quyền giữa từng màn hình và endpoint cần kiểm thử theo tài khoản thật.

### 2.3 Quy trình tổng quát

1. Người dùng đăng nhập bằng tài khoản/mật khẩu hoặc Google (nếu đã cấu hình và được chấp nhận).
2. Người dùng truy cập các trang phù hợp vai trò: dashboard, hoạt động, minh chứng, hồ sơ, báo cáo hoặc quản trị.
3. Người quản lý tạo/cập nhật hoạt động; sinh viên hoặc ban cán sự có quyền thực hiện đăng ký theo điều kiện hoạt động.
4. Sinh viên xem, gửi và theo dõi minh chứng; người có quyền xem danh sách và cập nhật trạng thái minh chứng.
5. Người quản lý xem thống kê, chi tiết báo cáo và xuất dữ liệu trong giới hạn hệ thống.

Quy trình đề cương như điểm danh chính thức, tự động tích lũy điểm rèn luyện, khiếu nại hoặc thông báo không được giả định là đã có trong phiên bản này.

### 2.4 Giả định và giới hạn

- Dữ liệu nền về người dùng, vai trò, sinh viên, lớp, khoa và hoạt động đã được nạp/cấu hình trong PostgreSQL.
- Các thông tin bí mật (JWT secret, thông tin Google OAuth, MinIO credentials) được cung cấp bằng cấu hình môi trường, không thuộc nội dung tài liệu.
- Google Sign-In hoạt động khi cả cấu hình backend lẫn frontend hợp lệ; nếu không, đăng nhập Google không khả dụng.
- Phạm vi/ý nghĩa điểm rèn luyện trong giao diện cần được hiểu là dữ liệu/điểm gắn với hoạt động hiện có; chưa thay thế quy trình xét điểm chính thức của trường.
- Không xác nhận chất lượng dữ liệu sản xuất, SLA, quy mô tải hoặc tuân thủ chính sách nhà trường từ mã nguồn đơn thuần.

## 3. Yêu cầu chức năng

Các yêu cầu bên dưới mô tả hành vi có căn cứ từ frontend/API/schema hiện có. “Đã hiện diện trong mã nguồn” chưa phải kết luận nghiệm thu chức năng đầu-cuối.

### 3.1 Xác thực, phiên và hồ sơ

| ID         | Yêu cầu                                                                                                                                      |
| ---------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| FR-AUTH-01 | Hệ thống phải cho phép người dùng đăng nhập bằng thông tin tài khoản và mật khẩu hợp lệ, trả thông tin người dùng/role cùng token xác thực.  |
| FR-AUTH-02 | Hệ thống có thể nhận Google ID token, xác minh ở backend và chỉ chấp nhận người dùng thỏa điều kiện tài khoản/cấu hình đã thiết lập.         |
| FR-AUTH-03 | API được bảo vệ phải yêu cầu token hợp lệ; giao diện điều hướng người chưa đăng nhập về màn hình đăng nhập.                                  |
| FR-AUTH-04 | Người dùng đã đăng nhập phải xem được hồ sơ hiện tại; trang hồ sơ hiển thị dữ liệu tài khoản và, với sinh viên, lịch sử hoạt động liên quan. |
| FR-AUTH-05 | Hệ thống phải hỗ trợ đổi mật khẩu với mật khẩu hiện tại và mật khẩu mới hợp lệ.                                                              |
| FR-AUTH-06 | Cập nhật hồ sơ cá nhân bị giới hạn theo role được cấu hình; không giả định mọi người dùng có thể sửa mọi trường.                             |

### 3.2 Quản lý tài khoản và vai trò

| ID         | Yêu cầu                                                                                                                                                                                                                      |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| FR-USER-01 | Người có quyền quản trị phải xem danh sách tài khoản và thông tin vai trò liên quan.                                                                                                                                         |
| FR-USER-02 | Người có quyền quản trị phải tạo và cập nhật tài khoản theo các trường được hệ thống hỗ trợ.                                                                                                                                 |
| FR-USER-03 | Người có quyền quản trị phải xem danh sách role và gán role khi tạo/cập nhật tài khoản theo chính sách backend.                                                                                                              |
| FR-USER-04 | Người có quyền quản trị phải có thể vô hiệu hóa/xóa logic tài khoản và đặt lại mật khẩu theo các thao tác quản trị hiện có. Dữ liệu lịch sử liên quan không được diễn giải thành xóa vật lý nếu hệ thống chỉ đổi trạng thái. |
| FR-USER-05 | Giao diện phải hiển thị điều hướng và trang chức năng tương ứng với role; API phải kiểm tra role/quyền ở server.                                                                                                             |

### 3.3 Dashboard

| ID         | Yêu cầu                                                                                                                                        |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| FR-DASH-01 | Hệ thống phải cung cấp dashboard tổng quan cho role được cho phép.                                                                             |
| FR-DASH-02 | Dashboard phải hiển thị số liệu hoạt động/đăng ký và nội dung tổng quan được API hiện hành trả về; phạm vi dữ liệu có thể phụ thuộc tài khoản. |
| FR-DASH-03 | Dashboard sinh viên phải tập trung vào hoạt động và thông tin/lịch sử của chính sinh viên.                                                     |
| FR-DASH-04 | Dashboard không được trình bày cảnh báo điểm rèn luyện chính thức nếu dữ liệu/quy chế tương ứng chưa được xác nhận.                            |

### 3.4 Danh sách, chi tiết và quản lý hoạt động

| ID        | Yêu cầu                                                                                                                   |
| --------- | ------------------------------------------------------------------------------------------------------------------------- |
| FR-ACT-01 | Người dùng có quyền phải xem danh sách hoạt động và chi tiết hoạt động.                                                   |
| FR-ACT-02 | Danh sách hỗ trợ tìm kiếm/lọc/sắp xếp theo các tiêu chí có trong giao diện và API hiện hành.                              |
| FR-ACT-03 | Người có role quản lý hoạt động phải tạo, cập nhật và xóa/vô hiệu hóa hoạt động theo quy tắc backend.                     |
| FR-ACT-04 | Người quản lý có thể tải ảnh hoạt động; ảnh được lưu qua object storage nếu dịch vụ đã cấu hình.                          |
| FR-ACT-05 | Chi tiết hoạt động phải hiển thị thông tin thời gian, số chỗ, số đăng ký, mô tả, ảnh/trạng thái khi có dữ liệu.           |
| FR-ACT-06 | Quản lý hoạt động không bao gồm mô hình riêng cho nhiều đợt/campaign nếu chưa được triển khai trong schema/API hiện hành. |

### 3.5 Đăng ký hoạt động

| ID         | Yêu cầu                                                                                                                          |
| ---------- | -------------------------------------------------------------------------------------------------------------------------------- |
| FR-PART-01 | Người dùng thuộc role được phép phải có thể đăng ký hoạt động còn nhận đăng ký.                                                  |
| FR-PART-02 | Backend phải từ chối đăng ký trùng, đăng ký đã đóng hoặc vượt số chỗ theo các điều kiện nghiệp vụ được triển khai.               |
| FR-PART-03 | Người dùng phải xem được trạng thái đăng ký và số lượng đăng ký hiện được cung cấp trong danh sách/chi tiết/dashboard.           |
| FR-PART-04 | Chức năng hủy đăng ký và ghi nhận điểm danh độc lập không được coi là đã có nếu không có tuyến/luồng tương ứng trong hiện trạng. |

### 3.6 Minh chứng

| ID         | Yêu cầu                                                                                                                                              |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| FR-EVID-01 | Sinh viên đã đăng nhập phải xem danh sách minh chứng và các hoạt động liên quan thuộc phạm vi tài khoản của mình.                                    |
| FR-EVID-02 | Sinh viên phải gửi minh chứng gắn với hoạt động theo dữ liệu và định dạng được backend chấp nhận.                                                    |
| FR-EVID-03 | Sinh viên phải xem chi tiết, trạng thái xử lý và tệp minh chứng của mình; có thể hủy/xóa minh chứng khi điều kiện nghiệp vụ cho phép.                |
| FR-EVID-04 | Người có quyền rà soát phải xem, lọc/tìm kiếm danh sách minh chứng, xem chi tiết/tệp và cập nhật trạng thái duyệt theo thao tác hiện có.             |
| FR-EVID-05 | Hệ thống phải áp dụng kiểm soát truy cập để không cho người dùng truy cập minh chứng ngoài phạm vi được cấp.                                         |
| FR-EVID-06 | Lịch sử nhiều vòng duyệt, lý do từ chối/bổ sung chuẩn hóa và khiếu nại điểm không thuộc cam kết SRS hiện tại nếu chưa có đủ luồng lưu trữ tương ứng. |

### 3.7 Hồ sơ và lịch sử

| ID         | Yêu cầu                                                                                                                                    |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| FR-HIST-01 | Người dùng phải xem hồ sơ cơ bản của tài khoản hiện hành.                                                                                  |
| FR-HIST-02 | Sinh viên phải xem danh sách hoạt động/lịch sử liên quan tài khoản của mình và thông tin ngày/trạng thái được lưu.                         |
| FR-HIST-03 | Không khẳng định trang lịch sử là bảng điểm rèn luyện học kỳ chính thức nếu chưa có quy trình chấm điểm và xác nhận theo đề cương/quy chế. |

### 3.8 Báo cáo và xuất dữ liệu

| ID        | Yêu cầu                                                                                                                                                                                                 |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| FR-REP-01 | Người dùng có quyền quản lý phải xem báo cáo tổng quan về hoạt động, sinh viên/đăng ký và chỉ số được backend hỗ trợ.                                                                                   |
| FR-REP-02 | Báo cáo phân tích hỗ trợ bộ lọc theo kỳ/ngày và phạm vi tổ chức khi các bộ lọc đó được API hỗ trợ.                                                                                                      |
| FR-REP-03 | Người dùng được cấp quyền phải xem bảng chi tiết tham gia/minh chứng theo bộ lọc báo cáo.                                                                                                               |
| FR-REP-04 | Hệ thống phải xuất file Excel (.xlsx) cho báo cáo chi tiết khi có tiêu chí lọc hợp lệ và số lượng bản ghi nằm trong giới hạn API.                                                                       |
| FR-REP-05 | Chỉ số báo cáo phải được hiểu theo định nghĩa dữ liệu hiện có (đăng ký, trạng thái minh chứng, hoạt động); không mặc định đồng nghĩa với điểm danh hoặc kết quả rèn luyện đã được nhà trường công nhận. |

### 3.9 Quản lý sinh viên/lớp

| ID         | Yêu cầu                                                                                                                                              |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| FR-DATA-01 | Giao diện quản lý phải hỗ trợ xem/tìm kiếm và thao tác dữ liệu sinh viên, lớp theo các endpoint và trường hiện có.                                   |
| FR-DATA-02 | Các thao tác thêm/sửa/xóa logic/trạng thái chỉ dành cho role quản trị được phép.                                                                     |
| FR-DATA-03 | Giao diện hỗ trợ nhập/xuất tệp sinh viên trong các luồng và định dạng hiện thực; điều kiện lỗi phải hiển thị cho người thao tác.                     |
| FR-DATA-04 | Đây là năng lực quan sát được trong mã nguồn, nhưng không nằm thành mục riêng trong bảng phân công; cần nhóm xác nhận người phụ trách và nghiệm thu. |

## 4. Yêu cầu phi chức năng và ràng buộc

| ID           | Yêu cầu / ràng buộc                                                                                                                                           |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| NFR-SEC-01   | API nghiệp vụ được bảo vệ phải xác thực token và kiểm tra role/quyền phía backend; không dựa riêng vào ẩn/hiện giao diện.                                     |
| NFR-SEC-02   | Mật khẩu không được lưu dạng rõ; thông tin bí mật phải cấp qua cấu hình môi trường.                                                                           |
| NFR-SEC-03   | Tệp minh chứng và ảnh hoạt động phải được truy cập thông qua các endpoint/luồng lưu trữ được cấp quyền; không tiết lộ đường dẫn lưu trữ nội bộ ngoài ý muốn.  |
| NFR-PRIV-01  | Người dùng chỉ được xem hồ sơ, minh chứng và lịch sử cá nhân của chính mình, trừ vai trò được phép truy cập dữ liệu quản lý.                                  |
| NFR-REL-01   | Khi database hoặc object storage không sẵn sàng, thao tác phụ thuộc dịch vụ phải trả lỗi có thể xử lý và không giả vờ thành công. Mức SLA chưa được xác định. |
| NFR-MAINT-01 | Frontend, backend và migration/schema được tổ chức thành các phần riêng; API có version prefix `/api/v1`.                                                     |
| NFR-COMP-01  | Ứng dụng là website sử dụng trình duyệt hiện đại; danh sách browser/version được hỗ trợ chính thức chưa xác định.                                             |
| NFR-USAB-01  | Màn hình phải phản hồi các trạng thái tải, rỗng, lỗi và kết quả thao tác ở các luồng chính.                                                                   |
| NFR-PERF-01  | Chưa có ngưỡng thời gian phản hồi, tải đồng thời hoặc dữ liệu cực đại được thống nhất; không cam kết hiệu năng định lượng trong bản này.                      |
| NFR-A11Y-01  | Chưa có tiêu chí WCAG hoặc kiểm tra khả năng tiếp cận được chốt. Đây là khoảng trống cần quyết định trước nghiệm thu chính thức.                              |

## 5. Giao diện ngoài

### 5.1 Giao diện người dùng

Các trang chính trong frontend gồm đăng nhập; dashboard; danh sách/chi tiết hoạt động; minh chứng cho sinh viên và người rà soát; báo cáo; hồ sơ; quản trị. Khung ứng dụng có điều hướng Sidebar/Topbar theo role. Các trường, nút và bộ lọc cụ thể được ràng buộc bởi giao diện/API hiện hành.

### 5.2 REST API

Các nhóm endpoint quan sát được trong backend:

| Nhóm                 | Endpoint tiêu biểu                                                                                       | Chức năng                                                    |
| -------------------- | -------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ |
| Xác thực             | `/api/v1/auth/login`, `/auth/google`, `/auth/me`, `/auth/password`                                       | Đăng nhập, Google Login, xem hồ sơ, cập nhật mật khẩu/hồ sơ. |
| Hoạt động            | `/api/v1/activities`, `/activities/{id}`, `/activities/{id}/registrations`                               | Liệt kê, xem, quản lý hoạt động và đăng ký.                  |
| Dashboard            | `/api/v1/dashboard/overview`                                                                             | Dữ liệu tổng quan theo tài khoản/role.                       |
| Minh chứng sinh viên | `/api/v1/student-evidences` và các tuyến con                                                             | Liệt kê, tạo, xem, hủy, tải tệp minh chứng.                  |
| Minh chứng quản lý   | `/api/v1/evidences`, `/evidences/stats`, `/evidences/filters`, `/evidences/status`, `/evidences/approve` | Tìm kiếm, thống kê và xử lý trạng thái minh chứng.           |
| Quản trị             | `/api/v1/manager/accounts`, `/roles`, `/students`, `/classes`                                            | Quản lý tài khoản/role và dữ liệu sinh viên/lớp.             |
| Báo cáo              | `/api/v1/reports/overview`, `/analytics`, `/details`, `/details/export`                                  | Tổng quan, phân tích, chi tiết, xuất Excel.                  |

Đây là các đường dẫn tiêu biểu; schema request/response chính xác nằm trong handler/DTO/OpenAPI của mã nguồn và có thể thay đổi cùng phiên bản triển khai.

### 5.3 Dịch vụ ngoài và tệp

- PostgreSQL lưu dữ liệu nghiệp vụ.
- MinIO lưu ảnh/tệp nếu cấu hình trong môi trường chạy.
- Google Identity Services là tùy chọn cấu hình cho đăng nhập Google.
- Báo cáo chi tiết được xuất dạng `.xlsx`; chức năng import/export dữ liệu sinh viên dùng tệp theo luồng giao diện hiện có.

## 6. Mô hình dữ liệu khái quát

Schema hiện hành có các nhóm thực thể/quan hệ chính:

| Nhóm              | Thực thể tiêu biểu                                                   | Mục đích                                                                                                  |
| ----------------- | -------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| Tài khoản & quyền | `User`, `Role`, `Permission`, `Permission_Detail`, `User_Permission` | Tài khoản, role, quyền chức năng.                                                                         |
| Cơ cấu đào tạo    | `Student`, `Class`, `Major`, `Faculty`, `Lecturer`, `Class_Year`     | Liên kết sinh viên, lớp, ngành, khoa và giảng viên.                                                       |
| Hoạt động         | `Activity`, `Activity_Registration`, `Activity_Session`              | Thông tin sự kiện, đăng ký và phiên hoạt động theo schema/migration.                                      |
| Minh chứng        | `Evidence`, `Evidence_Review` (nếu migration áp dụng)                | Tệp minh chứng, trạng thái và dữ liệu xử lý liên quan.                                                    |
| Điểm/lịch sử      | `TrainingPoint`, dữ liệu tham gia theo schema hiện có                | Lưu dữ liệu điểm hoặc lịch sử được seed/triển khai. Không khẳng định đây là quy trình xét điểm toàn diện. |

Tên và chi tiết cột phải được lấy từ migration thực tế; mô hình khái niệm của đề cương/SRS bản cũ (Campaign, VerificationHistory, AuditLog, Notification, ActivityResult...) không được mặc định tồn tại trong schema hiện hành. Migration là nguồn xác định cấu trúc chạy.

## 7. Quy tắc nghiệp vụ hiện có

1. Các endpoint quản trị và xem xét dữ liệu được giới hạn theo role ở backend.
2. Sinh viên chỉ truy cập minh chứng gắn với tài khoản của mình.
3. Đăng ký hoạt động bị ràng buộc bởi trạng thái nhận đăng ký, số chỗ và chống đăng ký trùng theo logic hiện hành.
4. Trạng thái minh chứng được quản lý bởi API xử lý minh chứng; tên/ý nghĩa trạng thái khi hiển thị phải đồng bộ với enum/mapping trong mã nguồn.
5. Dữ liệu xóa/khóa tài khoản, hoạt động, sinh viên hoặc lớp có thể là cập nhật trạng thái/xóa logic; hành vi chính xác tùy endpoint và ràng buộc dữ liệu.
6. Bộ lọc và số liệu báo cáo chỉ có ý nghĩa trong phạm vi dữ liệu được truy vấn. Không thay thế điểm danh chính thức.
7. Quy chế điểm rèn luyện, giới hạn dung lượng/loại tệp, chính sách retention và quyền truy cập theo phạm vi lớp/khoa cần được xác nhận bởi nhóm/nhà trường.

## 8. Ma trận truy vết tóm tắt

| Yêu cầu | Khu vực giao diện                    | API/module                         | Dữ liệu chính                                                   |
| ------- | ------------------------------------ | ---------------------------------- | --------------------------------------------------------------- |
| FR-AUTH | `/login`, `/profile`                 | `routes_auth`, auth service        | `User`, `Role`                                                  |
| FR-USER | `/manager`                           | `routes_manager`                   | `User`, `Role`, permission schema                               |
| FR-DASH | `/dashboard`                         | `/dashboard/overview`              | Activity, registration, student aggregates                      |
| FR-ACT  | `/activities`, `/activities/:id`     | `routes_activity`                  | `Activity`, `Activity_Session`                                  |
| FR-PART | Chi tiết hoạt động, dashboard, hồ sơ | activity registration service      | `Activity_Registration`, `Student`, `Activity`                  |
| FR-EVID | `/evidence`                          | student-evidences/evidences routes | `Evidence`, registration, object storage                        |
| FR-HIST | `/profile`                           | auth/profile and activity services | User/student/activity/registration                              |
| FR-REP  | `/reports`                           | `routes_report`                    | Dữ liệu activity, registration, evidence, student/class/faculty |
| FR-DATA | `/manager`                           | `routes_manager`                   | Student, Class, Faculty, Major                                  |

## 9. Tiêu chí nghiệm thu phạm vi hiện tại

- Người dùng hợp lệ đăng nhập được; người chưa đăng nhập không truy cập được trang/API bảo vệ.
- Tài khoản theo role chỉ thấy/call được phần chức năng tương ứng; API từ chối role không có quyền.
- Người quản lý xem/tạo/cập nhật hoạt động và tài khoản trong các trường hợp hợp lệ.
- Người dùng được phép xem danh sách/chi tiết hoạt động; đăng ký thành công khi còn chỗ và bị từ chối khi trùng/đóng/đủ chỗ.
- Sinh viên chỉ xem dữ liệu minh chứng của mình; gửi/xem/hủy minh chứng theo điều kiện hợp lệ; người có quyền xử lý minh chứng.
- Dashboard và báo cáo tải được; lọc chi tiết và xuất Excel phản ánh đúng bộ lọc, với giới hạn xuất được thông báo.
- Hồ sơ/lịch sử hiển thị dữ liệu gắn đúng tài khoản.
- Phần nhập/quản lý sinh viên/lớp được rà soát riêng vì mã nguồn có nhưng không được nêu rõ trong bảng phân công.

Các tiêu chí trên là đề xuất nghiệm thu chức năng; cần chạy kiểm thử trên môi trường tích hợp và dữ liệu đại diện mới kết luận đạt.

## 10. Điểm cần nhóm xác nhận

- Danh mục role chính thức và quyền theo lớp/khoa, đặc biệt GVCN và ban cán sự.
- Quy tắc điểm rèn luyện và mối quan hệ giữa điểm của hoạt động, điểm tham gia và điểm học kỳ.
- Loại tệp/dung lượng tối đa minh chứng, retention và quyền tải/xóa.
- Mức độ hoàn thiện và người phụ trách phần quản lý sinh viên/lớp, đăng ký hoạt động và các chức năng ngoài dòng phân công.
- Báo cáo nào bắt buộc khi bảo vệ, phạm vi dữ liệu và quy cách Excel.
- Trình duyệt, hiệu năng, bảo mật vận hành và tiêu chí tiếp cận dùng cho nghiệm thu.

---

**Kết thúc SRS v1.1.0**
