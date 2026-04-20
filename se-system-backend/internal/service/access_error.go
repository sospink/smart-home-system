package service

// AccessError 描述当前会话无权访问目标工作空间或资源时的统一错误类型。
type AccessError struct {
	message string
}

// Error 返回访问控制错误的中文信息。
func (e *AccessError) Error() string {
	return e.message
}

// newAccessError 负责创建统一的跨租户/权限访问错误。
func newAccessError(message string) error {
	return &AccessError{message: message}
}

// IsAccessError 负责判断错误是否属于访问控制错误。
func IsAccessError(err error) bool {
	_, ok := err.(*AccessError)
	return ok
}
