-- =========================================================
-- FILE: create_table.sql
-- Database: PostgreSQL
-- BBRY / Student Activity Management System
-- =========================================================

-- Xóa bảng nếu đã tồn tại (theo thứ tự phụ thuộc)
DROP TABLE IF EXISTS User_Permission CASCADE;
DROP TABLE IF EXISTS Permission_Detail CASCADE;
DROP TABLE IF EXISTS Permission CASCADE;
DROP TABLE IF EXISTS User_Notification CASCADE;
DROP TABLE IF EXISTS Activity_Reviewer_Assignment CASCADE;
DROP TABLE IF EXISTS Evidence_Upload CASCADE;
DROP TABLE IF EXISTS Evidence_Review CASCADE;
DROP TABLE IF EXISTS Address_Activity CASCADE;
DROP TABLE IF EXISTS Address_Detail CASCADE;
DROP TABLE IF EXISTS Address CASCADE;
DROP TABLE IF EXISTS Evidence CASCADE;
DROP TABLE IF EXISTS Activity_Registration CASCADE;
DROP TABLE IF EXISTS Activity_Period_Class_Allocation CASCADE;
DROP TABLE IF EXISTS Activity_Period CASCADE;
DROP TABLE IF EXISTS Activity_Attachment CASCADE;
DROP TABLE IF EXISTS Activity CASCADE;
DROP TABLE IF EXISTS User_Post CASCADE;
DROP TABLE IF EXISTS Post CASCADE;
DROP TABLE IF EXISTS TrainingPoint CASCADE;
DROP TABLE IF EXISTS Class_Year CASCADE;
DROP TABLE IF EXISTS School_Year CASCADE;
DROP TABLE IF EXISTS Student CASCADE;
DROP TABLE IF EXISTS Class CASCADE;
DROP TABLE IF EXISTS Major CASCADE;
DROP TABLE IF EXISTS Lecturer CASCADE;
DROP TABLE IF EXISTS Faculty CASCADE;
DROP TABLE IF EXISTS "User" CASCADE;
DROP TABLE IF EXISTS Role CASCADE;

-- =========================================================
-- 1. ROLE
-- =========================================================
CREATE TABLE Role (
    ID BIGINT PRIMARY KEY,
    Name TEXT NOT NULL,
    Status INT DEFAULT 1
);

-- =========================================================
-- 2. USER
-- "User" được đặt trong dấu ngoặc kép vì USER là từ khóa
-- đặc biệt trong PostgreSQL.
-- =========================================================
CREATE TABLE "User" (
    ID BIGINT PRIMARY KEY,
    FirstName TEXT NOT NULL,
    LastName TEXT NOT NULL,
    Gender TEXT NOT NULL,
    DOB DATE NOT NULL,
    BirthPlace TEXT,
    Phone TEXT NOT NULL,
    Email TEXT NOT NULL UNIQUE,
    Password TEXT NOT NULL,
    Status INT DEFAULT 1,
    IdRole BIGINT,
    ResponsibleFaculty TEXT NOT NULL DEFAULT '',
    Password_Changed BOOLEAN NOT NULL DEFAULT FALSE,
    Birth_Country TEXT NOT NULL DEFAULT '',
    Birth_Province TEXT NOT NULL DEFAULT '',
    Birth_Ward TEXT NOT NULL DEFAULT '',
    Home_Address TEXT NOT NULL DEFAULT '',
    CONSTRAINT fk_user_role
        FOREIGN KEY (IdRole) REFERENCES Role(ID)
);

-- =========================================================
-- 3. FACULTY
-- =========================================================
CREATE TABLE Faculty (
    ID BIGINT PRIMARY KEY,
    Faculty_Code TEXT NOT NULL,
    Name TEXT NOT NULL,
    Status INT DEFAULT 1
);

-- =========================================================
-- 4. MAJOR
-- =========================================================
CREATE TABLE Major (
    ID BIGINT PRIMARY KEY,
    Major_Code TEXT NOT NULL,
    Name TEXT NOT NULL,
    Status INT DEFAULT 1,
    IdFaculty BIGINT,
    CONSTRAINT fk_major_faculty
        FOREIGN KEY (IdFaculty) REFERENCES Faculty(ID)
);

