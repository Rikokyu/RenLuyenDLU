# BÁO CÁO ĐỐI CHIẾU PHẠM VI DỰ ÁN

## Các nội dung phân công hiện tại còn thiếu so với đề cương

**Ngày:** 08/12/2026  
**Nguồn đối chiếu:** `Phân công công việc.docx`, đề cương đồ án và mã nguồn trong workspace `RenLuyenDLU`.

## 1. Cách đọc kết quả

- **Phân công** được dùng làm ranh giới phạm vi hiện tại. Bảng phân công ghi ngắn gọn ba nhóm việc: (1) Sidebar/Topbar, phân quyền, tạo tài khoản phía Admin, đăng nhập; (2) trang minh chứng, báo cáo thống kê; (3) dashboard, danh sách hoạt động, hồ sơ/lịch sử; đều gồm frontend/backend/database.
- **Đề cương** là mục tiêu tham chiếu rộng hơn, bao gồm các vai trò và quy trình nghiệp vụ chưa được nêu trong phân công.
- **Mã nguồn** cho thấy một số năng lực ngoài bảng phân công đã được xây dựng. Vì vậy, “không nêu trong phân công” không tự động có nghĩa “chưa có”; ngược lại, có file/màn hình/API cũng chưa đủ để kết luận yêu cầu đề cương đã được nghiệm thu.
- Mức đánh giá ở đây là phạm vi/chức năng quan sát được, không phải kết quả kiểm thử chấp nhận cuối cùng.

## 2. Tóm tắt

Những mảng được phân công rõ nhất — đăng nhập và role/tài khoản quản trị, dashboard/hoạt động/hồ sơ-lịch sử, minh chứng và báo cáo — đều có cấu phần tương ứng trong repository. Mã nguồn còn có đăng ký hoạt động; quản lý sinh viên/lớp; trang hồ sơ; báo cáo tổng quan, phân tích, chi tiết và xuất Excel.

Khoảng cách lớn so với đề cương nằm ở các quy trình nghiệp vụ lớp và rèn luyện toàn diện: quản lý/duyệt theo phạm vi lớp, điểm danh, xác nhận tham gia, tính và xét điểm rèn luyện chính thức, cảnh báo điểm, khiếu nại, quy trình hoạt động nhiều bước/đợt, thông báo và báo cáo riêng cho GVCN/ban cán sự. Các mục này không được thể hiện trong phân công và không thể xác nhận đầy đủ từ các luồng/API hiện tại.

## 3. Đối chiếu theo nhóm chức năng

