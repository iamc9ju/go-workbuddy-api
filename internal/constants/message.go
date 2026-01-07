package constants

const (
	// Generic Messages
	MsgSuccess             = "success"
	MsgInternalServerError = "internal server error"
	MsgBadRequest          = "bad request"
	MsgDataNotFound        = "data not found"

	// Auth Specific Messages
	MsgLoginSuccess      = "login successfully"
	MsgRegisterSuccess   = "user registered successfully"
	MsgLogoutSuccess     = "logout successfully"
	MsgTokenRefreshed    = "token refreshed successfully"
	CodeAuthLoginSuccess = "Auth Login Successfully"

	// Error Messages
	ErrFailedGenerateToken = "failed to generate token"
	ErrInvalidCredentials  = "invalid email or password"
	ErrEmailAlreadyExists  = "email already exists"
	ErrUserNotFound        = "user not found"
	ErrTokenInvalid        = "invalid or expired token"
	ErrTokenMissing        = "authorization header is required"
	ErrTokenFormatInvalid  = "authorization header format must be Bearer {token}"
)
