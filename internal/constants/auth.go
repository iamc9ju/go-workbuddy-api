package constants

type ContextKey string
type Role string

const (
	// const keys ใช้ตอน c.Set หรือ C.get ใน Middleware / controller
	ContextKeyUserID ContextKey = "userID"
	ContextKeyRole   ContextKey = "role"
	ContextKeyEmail  ContextKey = "email"

	// Headers
	HeaderAuthorization = "Authorization"
	HeaderContentType   = "Content-Type"

	// Token Types (ถ้ามีการแยกประเภท Token ในอนาคต)
	TokenTypeAccess  = "access_token"
	TokenTypeRefresh = "refresh_token"

	// Roles (ควรตรงกับ Database)
	RoleJobSeeker Role = "job_seeker"
	RoleEmployer  Role = "employer"
	RoleAdmin     Role = "admin"
)
