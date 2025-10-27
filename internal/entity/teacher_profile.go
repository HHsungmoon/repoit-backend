package entity

type TeacherProfile struct {
	PersonID  UUID    `gorm:"column:person_id;type:binary(16);primaryKey" json:"personId"`
	AcademyID UUID    `gorm:"column:academy_id;type:binary(16);not null"  json:"academyId"`
	Subject   *string `gorm:"column:subject;size:50"                      json:"subject,omitempty"`
	IsOwner   bool    `gorm:"column:is_owner;not null;default:false"      json:"isOwner"`
	BaseTime
}

func (TeacherProfile) TableName() string { return "teacher_profile" }