-- =========================================================
-- 5. LECTURER
-- =========================================================
CREATE TABLE Lecturer (
    ID BIGINT PRIMARY KEY,
    Lecturer_Code TEXT NOT NULL,
    IdFaculty BIGINT,
    IdUser BIGINT,
    CONSTRAINT fk_lecturer_faculty
        FOREIGN KEY (IdFaculty) REFERENCES Faculty(ID),
    CONSTRAINT fk_lecturer_user
        FOREIGN KEY (IdUser) REFERENCES "User"(ID)
);

-- =========================================================
-- 6. CLASS
-- =========================================================
CREATE TABLE Class (
    ID BIGINT PRIMARY KEY,
    Class_Code TEXT NOT NULL,
    Name TEXT NOT NULL,
    Status INT DEFAULT 1,
    IdMajor BIGINT,
    IdLecturer BIGINT,
    CONSTRAINT fk_class_major
        FOREIGN KEY (IdMajor) REFERENCES Major(ID),
    CONSTRAINT fk_class_lecturer
        FOREIGN KEY (IdLecturer) REFERENCES Lecturer(ID)
);

-- =========================================================
-- 7. STUDENT
-- =========================================================
CREATE TABLE Student (
    ID BIGINT PRIMARY KEY,
    Student_Code TEXT NOT NULL,
    IdClass BIGINT,
    IdUser BIGINT,
    Is_In_Class BOOLEAN NOT NULL DEFAULT TRUE,
    Class_Role_ID INTEGER NOT NULL DEFAULT 0,
    Study_Program_ID TEXT NOT NULL DEFAULT '',
    Academic_Status TEXT NOT NULL DEFAULT 'STUDYING'
        CHECK (Academic_Status IN ('STUDYING', 'LEAVE', 'RESERVED', 'SUSPENDED', 'GRADUATED', 'OTHER')),
    CONSTRAINT fk_student_class
        FOREIGN KEY (IdClass) REFERENCES Class(ID),
    CONSTRAINT fk_student_user
        FOREIGN KEY (IdUser) REFERENCES "User"(ID)
);

-- =========================================================
-- 8. SCHOOL_YEAR
-- =========================================================
CREATE TABLE School_Year (
    ID BIGINT PRIMARY KEY,
    Year TEXT NOT NULL,
    Semester INT NOT NULL
);

-- =========================================================
-- 9. CLASS_YEAR
-- =========================================================
CREATE TABLE Class_Year (
    IdClass BIGINT NOT NULL,
    IdYear BIGINT NOT NULL,
    Status INT DEFAULT 1,
    PRIMARY KEY (IdClass, IdYear),
    CONSTRAINT fk_class_year_class
        FOREIGN KEY (IdClass) REFERENCES Class(ID),
    CONSTRAINT fk_class_year_year
        FOREIGN KEY (IdYear) REFERENCES School_Year(ID)
);

-- =========================================================
-- 10. TRAINING_POINT
-- =========================================================
CREATE TABLE TrainingPoint (
    ID BIGINT PRIMARY KEY,
    ScoreYourself INT DEFAULT 0,
    ScoreClass INT DEFAULT 0,
    ScoreFaculty INT DEFAULT 0,
    LastScore INT DEFAULT 0,
    Status INT DEFAULT 1,
    IdStudent BIGINT,
    IdYear BIGINT,
    CONSTRAINT fk_training_point_student
        FOREIGN KEY (IdStudent) REFERENCES Student(ID),
    CONSTRAINT fk_training_point_year
        FOREIGN KEY (IdYear) REFERENCES School_Year(ID)
);

-- =========================================================
-- 11. POST
-- =========================================================
CREATE TABLE Post (
    ID BIGINT PRIMARY KEY,
    Name TEXT NOT NULL,
    Status INT DEFAULT 1
);

-- =========================================================
-- 12. USER_POST
-- =========================================================
CREATE TABLE User_Post (
    IdUser BIGINT NOT NULL,
    IdPost BIGINT NOT NULL,
    PRIMARY KEY (IdUser, IdPost),
    CONSTRAINT fk_user_post_user
        FOREIGN KEY (IdUser) REFERENCES "User"(ID),
    CONSTRAINT fk_user_post_post
        FOREIGN KEY (IdPost) REFERENCES Post(ID)
);

