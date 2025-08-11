package service

type LoginError struct {
	Code    int32
	Message string
}

func (e *LoginError) Error() string {
	return e.Message
}

func NewLoginError(code int32, message string) *LoginError {
	return &LoginError{
		Code:    code,
		Message: message,
	}
}