| Nội dung đề cương | Phân công hiện tại | Bằng chứng trong workspace | Đánh giá khoảng cách |
|---|---|---|---|
| Đăng nhập; phân quyền; tạo tài khoản Admin | Được phân công trực tiếp | Login/password và Google login; API quản lý tài khoản/role; trang quản trị trong frontend | **Có phần cốt lõi.** Đề cương còn yêu cầu ma trận quyền chi tiết, audit/hành vi khóa tài khoản; cần nghiệm thu từng role/endpoint để xác nhận mức đầy đủ. |
| Dashboard tổng quan | Được phân công trực tiếp | Dashboard theo role; API `/dashboard/overview`; báo cáo có overview/analytics | **Có nền tảng.** Chưa xác nhận dashboard của từng vai trò có đủ toàn bộ KPI đề cương, đặc biệt cảnh báo điểm rèn luyện và tỷ lệ theo lớp/phong trào. |
| Danh sách, chi tiết và quản lý hoạt động | Được phân công trực tiếp | CRUD/list/detail hoạt động, ảnh, đăng ký; các API `/activities` | **Có phần chức năng chung.** Đề cương yêu cầu lọc theo khoa, quản lý đợt, công bố/đóng/hủy và các quy trình theo loại hoạt động; các phần này chưa thấy được bao phủ đầy đủ trong mô hình hiện tại. |
| Trang minh chứng; sinh viên nộp/xem trạng thái; người có quyền duyệt | Được phân công trực tiếp trang minh chứng; vai trò cụ thể chưa ghi trong bảng | API sinh viên nộp/xem/hủy/tải tệp; API quản lý lọc, xem, cập nhật trạng thái/duyệt | **Có luồng cốt lõi.** Chưa xác nhận lịch sử nhiều vòng duyệt, yêu cầu bổ sung có lý do, khiếu nại hoặc gắn kết quyết định duyệt với điểm rèn luyện chính thức. |
| Báo cáo thống kê | Được phân công trực tiếp | Báo cáo overview, analytics, details và export Excel | **Có báo cáo chung.** Đề cương yêu cầu thêm báo cáo theo lớp theo tháng/năm, danh sách lớp đánh dấu hoạt động theo sinh viên và xuất cho GVCN; cần kiểm tra có đúng định dạng/nội dung nghiệp vụ hay chưa. |
| Hồ sơ/lịch sử tham gia cá nhân | Được phân công trực tiếp | Trang profile và dữ liệu hoạt động/lịch sử | **Có phần cá nhân.** Chưa tương đương hồ sơ rèn luyện hoàn chỉnh theo năm/học kỳ, tổng điểm chính thức và timeline xử lý/đối soát. |
| Đăng ký hoạt động của sinh viên | Không nêu tường minh trong bảng phân công | Có đăng ký từ chi tiết hoạt động và kiểm tra điều kiện đăng ký ở backend | **Có trong mã nguồn, ngoài dòng phân công.** Chưa thấy đầy đủ hủy đăng ký, chốt danh sách và quy trình thông báo của đề cương. |
| Quản lý sinh viên/lớp/khoa; nhập/xuất dữ liệu | Không nêu tường minh trong bảng phân công | Có màn hình/endpoint quản lý sinh viên, lớp và dữ liệu tổ chức | **Có một phần trong mã nguồn.** Cần xác định người phụ trách, xác minh CRUD/import theo đề cương và tính toàn vẹn dữ liệu thực tế. |
| Ban cán sự quản lý danh sách hoạt động lớp, lọc và xuất danh sách cho GVCN | Không được phân công riêng | Role `CLASS_OFFICER` được cấp một số tuyến dashboard/hoạt động; chưa thấy luồng riêng trọn vẹn để quản lý danh sách lớp và xuất cho GVCN | **Thiếu hoặc chưa chứng minh.** Đây là khoảng cách đáng kể so với đề cương. |
| GVCN xem hoạt động/thống kê lớp, cảnh báo thành viên, duyệt minh chứng lớp, báo cáo lớp | Không được phân công riêng | Có role GVCN và một số quyền dashboard/hoạt động/minh chứng; báo cáo quản lý chủ yếu ở nhóm endpoint manager | **Một phần/chưa đủ chứng cứ.** Phân quyền theo đúng lớp phụ trách và báo cáo theo tháng/năm cần xác nhận; cảnh báo điểm và duyệt theo lớp chưa được chứng minh đầy đủ. |
| Trợ lý CTSV: KPI theo khoa/lớp, tỷ lệ theo lớp/phong trào, cảnh báo điểm | Không nêu rõ vai trò này trong phân công | Có role trợ lý CTSV, dashboard và báo cáo phân tích | **Một phần.** Chưa xác nhận có đủ các chỉ số/kịch bản cảnh báo được đề cương liệt kê và tính toán theo quy chế chính thức. |
| Giảng viên quản lý thông tin cơ bản, tìm sinh viên/hoạt động, duyệt minh chứng | Bảng phân công nhắc trang hoạt động/minh chứng nhưng không nêu vai trò/luồng riêng | Có chỉnh sửa hồ sơ giới hạn role, màn hình quản lý minh chứng và tìm/lọc một số dữ liệu | **Chưa rõ phạm vi/ủy quyền.** Cần xác định giảng viên nào có thể sửa trường gì, xem sinh viên nào và duyệt minh chứng nào. |
| Điểm danh/ghi nhận tham gia và tự động tích lũy điểm rèn luyện | Không nêu trong phân công | Có đăng ký, trạng thái minh chứng và báo cáo lượt tham gia; chưa thấy quy trình điểm danh chính thức hay tính điểm học kỳ đầu-cuối | **Khoảng cách chức năng lớn.** Đề cương mô tả xác nhận tham gia và tích lũy điểm; hiện không nên ghi nhận đây là tính năng hoàn thành nếu chưa triển khai và kiểm thử. |
| Khiếu nại/đề nghị xem xét lại điểm, nộp minh chứng bổ sung | Không nêu trong phân công | Chưa thấy luồng khiếu nại/điểm và xử lý vòng bổ sung hoàn chỉnh | **Chưa có bằng chứng.** Cần thiết kế trạng thái, người xử lý, lý do và lưu vết nếu đưa vào phạm vi. |
| Thông báo hoạt động qua email/in-app hoặc tích hợp nguồn thông tin | Không nêu trong phân công | Không thấy tích hợp email/thông báo nội bộ trong luồng chính; Google login là tích hợp xác thực riêng | **Chưa có bằng chứng.** Đây là chức năng quan trọng để giải quyết vấn đề thông báo thủ công nêu trong khảo sát đề cương. |
| Mô hình dữ liệu đề cương: năm học/học kỳ, điểm rèn luyện, đăng ký, minh chứng, quyền | Phân công yêu cầu có database nhưng không liệt kê lược đồ cụ thể | Schema hiện có nhiều thực thể liên quan; cần đối chiếu từng migration với ERD đề cương | **Một phần.** Tên/mô hình đã thay đổi theo hiện thực; các entity của SRS cũ như campaign độc lập, lịch sử duyệt đầy đủ, audit log/notification không được giả định đã có. |