-- =========================================================
-- 13. ACTIVITY
-- =========================================================
CREATE TABLE Activity (
    ID BIGINT PRIMARY KEY,
    Activity_Code TEXT NOT NULL,
    Title TEXT NOT NULL,
    TimeBegin TIMESTAMP NOT NULL,
    TimeEnd TIMESTAMP NOT NULL,
    Slot INT CHECK (Slot > 0),
    Detail TEXT,
    Score INT DEFAULT 0,
    Status INT DEFAULT 1,
    IdUser BIGINT,
    Is_Draft BOOLEAN NOT NULL DEFAULT FALSE,
    Requires_Registration_Approval BOOLEAN NOT NULL DEFAULT FALSE,
    Allow_Class_Evidence_Approval BOOLEAN NOT NULL DEFAULT FALSE,
    Activity_Category TEXT,
    Participation_Type TEXT NOT NULL DEFAULT 'Tự nguyện',
    School_Year_ID BIGINT,
    CONSTRAINT fk_activity_user
        FOREIGN KEY (IdUser) REFERENCES "User"(ID),
    CONSTRAINT fk_activity_school_year
        FOREIGN KEY (School_Year_ID) REFERENCES School_Year(ID),
    CONSTRAINT chk_activity_time
        CHECK (TimeEnd > TimeBegin)
);

-- =========================================================
-- 14. ACTIVITY_PERIOD
-- =========================================================
CREATE TABLE Activity_Period (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Activity_ID BIGINT NOT NULL,
    Name TEXT NOT NULL,
    Registration_Begin TIMESTAMPTZ NOT NULL,
    Registration_End TIMESTAMPTZ NOT NULL,
    Time_Begin TIMESTAMPTZ NOT NULL,
    Time_End TIMESTAMPTZ NOT NULL,
    Capacity INTEGER NOT NULL CHECK (Capacity > 0),
    Location TEXT NOT NULL DEFAULT '',
    CONSTRAINT fk_activity_period_activity
        FOREIGN KEY (Activity_ID) REFERENCES Activity(ID) ON DELETE CASCADE,
    CONSTRAINT chk_activity_period_registration
        CHECK (Registration_End >= Registration_Begin),
    CONSTRAINT chk_activity_period_time
        CHECK (Time_End > Time_Begin)
);

CREATE TABLE Activity_Period_Class_Allocation (
    Period_ID BIGINT NOT NULL,
    Class_ID BIGINT NOT NULL,
    Capacity INTEGER NOT NULL CHECK (Capacity > 0),
    PRIMARY KEY (Period_ID, Class_ID),
    CONSTRAINT fk_period_class_allocation_period
        FOREIGN KEY (Period_ID) REFERENCES Activity_Period(ID) ON DELETE CASCADE,
    CONSTRAINT fk_period_class_allocation_class
        FOREIGN KEY (Class_ID) REFERENCES Class(ID) ON DELETE CASCADE
);

-- =========================================================
-- 15. ACTIVITY_REVIEWER_ASSIGNMENT
-- =========================================================
CREATE TABLE Activity_Reviewer_Assignment (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Activity_ID BIGINT NOT NULL,
    Class_ID BIGINT NOT NULL,
    Reviewer_User_ID BIGINT NOT NULL,
    Review_Stage TEXT NOT NULL CHECK (Review_Stage IN ('PRELIMINARY', 'FINAL')),
    Assigned_By BIGINT,
    Started_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    Ended_At TIMESTAMPTZ,
    Is_Active BOOLEAN NOT NULL DEFAULT TRUE,
    Created_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    Updated_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_reviewer_assignment_activity
        FOREIGN KEY (Activity_ID) REFERENCES Activity(ID) ON DELETE CASCADE,
    CONSTRAINT fk_reviewer_assignment_class
        FOREIGN KEY (Class_ID) REFERENCES Class(ID) ON DELETE CASCADE,
    CONSTRAINT fk_reviewer_assignment_reviewer
        FOREIGN KEY (Reviewer_User_ID) REFERENCES "User"(ID) ON DELETE CASCADE,
    CONSTRAINT fk_reviewer_assignment_assigned_by
        FOREIGN KEY (Assigned_By) REFERENCES "User"(ID) ON DELETE SET NULL,
    CONSTRAINT chk_reviewer_assignment_period
        CHECK (Ended_At IS NULL OR Ended_At >= Started_At)
);

