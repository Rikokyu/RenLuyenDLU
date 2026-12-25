# Từ điển dữ liệu các bảng

Tên bảng và tên trường trong tài liệu được trình bày theo PascalCase để dễ đọc; tên cột vật lý trong PostgreSQL có thể dùng chữ thường và dấu gạch dưới.

**User (Id, FirstName, LastName, Gender, Dob, BirthPlace, Phone, Email, Password, Status, IdRole, ResponsibleFaculty, PasswordChanged, BirthCountry, BirthProvince, BirthWard, HomeAddress)**

Tân từ: Bảng User lưu tài khoản theo cấu trúc người dùng đang được hệ thống sử dụng. Id là khóa chính; IdRole tham chiếu Role để xác định vai trò. Password lưu giá trị băm mật khẩu, không lưu mật khẩu dạng rõ. Các trường địa chỉ và thông tin cá nhân phục vụ hồ sơ người dùng.

**Role (Id, Name, Status)**

Tân từ: Bảng Role lưu danh mục vai trò của cấu trúc tài khoản hiện hữu. Id là khóa chính; Name là tên vai trò và Status cho biết vai trò còn được sử dụng hay không.

**Users (Id, FullName, Username, Email, PasswordHash, RoleId, Unit, ClassCode, StudentId, Status, LastLogin, CreatedAt, UpdatedAt, Password, FirstName, LastName, AccountStatus, MustChangePassword, PasswordChangedAt)**

Tân từ: Bảng Users lưu tài khoản theo cấu trúc phục vụ các chức năng quản trị và phân quyền mới. Id là khóa chính; PasswordHash lưu mật khẩu đã băm; RoleId, Unit, ClassCode và StudentId lưu thông tin vai trò hoặc phạm vi gắn với tài khoản. Các trường thời gian ghi nhận tạo, cập nhật và đăng nhập gần nhất.

**Roles (Id, Code, Name, CreatedAt, Description)**

Tân từ: Bảng Roles lưu danh mục vai trò của cơ chế phân quyền mới. Code là mã vai trò dùng trong xử lý; Name và Description mô tả vai trò; Id là khóa chính.

**UserRoles (UserId, RoleId)**

Tân từ: Bảng UserRoles liên kết người dùng với vai trò theo quan hệ nhiều-nhiều. UserId tham chiếu Users.Id và RoleId tham chiếu Roles.Id; cặp khóa xác định vai trò được gán cho từng tài khoản.

**Permissions (Id, Code, Resource, Action, Name, Description, Status, CreatedAt)**

Tân từ: Bảng Permissions lưu danh mục quyền thao tác trên các tài nguyên của hệ thống. Code định danh quyền; Resource và Action cho biết quyền áp dụng lên chức năng nào và thao tác gì.

**RolePermissions (RoleId, PermissionId, DataScope)**

Tân từ: Bảng RolePermissions gán quyền cho vai trò. RoleId tham chiếu Roles.Id, PermissionId tham chiếu Permissions.Id; DataScope mô tả phạm vi dữ liệu mà vai trò được phép thao tác.

**Faculty (Id, FacultyCode, Name, Status)**

Tân từ: Bảng Faculty lưu thông tin khoa. Id là khóa chính; FacultyCode là mã khoa; Name và Status lần lượt cho biết tên và tình trạng hoạt động của khoa.

**Major (Id, MajorCode, Name, Status, IdFaculty)**

Tân từ: Bảng Major lưu ngành đào tạo thuộc khoa. IdFaculty tham chiếu Faculty.Id để xác định khoa quản lý ngành.

**Lecturer (Id, LecturerCode, IdFaculty, IdUser)**

Tân từ: Bảng Lecturer lưu hồ sơ giảng viên. Id là khóa chính; LecturerCode là mã giảng viên; IdFaculty tham chiếu Faculty.Id và IdUser liên kết với tài khoản User tương ứng.

**Class (Id, ClassCode, Name, Status, IdMajor, IdLecturer)**

Tân từ: Bảng Class lưu thông tin lớp học. IdMajor tham chiếu Major.Id để xác định ngành; IdLecturer liên kết giảng viên phụ trách lớp khi có thông tin phân công.