## 4. Các khoảng trống cần ưu tiên

### Ưu tiên 1 — Quy trình xác nhận tham gia và điểm rèn luyện

Đề cương đặt mục tiêu xác nhận sinh viên tham gia, cộng điểm và cho tra cứu điểm theo thời gian. Hệ thống hiện có hoạt động, đăng ký, minh chứng, trạng thái duyệt và thống kê, nhưng các khái niệm này chưa tự động chứng minh một quy trình điểm danh/ghi nhận tham gia và chốt điểm rèn luyện theo học kỳ. Nhóm cần xác định nguồn điểm, công thức/quy chế, ai xác nhận, điều kiện cộng điểm và cách sửa sai.

### Ưu tiên 2 — Phân quyền thực tế theo lớp/khoa

Đề cương phân công quyền khác nhau cho Admin, trợ lý CTSV, giảng viên, GVCN, ban cán sự và sinh viên. Có role trong mã nguồn, nhưng cần kiểm thử dữ liệu theo đúng phạm vi: GVCN không xem/sửa lớp khác; ban cán sự chỉ thao tác lớp được giao; trợ lý chỉ làm trong khoa/phạm vi phù hợp. Danh sách role không tự nó chứng minh scope authorization.

### Ưu tiên 3 — Nghiệp vụ GVCN và ban cán sự

Thiếu đặc tả và bằng chứng rõ ràng cho bảng theo dõi hoạt động lớp, cảnh báo sinh viên, xuất danh sách cho GVCN, đánh dấu hoạt động theo từng sinh viên và báo cáo lớp theo tháng/năm. Đây là nhóm việc đề cương nêu nhưng bảng phân công chưa chỉ định người thực hiện.

### Ưu tiên 4 — Thông báo và khiếu nại

Khảo sát đề cương xác định thông báo thủ công là vấn đề cần giải quyết, đồng thời mô tả phản hồi/khiếu nại điểm. Bảng phân công chưa nhận các luồng này và repository hiện chưa cho thấy giải pháp thông báo hoặc khiếu nại hoàn chỉnh.

### Ưu tiên 5 — Tiêu chí nghiệm thu và vận hành

SRS bản cũ có nhiều yêu cầu nâng cao (hiệu năng định lượng, audit, WCAG, import, API/health, retention) chưa được phân công hoặc chưa có thước đo. Nhóm nên chốt yêu cầu nào là bắt buộc cho đồ án, yêu cầu nào là hướng phát triển; không tuyên bố đạt nếu chưa có tiêu chí và bằng chứng.

## 5. Kết luận

Theo bảng phân công, nhóm tập trung vào các trang quản trị/xác thực, dashboard-hoạt động-hồ sơ, minh chứng và báo cáo. Những mảng này có cấu phần triển khai rõ trong repository. Tuy nhiên, đề cương hướng tới một hệ thống rộng hơn, đặc biệt là quản lý nghiệp vụ lớp, điểm danh/xác nhận tham gia, tích lũy và khiếu nại điểm rèn luyện, cảnh báo và thông báo. Các nội dung này đang **chưa được phân công hoặc chưa có đủ bằng chứng để xem là đạt**.

Ngoài ra, mã nguồn đã có chức năng ngoài phần mô tả ngắn trong bảng phân công (đăng ký hoạt động, quản lý sinh viên/lớp, export Excel). Nhóm cần cập nhật lại bảng phân công hoặc biên bản nghiệm thu để thống nhất người phụ trách và trạng thái của các phần này.

## 6. Việc cần làm để xác nhận kết luận

1. Chạy nghiệm thu theo từng role trên frontend và gọi trực tiếp API để kiểm tra quyền.
2. Kiểm tra luồng đăng ký khi đủ chỗ, hết hạn, trùng đăng ký và quyền hủy.
3. Kiểm tra upload, tải, trạng thái duyệt, giới hạn tệp và truy cập chéo minh chứng.
4. So sánh KPI/báo cáo với dữ liệu nguồn cho các phạm vi khoa/lớp/kỳ; xác nhận biểu mẫu xuất theo đề cương.
5. Đối chiếu migration triển khai với ERD và quy chế điểm rèn luyện của trường.
6. Cập nhật phân công cho các chức năng hiện có nhưng chưa được giao tên người phụ trách.

---

**Kết thúc báo cáo đối chiếu**
