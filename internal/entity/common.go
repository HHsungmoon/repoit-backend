package entity

// ENUM 매핑
type Role string

const (
	RoleTeacher Role = "TEACHER"
	RoleParent  Role = "PARENT"
)

type Provider string

const (
	ProviderKakao Provider = "kakao"
	ProviderNaver Provider = "naver"
)