CREATE UNIQUE INDEX activity_reviewer_assignment_active_uq
    ON Activity_Reviewer_Assignment (Activity_ID, Class_ID, Reviewer_User_ID, Review_Stage)
    WHERE Is_Active;

CREATE INDEX activity_reviewer_assignment_scope_idx
    ON Activity_Reviewer_Assignment
    (Reviewer_User_ID, Activity_ID, Class_ID, Review_Stage, Is_Active);

-- =========================================================
-- 16. ACTIVITY_REGISTRATION
-- =========================================================
CREATE TABLE Activity_Registration (
    ID BIGINT PRIMARY KEY,
    RegisteredAt TIMESTAMP NOT NULL,
    Status INT DEFAULT 1,
    IdStudent BIGINT,
    IdActivity BIGINT,
    Period_ID BIGINT,
    CONSTRAINT fk_activity_registration_student
        FOREIGN KEY (IdStudent) REFERENCES Student(ID),
    CONSTRAINT fk_activity_registration_activity
        FOREIGN KEY (IdActivity) REFERENCES Activity(ID),
    CONSTRAINT fk_activity_registration_period
        FOREIGN KEY (Period_ID) REFERENCES Activity_Period(ID) ON DELETE SET NULL
);

-- =========================================================
-- 15. EVIDENCE
-- =========================================================
CREATE TABLE Evidence (
    ID BIGINT PRIMARY KEY,
    SubmitAt TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    Data TEXT NOT NULL,
    Status INT DEFAULT 0,
    IdAcRegis BIGINT,
    Rejection_Reason TEXT NOT NULL DEFAULT '',
    CONSTRAINT fk_evidence_activity_registration
        FOREIGN KEY (IdAcRegis) REFERENCES Activity_Registration(ID)
);

CREATE TABLE Evidence_Review (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Evidence_ID BIGINT NOT NULL REFERENCES Evidence(ID) ON DELETE CASCADE,
    Reviewer_ID BIGINT NOT NULL REFERENCES "User"(ID),
    Reviewed_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    Previous_Status INTEGER NOT NULL,
    New_Status INTEGER NOT NULL,
    Reason TEXT NOT NULL DEFAULT ''
);

CREATE INDEX evidence_review_evidence_id_idx
    ON Evidence_Review (Evidence_ID, ID DESC);

CREATE TABLE Evidence_Upload (
    Evidence_ID BIGINT PRIMARY KEY REFERENCES Evidence(ID) ON DELETE CASCADE,
    Created_By BIGINT NOT NULL REFERENCES "User"(ID),
    Request_Key TEXT NOT NULL,
    Filename TEXT NOT NULL,
    Mime_Type TEXT NOT NULL CHECK (Mime_Type IN ('image/jpeg', 'image/png')),
    SHA256 TEXT NOT NULL,
    Content BYTEA,
    Object_Key TEXT,
    Additional_Images JSONB NOT NULL DEFAULT '[]'::jsonb,
    UNIQUE (Created_By, Request_Key)
);

