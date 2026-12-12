-- Seed data for the CNTT Manager scope. Student records are representative
-- samples from docs/mau_import_625_sinh_vien_10_lop_cap_nhat.xlsx; the full
-- workbook is intentionally not imported here.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

INSERT INTO Role VALUES
(1,'Admin',1),
(2,'Trợ lý công tác sinh viên',1),
(3,'Giảng viên chủ nhiệm / Ban cán sự',1),
(4,'Sinh viên',1);

INSERT INTO "User" (
    ID, FirstName, LastName, Gender, DOB, BirthPlace, Phone, Email, Password,
    Status, IdRole, ResponsibleFaculty, Password_Changed
) VALUES
(1,'Nguyễn Trung','Hiệp','Nam','2003-01-10','Đà Lạt','0901000001','2312610@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,1,'',FALSE),
(2,'Nguyễn Trọng','Hiếu','Nam','1980-01-15','Đà Lạt','0901000002','hieunt@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,2,'Công nghệ thông tin',FALSE),
(3,'Nguyễn Văn','An','Nam','1980-01-15','TP. Hồ Chí Minh','0901000007','annv@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,3,'Công nghệ thông tin',FALSE),
(4,'Trần Thị Bích','Hạnh','Nữ','1982-02-20','Hà Nội','0901000008','hanhtt@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,3,'Công nghệ thông tin',FALSE),
(5,'Lê Minh','Quang','Nam','1984-03-10','Bình Dương','0901000009','quanglm@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,3,'Công nghệ thông tin',FALSE),
(6,'Đặng Hoàng','Long','Nam','1985-04-12','Đồng Nai','0901000010','longdh@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,3,'Công nghệ thông tin',FALSE),
(7,'Bùi Thanh','Tùng','Nam','1986-05-18','Cần Thơ','0901000011','tungbt@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,3,'Công nghệ thông tin',FALSE),
(8,'Võ Thị Thu','Hà','Nữ','1987-06-22','Đà Nẵng','0901000012','havt@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,3,'Công nghệ thông tin',FALSE),
(9,'Đỗ Ngọc','Sơn','Nam','1983-07-08','Quảng Nam','0901000013','sondn@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,3,'Công nghệ thông tin',FALSE),
(10,'Hoàng Minh','Đức','Nam','1981-08-25','Gia Lai','0901000014','duchm@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,3,'Công nghệ thông tin',FALSE),
(11,'Vũ Anh','Tuấn','Nam','1988-09-30','Nghệ An','0901000015','tuanva@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,3,'Công nghệ thông tin',FALSE),
(12,'Dương Thị Ngọc','Lan','Nữ','1989-10-11','Khánh Hòa','0901000016','landt@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,3,'Công nghệ thông tin',FALSE),
(13,'Dương Hoài','Linh','Nữ','2004-08-21','Tỉnh Đắk Lắk','','2346a001@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,4,'',FALSE),
(14,'Phạm Gia','Thúy','Nữ','2003-01-26','Tỉnh Quảng Ngãi','','2346b001@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,4,'',FALSE),
(15,'Lê Hoàng','Thu','Nam','2004-01-08','Thành phố Hồ Chí Minh','','2347a001@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,4,'',FALSE),
(16,'Lưu Hà','Xuân','Nam','2003-11-01','Tỉnh Ninh Thuận','','2347b001@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,4,'',FALSE),
(17,'Phạm Gia','Nghĩa','Nam','2003-05-18','Tỉnh Bình Định','','2347c001@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,4,'',FALSE),
(18,'Nguyễn Thị','Yến','Nam','2004-09-02','Tỉnh Lâm Đồng','','2348a001@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,4,'',FALSE),
(19,'Nguyễn Minh','Dũng','Nam','2005-12-03','Thành phố Hồ Chí Minh','','2348b001@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,4,'',FALSE),
(20,'Trương Minh','Hiếu','Nam','2005-09-02','Tỉnh Lâm Đồng','','2349a001@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,4,'',FALSE),
(21,'Trương Minh','Mạnh','Nam','2005-04-12','Tỉnh Khánh Hòa','','2349b001@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,4,'',FALSE),
(22,'Mai Quốc','Việt','Nam','2004-01-01','Tỉnh Phú Yên','','2349c001@dlu.edu.vn',crypt('DLU@2026',gen_salt('bf',10)),1,4,'',FALSE);

UPDATE "User" SET Password = crypt('DLU@2026', gen_salt('bf', 10)), Password_Changed = FALSE;

INSERT INTO Faculty VALUES
(1,'CT','Công nghệ thông tin',1);

INSERT INTO Major VALUES
(1,'CQ22CT-PM','Công nghệ phần mềm khóa 22',1,1),
(2,'CQ22CT-MMT','Mạng máy tính khóa 22',1,1),
(3,'CQ23CT-MMT','Mạng máy tính khóa 23',1,1),
(4,'CQ23CT-PM','Công nghệ phần mềm khóa 23',1,1),
(5,'CQ24CT-MMT','Mạng máy tính khóa 24',1,1),
(6,'CQ24CT-PM','Công nghệ phần mềm khóa 24',1,1),
(7,'CQ25CT-PM','Công nghệ phần mềm khóa 25',1,1),
(8,'CQ25CT-MMT','Mạng máy tính khóa 25',1,1);

INSERT INTO Lecturer VALUES
(1,'GV001',1,3),(2,'GV002',1,4),(3,'GV003',1,5),(4,'GV004',1,6),(5,'GV005',1,7),
(6,'GV006',1,8),(7,'GV007',1,9),(8,'GV008',1,10),(9,'GV009',1,11),(10,'GV010',1,12);

INSERT INTO Class VALUES
(1,'ITK46A','Lớp ITK46A',1,1,1),(2,'ITK46B','Lớp ITK46B',1,1,2),
(3,'ITK47A','Lớp ITK47A',1,3,3),(4,'ITK47B','Lớp ITK47B',1,4,4),
(5,'ITK47C','Lớp ITK47C',1,4,5),(6,'ITK48A','Lớp ITK48A',1,5,6),
(7,'ITK48B','Lớp ITK48B',1,6,7),(8,'ITK49A','Lớp ITK49A',1,7,8),
(9,'ITK49B','Lớp ITK49B',1,7,9),(10,'ITK49C','Lớp ITK49C',1,7,10);

INSERT INTO Student (ID, Student_Code, IdClass, IdUser) VALUES
(1,'2346A001',1,13),(2,'2346B001',2,14),(3,'2347A001',3,15),(4,'2347B001',4,16),
(5,'2347C001',5,17),(6,'2348A001',6,18),(7,'2348B001',7,19),(8,'2349A001',8,20),
(9,'2349B001',9,21),(10,'2349C001',10,22);

INSERT INTO School_Year VALUES
(1,'2025-2026',1),(2,'2025-2026',2),(3,'2025-2026',3),(4,'2026-2027',1),(5,'2026-2027',2),
(6,'2026-2027',3),(7,'2027-2028',1),(8,'2027-2028',2),(9,'2027-2028',3),(10,'2028-2029',1);

INSERT INTO Class_Year VALUES
(1,1,1),(2,1,1),(3,2,1),(4,2,1),(5,3,1),(6,3,1),(7,4,1),(8,4,1),(9,5,1),(10,5,1);

INSERT INTO Post VALUES
(1,'Giảng viên chủ nhiệm',1),(2,'Lớp trưởng',1),(3,'Bí thư lớp',1),(4,'Bí thư khoa',1);

INSERT INTO User_Post VALUES
(3,1),(4,1),(5,1),(6,1),(7,1),(8,1),(9,1),(10,1),(11,1),(12,1);

INSERT INTO Activity VALUES
(1,'ACT01','Chiến dịch Mùa hè xanh','2026-07-01 07:00:00','2026-07-15 17:00:00',50,'Hỗ trợ cộng đồng',0,1,3),
(2,'ACT02','Hội thảo AI trong giáo dục','2026-09-10 08:00:00','2026-09-10 11:30:00',100,'Ứng dụng AI trong học tập',0,1,4),
(3,'ACT03','Ngày hội việc làm','2026-09-20 08:00:00','2026-09-20 16:30:00',200,'Kết nối doanh nghiệp',0,1,5),
(4,'ACT04','Hiến máu nhân đạo','2026-10-05 07:30:00','2026-10-05 11:30:00',150,'Hiến máu tình nguyện',0,1,6),
(5,'ACT05','Cuộc thi lập trình','2026-10-15 08:00:00','2026-10-15 17:00:00',80,'Thi phát triển phần mềm',0,1,7),
(6,'ACT06','Seminar kỹ năng mềm','2026-12-14 13:30:00','2026-12-14 16:30:00',120,'Kỹ năng giao tiếp',0,1,8),
(7,'ACT07','Ngày hội văn hóa','2026-12-16 08:00:00','2026-12-16 16:00:00',300,'Giao lưu văn hóa',0,1,9),
(8,'ACT08','Tập huấn an toàn thông tin','2026-12-19 08:00:00','2026-12-19 11:00:00',100,'An toàn thông tin',0,1,10),
(9,'ACT09','Giải chạy sinh viên','2026-12-22 05:30:00','2026-12-22 09:30:00',500,'Rèn luyện thể chất',0,1,11),
(10,'ACT10','Tọa đàm nghề nghiệp','2026-12-28 08:00:00','2026-12-28 11:30:00',180,'Định hướng nghề nghiệp',0,1,12),
(11,'ACT11','Ngày hội sáng tạo sinh viên','2027-01-05 08:00:00','2027-01-05 16:00:00',250,'Trưng bày dự án và giao lưu ý tưởng sáng tạo',0,1,3),
(12,'ACT12','Workshop kỹ năng phỏng vấn','2027-01-12 13:30:00','2027-01-12 16:30:00',100,'Thực hành viết CV và phỏng vấn tuyển dụng',0,1,4),
(13,'ACT13','Tập huấn sơ cấp cứu','2027-01-18 07:30:00','2027-01-18 11:30:00',80,'Trang bị kỹ năng sơ cấp cứu cơ bản',0,1,5),
(14,'ACT14','Hội thảo an ninh mạng','2027-01-25 08:00:00','2027-01-25 12:00:00',150,'Nhận diện rủi ro và bảo vệ dữ liệu cá nhân',0,1,6),
(15,'ACT15','Giải thể thao sinh viên','2027-02-02 07:00:00','2027-02-02 17:00:00',400,'Giao lưu thể thao và rèn luyện sức khỏe',0,1,7);

INSERT INTO Activity_Registration VALUES
(1,'2026-06-15 08:30:00',1,1,1),(2,'2026-06-16 09:15:00',1,2,2),
(3,'2026-08-20 14:00:00',1,3,3),(4,'2026-09-01 10:00:00',1,4,4),
(5,'2026-09-02 10:30:00',1,5,5),(6,'2026-09-05 11:00:00',1,6,6),
(7,'2026-09-06 13:15:00',1,7,7),(8,'2026-09-07 14:20:00',1,8,8),
(9,'2026-09-08 15:10:00',1,9,9),(10,'2026-09-09 16:00:00',1,10,10);

INSERT INTO Evidence (ID,Data,SubmitAt,Status,IdAcRegis) VALUES
(1,'https://storage.university.edu.vn/evidence/sv001_act01.jpg','2026-07-16 08:30:00',1,1),
(2,'https://storage.university.edu.vn/evidence/sv002_act02.pdf','2026-09-10 12:00:00',1,2),
(3,'https://storage.university.edu.vn/evidence/sv003_act03.png','2026-09-21 09:00:00',1,3),
(4,'https://storage.university.edu.vn/evidence/sv004_act04.jpg','2026-10-06 08:15:00',1,4),
(5,'https://storage.university.edu.vn/evidence/sv005_act05.pdf','2026-10-16 09:20:00',1,5),
(6,'https://storage.university.edu.vn/evidence/sv006_act06.jpg','2026-12-15 08:45:00',0,6),
(7,'https://storage.university.edu.vn/evidence/sv007_act07.png','2026-12-17 10:30:00',0,7),
(8,'https://storage.university.edu.vn/evidence/sv008_act08.pdf','2026-12-20 11:00:00',0,8),
(9,'https://storage.university.edu.vn/evidence/sv009_act09.jpg','2026-12-23 08:00:00',0,9),
(10,'https://storage.university.edu.vn/evidence/sv010_act10.pdf','2026-12-29 09:00:00',0,10);

INSERT INTO Address VALUES
(1,'280','An Dương Vương','Phường 4','Quận 5','TP. Hồ Chí Minh',1),
(2,'135','Nam Kỳ Khởi Nghĩa','Phường Bến Thành','Quận 1','TP. Hồ Chí Minh',1),
(3,'01','Nguyễn Tất Thành','Phường 8','Tuy Hòa','Phú Yên',1),
(4,'268','Lý Thường Kiệt','Phường 14','Quận 10','TP. Hồ Chí Minh',1),
(5,'12','Trần Phú','Phường Hải Châu','Hải Châu','Đà Nẵng',1),
(6,'45','Nguyễn Huệ','Phường Bến Nghé','Quận 1','TP. Hồ Chí Minh',1),
(7,'78','Điện Biên Phủ','Phường 17','Bình Thạnh','TP. Hồ Chí Minh',1),
(8,'100','Hoàng Diệu','Phường Minh An','Hội An','Quảng Nam',1),
(9,'56','Lê Duẩn','Phường Thạch Thang','Hải Châu','Đà Nẵng',1),
(10,'22','Nguyễn Văn Linh','Phường Tân Phong','Quận 7','TP. Hồ Chí Minh',1),
(11,'15','Đinh Tiên Hoàng','Phường 2','Đà Lạt','Lâm Đồng',1),
(12,'45','Trần Hưng Đạo','Phường 10','Đà Lạt','Lâm Đồng',1),
(13,'02','Lê Đại Hành','Phường 1','Đà Lạt','Lâm Đồng',1),
(14,'08','Phù Đổng Thiên Vương','Phường 8','Đà Lạt','Lâm Đồng',1),
(15,'12','Nguyễn Công Trứ','Phường 8','Đà Lạt','Lâm Đồng',1);

INSERT INTO Address_Detail VALUES
(1,'Tòa nhà B','Hội trường B.601',1),(2,'Khu A','Sân trung tâm',2),(3,'Tòa nhà C','Phòng C.201',3),
(4,'Tòa nhà D','Phòng D.302',4),(5,'Nhà đa năng','Sảnh chính',5),(6,'Tòa nhà E','Hội trường E.101',6),
(7,'Tòa nhà F','Phòng F.305',7),(8,'Khu thể thao','Sân bóng số 1',8),(9,'Tòa nhà G','Phòng G.202',9),
(10,'Tòa nhà H','Hội trường H.501',10),(11,'Nhà A','Hội trường A.301',11),
(12,'Tòa nhà B','Phòng B.204',12),(13,'Nhà đa năng','Phòng sơ cấp cứu',13),
(14,'Tòa nhà C','Hội trường C.401',14),(15,'Khu thể thao','Sân vận động',15);

INSERT INTO Address_Activity VALUES
(1,2),(2,1),(3,3),(4,4),(5,5),(6,6),(7,7),(8,8),(9,9),(10,10),
(11,11),(12,12),(13,13),(14,14),(15,15);

INSERT INTO Permission VALUES
(1,'Quản trị hệ thống'),(2,'Quản lý hoạt động'),(3,'Tham gia hoạt động'),(4,'Nộp minh chứng'),
(5,'Duyệt minh chứng'),(6,'Quản lý người dùng'),(7,'Quản lý sinh viên'),(8,'Quản lý giảng viên'),
(9,'Xem báo cáo'),(10,'Quản lý quyền');

INSERT INTO Permission_Detail VALUES
(1,'Xem bảng tin / Tin tức hệ thống','DASHBOARD_NEWS',TRUE,1),
(2,'Xem tổng quan số lượng hoạt động, tỷ lệ tham gia','DASHBOARD_OVERVIEW',TRUE,9),
(4,'Xem danh sách hoạt động (đang / sắp diễn ra)','ACTIVITY_LIST',TRUE,2),
(5,'Thêm, Xóa, Sửa thông tin hoạt động','ACTIVITY_MANAGE',TRUE,2),
(6,'Đăng ký tham gia hoạt động','ACTIVITY_REGISTER',TRUE,3),
(7,'Xem danh sách sinh viên tham gia hoạt động','ACTIVITY_PARTICIPANTS',TRUE,2),
(8,'Xuất danh sách hoạt động mới nhất','ACTIVITY_EXPORT',TRUE,2),
(9,'Xem / Lọc danh sách người dùng','USER_LIST',TRUE,6),
(10,'Thêm, Xóa, Sửa thông tin Khoa, Lớp','FACULTY_CLASS_MANAGE',TRUE,7),
(11,'Thêm, Xóa, Sửa người dùng','USER_MANAGE',TRUE,6),
(12,'Phân quyền hệ thống / Gán Role','ROLE_ASSIGN',TRUE,10),
(13,'Nộp minh chứng','EVIDENCE_SUBMIT',TRUE,4),
(14,'Xem thông tin minh chứng','EVIDENCE_VIEW',TRUE,5),
(15,'Duyệt / Từ chối minh chứng','EVIDENCE_REVIEW',TRUE,5),
(16,'Xem / Xuất báo cáo số lượng, tỷ lệ tham gia','REPORT_PARTICIPATION',TRUE,9),
(17,'Xuất danh sách đánh dấu hoạt động của một sinh viên','REPORT_STUDENT_ACTIVITY',TRUE,9),
(18,'Xem và cập nhật hồ sơ cá nhân','PROFILE_MANAGE',TRUE,1);

INSERT INTO User_Permission (IdUser, IdPermission, Licensed)
SELECT u.ID, role_permissions.permission_id, TRUE
FROM "User" u
JOIN (VALUES
    (1, 1), (1, 2), (1, 3), (1, 4), (1, 5),
    (1, 6), (1, 7), (1, 8), (1, 9), (1, 10),
    (2, 2), (2, 5), (2, 6), (2, 7), (2, 8), (2, 9),
    (3, 2), (3, 7), (3, 9),
    (4, 2), (4, 3), (4, 4)
) AS role_permissions(role_id, permission_id) ON role_permissions.role_id = u.IdRole;

\ir seed_activity_demo.sql
