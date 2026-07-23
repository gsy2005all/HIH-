package errs

// ResultCode 对齐 Java wa-common ResultCode 枚举。
type ResultCode int

const (
	Success       ResultCode = 200
	BadRequest    ResultCode = 400
	Unauthorized  ResultCode = 401
	Forbidden     ResultCode = 403
	NotFound      ResultCode = 404
	InternalError ResultCode = 500
)

// BusinessError 业务异常。携带错误码 + 消息 + 可选 data。
// 对齐 Java wa-common BusinessException: 抛出后由全局异常处理器返回 HTTP 200 + body 错误信息。
type BusinessError struct {
	Code    ResultCode
	Message string
	Data    interface{}
}

func (e *BusinessError) Error() string { return e.Message }

// New 创建一个业务异常, 默认 400 BAD_REQUEST。
func New(message string) *BusinessError {
	return &BusinessError{Code: BadRequest, Message: message}
}

// NewBadRequest 400 业务异常。
func NewBadRequest(message string) *BusinessError {
	return &BusinessError{Code: BadRequest, Message: message}
}

// NewCode 创建一个业务异常, 指定错误码。
func NewCode(code ResultCode, message string) *BusinessError {
	return &BusinessError{Code: code, Message: message}
}

// NewUnauthorized 未登录/登录态失效。
func NewUnauthorized(message string) *BusinessError {
	if message == "" {
		message = "登录态已失效"
	}
	return &BusinessError{Code: Unauthorized, Message: message}
}

// NewNotFound 资源不存在。
func NewNotFound(message string) *BusinessError {
	return &BusinessError{Code: NotFound, Message: message}
}

// NewForbidden 无权访问。
func NewForbidden(message string) *BusinessError {
	return &BusinessError{Code: Forbidden, Message: message}
}