CREATE TABLE Activity_Attachment (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Activity_ID BIGINT NOT NULL REFERENCES Activity(ID) ON DELETE CASCADE,
    Period_ID BIGINT REFERENCES Activity_Period(ID) ON DELETE CASCADE,
    Created_By BIGINT NOT NULL REFERENCES "User"(ID),
    Filename TEXT NOT NULL,
    Content_Type TEXT NOT NULL,
    File_Size BIGINT NOT NULL CHECK (File_Size BETWEEN 1 AND 20971520),
    Object_Key TEXT NOT NULL UNIQUE,
    Created_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE User_Notification (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    User_ID BIGINT NOT NULL REFERENCES "User"(ID) ON DELETE CASCADE,
    Event_Key TEXT NOT NULL,
    Related_Activity_ID BIGINT REFERENCES Activity(ID) ON DELETE CASCADE,
    Title TEXT NOT NULL,
    Message TEXT NOT NULL,
    Target_URL TEXT NOT NULL,
    Created_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    Read_At TIMESTAMPTZ,
    UNIQUE (User_ID, Event_Key)
);

-- =========================================================
-- 16. ADDRESS
-- =========================================================
CREATE TABLE Address (
    ID BIGINT PRIMARY KEY,
    Number TEXT NOT NULL,
    Street TEXT NOT NULL,
    Ward TEXT,
    District TEXT,
    City TEXT,
    Status INT DEFAULT 1
);

-- =========================================================
-- 17. ADDRESS_DETAIL
-- =========================================================
CREATE TABLE Address_Detail (
    ID BIGINT PRIMARY KEY,
    Building TEXT,
    Note TEXT,
    IdAddress BIGINT,
    CONSTRAINT fk_address_detail_address
        FOREIGN KEY (IdAddress) REFERENCES Address(ID)
);

-- =========================================================
-- 18. ADDRESS_ACTIVITY
-- =========================================================
CREATE TABLE Address_Activity (
    IdActivity BIGINT NOT NULL,
    IdAdd_Detail BIGINT NOT NULL,
    PRIMARY KEY (IdActivity, IdAdd_Detail),
    CONSTRAINT fk_address_activity_activity
        FOREIGN KEY (IdActivity) REFERENCES Activity(ID),
    CONSTRAINT fk_address_activity_detail
        FOREIGN KEY (IdAdd_Detail) REFERENCES Address_Detail(ID)
);

-- =========================================================
-- 19. PERMISSION
-- =========================================================
CREATE TABLE Permission (
    ID BIGINT PRIMARY KEY,
    Name TEXT NOT NULL
);

-- =========================================================
-- 20. PERMISSION_DETAIL
-- =========================================================
CREATE TABLE Permission_Detail (
    ID BIGINT PRIMARY KEY,
    ActionName TEXT NOT NULL,
    ActionCode TEXT NOT NULL,
    CheckAction BOOLEAN DEFAULT TRUE,
    IdPermission BIGINT,
    CONSTRAINT fk_permission_detail_permission
        FOREIGN KEY (IdPermission) REFERENCES Permission(ID)
);

-- =========================================================
-- 21. USER_PERMISSION
-- =========================================================
CREATE TABLE User_Permission (
    IdUser BIGINT NOT NULL,
    IdPermission BIGINT NOT NULL,
    Licensed BOOLEAN DEFAULT TRUE,
    PRIMARY KEY (IdUser, IdPermission),
    CONSTRAINT fk_user_permission_user
        FOREIGN KEY (IdUser) REFERENCES "User"(ID),
    CONSTRAINT fk_user_permission_permission
        FOREIGN KEY (IdPermission) REFERENCES Permission(ID)
);

-- =========================================================
-- 22. RBAC TARGET
-- =========================================================
CREATE TABLE roles (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Code TEXT NOT NULL UNIQUE,
    Name TEXT NOT NULL,
    Description TEXT NOT NULL DEFAULT '',
    Status INT DEFAULT 1
);

CREATE TABLE users (
    ID BIGINT PRIMARY KEY,
    Username TEXT NOT NULL UNIQUE,
    Email TEXT NOT NULL UNIQUE,
    Password TEXT,
    Password_Hash TEXT,
    Full_Name TEXT NOT NULL DEFAULT '',
    First_Name TEXT NOT NULL DEFAULT '',
    Last_Name TEXT NOT NULL DEFAULT '',
    Account_Status TEXT NOT NULL DEFAULT 'active',
    Must_Change_Password BOOLEAN NOT NULL DEFAULT FALSE,
    Password_Changed_At TIMESTAMPTZ,
    Role_ID BIGINT REFERENCES roles(ID),
    Created_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    Updated_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE permissions (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Code TEXT NOT NULL UNIQUE,
    Resource TEXT NOT NULL,
    Action TEXT NOT NULL,
    Name TEXT NOT NULL,
    Description TEXT NOT NULL DEFAULT '',
    Status TEXT NOT NULL DEFAULT 'active',
    Created_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(Resource, Action)
);

CREATE TABLE user_roles (
    User_ID BIGINT NOT NULL REFERENCES users(ID) ON DELETE CASCADE,
    Role_ID BIGINT NOT NULL REFERENCES roles(ID) ON DELETE CASCADE,
    PRIMARY KEY (User_ID, Role_ID)
);

CREATE TABLE role_permissions (
    Role_ID BIGINT NOT NULL REFERENCES roles(ID) ON DELETE CASCADE,
    Permission_ID BIGINT NOT NULL REFERENCES permissions(ID) ON DELETE CASCADE,
    Data_Scope TEXT NOT NULL DEFAULT 'owner'
        CHECK (Data_Scope IN ('all','owner','faculty','assigned_classes','public')),
    PRIMARY KEY (Role_ID, Permission_ID)
);

CREATE TABLE menus (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Code TEXT NOT NULL UNIQUE,
    Name TEXT NOT NULL,
    Path TEXT NOT NULL DEFAULT '',
    Icon TEXT NOT NULL DEFAULT '',
    Parent_ID BIGINT REFERENCES menus(ID) ON DELETE CASCADE,
    Sort_Order INTEGER NOT NULL DEFAULT 0,
    Status TEXT NOT NULL DEFAULT 'active'
);

CREATE TABLE menu_permissions (
    Menu_ID BIGINT NOT NULL REFERENCES menus(ID) ON DELETE CASCADE,
    Permission_ID BIGINT NOT NULL REFERENCES permissions(ID) ON DELETE CASCADE,
    PRIMARY KEY (Menu_ID, Permission_ID)
);

-- =========================================================
-- 23. ACTIVITY TARGET
-- =========================================================
CREATE TABLE activity_categories (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Code TEXT NOT NULL UNIQUE,
    Name TEXT NOT NULL,
    Status TEXT NOT NULL DEFAULT 'active',
    Created_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE organizing_units (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Code TEXT NOT NULL UNIQUE,
    Name TEXT NOT NULL,
    Status TEXT NOT NULL DEFAULT 'active',
    Created_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE activities (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Activity_Code TEXT NOT NULL UNIQUE,
    Activity_Name TEXT NOT NULL,
    Category_ID BIGINT REFERENCES activity_categories(ID),
    Organizing_Unit_ID BIGINT REFERENCES organizing_units(ID),
    Participation_Mode TEXT NOT NULL DEFAULT 'direct'
        CHECK (Participation_Mode IN ('direct','online','hybrid')),
    Description TEXT NOT NULL DEFAULT '',
    Objectives TEXT NOT NULL DEFAULT '',
    Status TEXT NOT NULL DEFAULT 'draft'
        CHECK (Status IN ('draft','pending_approval','published','cancelled','archived')),
    Created_By BIGINT REFERENCES "User"(ID),
    Created_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    Updated_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE activity_sessions (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Activity_ID BIGINT NOT NULL REFERENCES activities(ID) ON DELETE CASCADE,
    Session_Name TEXT NOT NULL,
    Academic_Year TEXT NOT NULL DEFAULT '',
    Semester INTEGER NOT NULL DEFAULT 1 CHECK (Semester IN (1,2,3)),
    Capacity INTEGER NOT NULL CHECK (Capacity > 0),
    Location TEXT NOT NULL DEFAULT '',
    Specific_Location TEXT NOT NULL DEFAULT '',
    Registration_Start_At TIMESTAMPTZ,
    Registration_End_At TIMESTAMPTZ,
    Start_At TIMESTAMPTZ NOT NULL,
    End_At TIMESTAMPTZ NOT NULL,
    Evidence_Deadline_At TIMESTAMPTZ,
    Requires_Evidence BOOLEAN NOT NULL DEFAULT FALSE,
    Status TEXT NOT NULL DEFAULT 'draft'
        CHECK (Status IN ('draft','pending_approval','published','cancelled','archived')),
    Created_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    Updated_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (End_At > Start_At)
);

CREATE TABLE session_target_classes (
    Session_ID BIGINT NOT NULL REFERENCES activity_sessions(ID) ON DELETE CASCADE,
    Class_ID BIGINT NOT NULL REFERENCES Class(ID) ON DELETE CASCADE,
    Capacity INTEGER CHECK (Capacity IS NULL OR Capacity > 0),
    PRIMARY KEY (Session_ID, Class_ID)
);

CREATE TABLE activity_attachments (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Activity_ID BIGINT NOT NULL REFERENCES activities(ID) ON DELETE CASCADE,
    Attachment_Type TEXT NOT NULL CHECK (Attachment_Type IN ('cover','image','file')),
    File_Name TEXT NOT NULL,
    Storage_Key TEXT NOT NULL UNIQUE,
    Mime_Type TEXT NOT NULL,
    File_Size BIGINT NOT NULL CHECK (File_Size > 0),
    Sort_Order INTEGER NOT NULL DEFAULT 0,
    Uploaded_By BIGINT REFERENCES "User"(ID),
    Created_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE activity_approvals (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Activity_ID BIGINT NOT NULL REFERENCES activities(ID) ON DELETE CASCADE,
    Action TEXT NOT NULL CHECK (Action IN ('submitted','approved','rejected','cancelled','archived')),
    Actor_User_ID BIGINT REFERENCES "User"(ID),
    Previous_Status TEXT,
    New_Status TEXT NOT NULL,
    Reason TEXT NOT NULL DEFAULT '',
    Created_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE student_classes (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Student_ID BIGINT NOT NULL REFERENCES Student(ID) ON DELETE CASCADE,
    Class_ID BIGINT NOT NULL REFERENCES Class(ID) ON DELETE CASCADE,
    Started_At TIMESTAMPTZ NOT NULL,
    Ended_At TIMESTAMPTZ,
    Is_Current BOOLEAN NOT NULL DEFAULT TRUE,
    CHECK (Ended_At IS NULL OR Ended_At >= Started_At)
);
CREATE UNIQUE INDEX student_classes_one_current_uq
    ON student_classes(Student_ID) WHERE Is_Current;

CREATE TABLE class_advisors (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Class_ID BIGINT NOT NULL REFERENCES Class(ID) ON DELETE CASCADE,
    Teacher_User_ID BIGINT NOT NULL REFERENCES "User"(ID) ON DELETE CASCADE,
    Started_At TIMESTAMPTZ NOT NULL,
    Ended_At TIMESTAMPTZ,
    Is_Active BOOLEAN NOT NULL DEFAULT TRUE,
    CHECK (Ended_At IS NULL OR Ended_At >= Started_At)
);

CREATE TABLE participations (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Session_ID BIGINT NOT NULL REFERENCES activity_sessions(ID) ON DELETE CASCADE,
    Student_ID BIGINT NOT NULL REFERENCES Student(ID) ON DELETE CASCADE,
    Student_Class_History_ID BIGINT REFERENCES student_classes(ID),
    Registration_Status TEXT NOT NULL DEFAULT 'pending',
    Attendance_Status TEXT NOT NULL DEFAULT 'not_checked',
    Completion_Status TEXT NOT NULL DEFAULT 'not_completed',
    Registered_At TIMESTAMPTZ,
    Cancelled_At TIMESTAMPTZ,
    Checked_In_At TIMESTAMPTZ,
    Checked_In_By BIGINT REFERENCES "User"(ID),
    Completed_At TIMESTAMPTZ,
    Completed_By BIGINT REFERENCES "User"(ID),
    UNIQUE(Session_ID, Student_ID)
);

CREATE TABLE evidences (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Participation_ID BIGINT NOT NULL REFERENCES participations(ID) ON DELETE CASCADE,
    Submitted_By BIGINT REFERENCES "User"(ID),
    Storage_Key TEXT,
    File_Name TEXT,
    Mime_Type TEXT,
    File_Size BIGINT,
    SHA256 TEXT,
    Status TEXT NOT NULL DEFAULT 'pending'
        CHECK (Status IN ('pending','approved','rejected','revision_required')),
    Rejection_Reason TEXT NOT NULL DEFAULT '',
    Submitted_At TIMESTAMPTZ,
    Updated_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE evidence_reviewer_assignments (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Session_ID BIGINT NOT NULL REFERENCES activity_sessions(ID) ON DELETE CASCADE,
    Class_ID BIGINT NOT NULL REFERENCES Class(ID) ON DELETE CASCADE,
    Reviewer_User_ID BIGINT NOT NULL REFERENCES "User"(ID) ON DELETE CASCADE,
    Stage TEXT NOT NULL CHECK (Stage IN ('preliminary','final')),
    Started_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    Ended_At TIMESTAMPTZ,
    Is_Active BOOLEAN NOT NULL DEFAULT TRUE,
    CHECK (Ended_At IS NULL OR Ended_At >= Started_At)
);

CREATE TABLE evidence_reviews (
    ID BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    Evidence_ID BIGINT NOT NULL REFERENCES evidences(ID) ON DELETE CASCADE,
    Reviewer_User_ID BIGINT NOT NULL REFERENCES "User"(ID),
    Stage TEXT NOT NULL CHECK (Stage IN ('preliminary','final')),
    Previous_Status TEXT,
    New_Status TEXT NOT NULL,
    Reason TEXT NOT NULL DEFAULT '',
    Reviewed_At TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);