**Student (Id, StudentCode, IdClass, IdUser, AcademicStatus, IsInClass, ClassRoleId, StudyProgramId, UpdatedAt)**

Tân từ: Bảng Student lưu hồ sơ sinh viên. StudentCode là mã sinh viên; IdClass tham chiếu lớp, IdUser liên kết tài khoản. Các trường trạng thái và chương trình học phục vụ quản lý hồ sơ, lớp và vai trò sinh viên.

**SchoolYear (Id, Year, Semester)**

Tân từ: Bảng SchoolYear lưu thông tin năm học và học kỳ phục vụ tổ chức dữ liệu theo thời gian.

**ClassYear (IdClass, IdYear, Status)**

Tân từ: Bảng ClassYear liên kết lớp với năm học. IdClass tham chiếu Class.Id, IdYear tham chiếu SchoolYear.Id; Status thể hiện trạng thái của liên kết.

**StudentClasses (Id, StudentId, ClassId, StartedAt, EndedAt, IsCurrent, UpdatedAt)**

Tân từ: Bảng StudentClasses lưu lịch sử sinh viên thuộc các lớp. StudentId và ClassId lần lượt tham chiếu hồ sơ sinh viên và lớp; thời gian bắt đầu, kết thúc cùng IsCurrent xác định lớp hiện tại.

**ClassAdvisors (Id, ClassId, TeacherUserId, StartedAt, EndedAt, IsActive)**

Tân từ: Bảng ClassAdvisors lưu lịch sử phân công giảng viên cố vấn lớp. ClassId tham chiếu lớp; TeacherUserId xác định tài khoản giảng viên; các trường thời gian và IsActive biểu thị thời hạn phân công.

**Post (Id, Name, Status)**

Tân từ: Bảng Post lưu danh mục chức vụ hoặc vị trí công tác trong lớp, chẳng hạn lớp trưởng, bí thư.

**UserPost (IdUser, IdPost)**

Tân từ: Bảng UserPost liên kết tài khoản người dùng với chức vụ. IdUser tham chiếu User.Id và IdPost tham chiếu Post.Id.

**Activities (Id, ActivityCode, ActivityName, CategoryId, OrganizingUnitId, ParticipationMode, Description, Objectives, Status, CreatedBy, CreatedAt, UpdatedAt)**

Tân từ: Bảng Activities lưu thông tin hoạt động theo cấu trúc hoạt động mới đang được tích hợp. Id là khóa chính; CategoryId xác định loại hoạt động; CreatedBy ghi nhận người tạo; các trường còn lại mô tả nội dung, đơn vị tổ chức, cách tham gia và trạng thái.

**ActivityCategories (Id, Code, Name, Status, CreatedAt)**

Tân từ: Bảng ActivityCategories lưu danh mục phân loại hoạt động. Code là mã loại; Name là tên loại; Status cho biết loại còn được sử dụng hay không.

**Activity (Id, ActivityCode, Title, TimeBegin, TimeEnd, Slot, Detail, Score, Status, IdUser, IsDraft, RequiresRegistrationApproval, AllowClassEvidenceApproval, ActivityCategory, ParticipationType, SchoolYearId, UpdatedAt)**

Tân từ: Bảng Activity lưu hoạt động theo cấu trúc nghiệp vụ hiện hữu và được các chức năng cũ sử dụng. Id là khóa chính; IdUser ghi nhận người tạo; SchoolYearId gắn hoạt động với năm học. Bảng này được duy trì song song với Activities trong quá trình tích hợp các luồng chức năng.

**ActivityPeriod (Id, ActivityId, Name, RegistrationBegin, RegistrationEnd, TimeBegin, TimeEnd, Capacity, Location, UpdatedAt)**

Tân từ: Bảng ActivityPeriod lưu các đợt hoặc khung thời gian tổ chức và đăng ký của hoạt động. ActivityId liên kết đến hoạt động; Capacity giới hạn số lượng tham gia.

**ActivityPeriodClassAllocation (PeriodId, ClassId, Capacity)**

Tân từ: Bảng ActivityPeriodClassAllocation phân bổ chỉ tiêu của một đợt hoạt động cho từng lớp. PeriodId tham chiếu ActivityPeriod và ClassId tham chiếu Class.

