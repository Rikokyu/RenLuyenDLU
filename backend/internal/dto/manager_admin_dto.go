package dto

type ManagerAccount struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Username         string `json:"username"`
	Email            string `json:"email"`
	Gender           string `json:"gender"`
	BirthDay         string `json:"birthDay"`
	Phone            string `json:"phone"`
	Role             string `json:"role"`
	RoleCode         string `json:"roleCode"`
	Unit             string `json:"unit"`
	ClassCode        string `json:"classCode"`
	ClassName        string `json:"className"`
	Position         string `json:"position"`
	StudentID        string `json:"studentId"`
	Status           string `json:"status"`
	Active           bool   `json:"active"`
	BirthPlace       string `json:"birthPlace"`
	HometownCountry  string `json:"hometownCountry"`
	HometownProvince string `json:"hometownProvince"`
	HometownCity     string `json:"hometownCity"`
	HometownAddress  string `json:"hometownAddress"`
	AcademicStatus   string `json:"academicStatus"`
}

type ManagerAccountMutation struct {
	Name              string `json:"name"`
	Username          string `json:"username"`
	Email             string `json:"email"`
	Password          string `json:"password"`
	Gender            string `json:"gender"`
	BirthDay          string `json:"birthDay"`
	Phone             string `json:"phone"`
	RoleCode          string `json:"roleCode"`
	Unit              string `json:"unit"`
	ClassCode         string `json:"classCode"`
	Position          string `json:"position"`
	Active            bool   `json:"active"`
	StudentID         string `json:"studentId"`
	OriginalStudentID string `json:"originalStudentId"`
	BirthPlace        string `json:"birthPlace"`
	HometownCountry   string `json:"hometownCountry"`
	HometownProvince  string `json:"hometownProvince"`
	HometownCity      string `json:"hometownCity"`
	HometownAddress   string `json:"hometownAddress"`
	AcademicStatus    string `json:"academicStatus"`
}

type ManagerClass struct {
	Code         string `json:"code"`
	Faculty      string `json:"faculty"`
	MajorCode    string `json:"majorCode"`
	MajorName    string `json:"majorName"`
	AcademicYear string `json:"academicYear"`
	StudentCount int64  `json:"studentCount"`
}

type ManagerFaculty struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ManagerClassMutation struct {
	Code         string `json:"code"`
	Faculty      string `json:"faculty"`
	AcademicYear string `json:"academicYear"`
}

type ManagerStudentMutation struct {
	StudentID          string `json:"studentId"`
	Email              string `json:"email"`
	ClassCode          string `json:"classCode"`
	Faculty            string `json:"faculty"`
	Gender             string `json:"gender"`
	BirthDay           string `json:"birthDay"`
	FirstName          string `json:"firstName"`
	LastName           string `json:"lastName"`
	StudentName        string `json:"studentName"`
	IsInClass          bool   `json:"isInClass"`
	BirthPlace         string `json:"birthPlace"`
	Phone              string `json:"phone"`
	ClassRoleID        int    `json:"classRoleId"`
	StudyProgramID     string `json:"studyProgramId"`
	PermanentResidence string `json:"permanentResidence"`
	HometownCountry    string `json:"hometownCountry"`
	HometownProvince   string `json:"hometownProvince"`
	HometownCity       string `json:"hometownCity"`
	HometownAddress    string `json:"hometownAddress"`
	AcademicStatus     string `json:"academicStatus"`
}

type ManagerRole struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