**ActivitySessions (Id, ActivityId, SessionName, AcademicYear, Semester, Capacity, Location, SpecificLocation, RegistrationStartAt, RegistrationEndAt, StartAt, EndAt, EvidenceDeadlineAt, RequiresEvidence, Status, CreatedAt, UpdatedAt)**

Tân từ: Bảng ActivitySessions lưu các buổi hoặc phiên tổ chức của hoạt động theo cấu trúc mới. ActivityId liên kết hoạt động; các mốc thời gian quy định đăng ký, diễn ra và hạn nộp minh chứng; RequiresEvidence cho biết có yêu cầu minh chứng hay không.

**SessionTargetClasses (SessionId, ClassId, Capacity)**

Tân từ: Bảng SessionTargetClasses liên kết phiên hoạt động với các lớp được phép hoặc được chỉ tiêu tham gia. SessionId tham chiếu ActivitySessions và ClassId tham chiếu Class.

**ActivityRegistration (Id, RegisteredAt, Status, IdStudent, IdActivity, PeriodId, UpdatedAt)**

Tân từ: Bảng ActivityRegistration lưu lượt đăng ký hoạt động theo luồng hiện hữu. IdStudent tham chiếu sinh viên; IdActivity tham chiếu hoạt động; PeriodId xác định đợt đăng ký nếu có; Status lưu trạng thái đăng ký.

**Participations (Id, SessionId, StudentId, StudentClassHistoryId, RegistrationStatus, AttendanceStatus, CompletionStatus, RegisteredAt, CancelledAt, CheckedInAt, CheckedInBy, CompletedAt, CompletedBy, RegistrationId, UpdatedAt, IsAssigned)**

Tân từ: Bảng Participations lưu quá trình tham gia của sinh viên vào phiên hoạt động, bao gồm đăng ký, điểm danh và hoàn thành. SessionId và StudentId xác định phiên và sinh viên; RegistrationId liên kết lượt đăng ký cũ khi có; các trường trạng thái và thời gian ghi nhận tiến trình tham gia.

**ActivityReviewerAssignment (Id, ActivityId, ClassId, ReviewerUserId, ReviewStage, AssignedBy, StartedAt, EndedAt, IsActive, CreatedAt, UpdatedAt)**

Tân từ: Bảng ActivityReviewerAssignment lưu phân công người duyệt minh chứng theo hoạt động và lớp. ReviewerUserId là tài khoản người duyệt; AssignedBy ghi nhận người phân công; ReviewStage và khoảng thời gian xác định cấp duyệt và hiệu lực phân công.

**Evidence (Id, SubmitAt, Data, Status, IdAcregis, RejectionReason, UpdatedAt)**

Tân từ: Bảng Evidence lưu minh chứng theo luồng nghiệp vụ hiện hữu. IdAcregis liên kết lượt đăng ký hoạt động; Data lưu dữ liệu minh chứng; Status và RejectionReason ghi nhận kết quả xử lý và lý do từ chối.

**EvidenceUpload (EvidenceId, CreatedBy, RequestKey, Filename, MimeType, Sha256, Content, ObjectKey, AdditionalImages)**

Tân từ: Bảng EvidenceUpload lưu thông tin tệp được tải lên cho minh chứng. EvidenceId liên kết Evidence; thông tin loại tệp, mã băm và vị trí lưu hỗ trợ kiểm tra và truy xuất nội dung.

**EvidenceReview (Id, EvidenceId, ReviewerId, ReviewedAt, PreviousStatus, NewStatus, Reason)**

Tân từ: Bảng EvidenceReview lưu lịch sử xử lý minh chứng theo luồng hiện hữu, gồm người duyệt, thời điểm, trạng thái trước và sau khi duyệt cùng lý do xử lý.

**Evidences (Id, ParticipationId, SubmittedBy, StorageKey, FileName, MimeType, FileSize, Sha256, Status, RejectionReason, SubmittedAt, UpdatedAt)**

Tân từ: Bảng Evidences lưu minh chứng theo cấu trúc mới và gắn trực tiếp với lượt tham gia. ParticipationId xác định lượt tham gia; StorageKey định vị tệp trong kho lưu trữ; Status và RejectionReason ghi nhận kết quả duyệt.

**EvidenceReviews (Id, EvidenceId, ReviewerUserId, Stage, PreviousStatus, NewStatus, Reason, ReviewedAt)**

Tân từ: Bảng EvidenceReviews lưu lịch sử duyệt minh chứng theo cấu trúc mới. EvidenceId liên kết minh chứng; ReviewerUserId xác định người duyệt; Stage cho biết cấp duyệt; các trường trạng thái, lý do và thời điểm lưu vết xử lý.

**ActivityAttachment (Id, ActivityId, CreatedBy, Filename, ContentType, FileSize, ObjectKey, CreatedAt, PeriodId, UpdatedAt)**

Tân từ: Bảng ActivityAttachment lưu thông tin tệp đính kèm của hoạt động hoặc đợt hoạt động. ObjectKey là khóa truy xuất tệp trong kho lưu trữ; ActivityId và PeriodId xác định đối tượng mà tệp được gắn vào.

**Address (Id, Number, Street, Ward, District, City, Status)**

Tân từ: Bảng Address lưu thông tin địa chỉ dùng trong nghiệp vụ địa điểm hoạt động.

**AddressDetail (Id, Building, Note, IdAddress)**

Tân từ: Bảng AddressDetail lưu chi tiết địa điểm như tòa nhà và ghi chú. IdAddress tham chiếu Address.Id.

**AddressActivity (IdActivity, IdAddDetail)**

Tân từ: Bảng AddressActivity liên kết hoạt động với địa điểm chi tiết. IdActivity xác định hoạt động và IdAddDetail tham chiếu AddressDetail.Id.

**UserNotification (Id, UserId, EventKey, RelatedActivityId, Title, Message, TargetUrl, CreatedAt, ReadAt)**

Tân từ: Bảng UserNotification lưu thông báo trong hệ thống cho từng người dùng. UserId xác định người nhận; RelatedActivityId liên kết hoạt động liên quan; ReadAt ghi nhận thời điểm đã đọc.

**AppMigrations (Name, AppliedAt)**

Tân từ: Bảng AppMigrations ghi nhận các bước khởi tạo hoặc cập nhật cấu trúc do ứng dụng quản lý. Name định danh bước migration và AppliedAt lưu thời điểm đã áp dụng.

## Phân nhóm các bảng

| Nhóm | Các bảng | Vai trò |
|---|---|---|
| Tài khoản và phân quyền | User, Role, Users, Roles, UserRoles, Permissions, RolePermissions | Lưu hồ sơ tài khoản và bản đồng bộ cho mô hình RBAC; quản lý vai trò, quyền và phạm vi dữ liệu. |
| Đơn vị đào tạo và hồ sơ | Faculty, Major, Lecturer, Class, Student, SchoolYear, ClassYear, StudentClasses, ClassAdvisors, Post, UserPost | Tổ chức dữ liệu khoa, ngành, lớp; lưu hồ sơ sinh viên, giảng viên, lịch sử lớp và chức vụ trong lớp. |
| Hoạt động và đăng ký | Activities, ActivityCategories, Activity, ActivityPeriod, ActivityPeriodClassAllocation, ActivitySessions, SessionTargetClasses, ActivityRegistration, Participations, ActivityReviewerAssignment | Quản lý hoạt động, các đợt/buổi, chỉ tiêu theo lớp, đăng ký, trạng thái tham gia và phân công người duyệt. |
| Minh chứng và tệp | Evidence, EvidenceUpload, EvidenceReview, Evidences, EvidenceReviews, ActivityAttachment | Quản lý minh chứng theo các luồng hiện hữu và mới, tệp đính kèm cùng lịch sử xét duyệt. |
| Địa điểm | Address, AddressDetail, AddressActivity | Lưu địa chỉ và liên kết địa điểm với hoạt động. |
| Thông báo | UserNotification | Lưu thông báo trong ứng dụng theo từng tài khoản. |
| Kỹ thuật | AppMigrations | Ghi nhận các migration do ứng dụng áp dụng; không lưu dữ liệu nghiệp vụ. |
