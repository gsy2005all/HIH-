package result

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shturl/wa-gobackend/pkg/errs"
)

// Result 对齐前端 client.ts 的 ApiResponse<T>:
//
//	{ code, message, success, data, timestamp }
//
// 同时兼容 Java 原 Result<T> 结构(新增 success 字段)。
type Result struct {
	Code      errs.ResultCode `json:"code"`
	Message   string          `json:"message"`
	Success   bool            `json:"success"`
	Data      interface{}     `json:"data"`
	Timestamp int64           `json:"timestamp"`
}

func newResult(code errs.ResultCode, message string, data interface{}) Result {
	return Result{
		Code:      code,
		Message:   message,
		Data:      data,
		Success:   code == errs.Success,
		Timestamp: time.Now().UnixMilli(),
	}
}

// OK 成功响应, data 为业务数据。
func OK(data interface{}) Result {
	return newResult(errs.Success, "success", data)
}

// OKMsg 成功响应, 自定义 message。
func OKMsg(message string, data interface{}) Result {
	return newResult(errs.Success, message, data)
}

// Fail 失败响应。
func Fail(code errs.ResultCode, message string) Result {
	return newResult(code, message, nil)
}

// FailWithData 失败响应, 携带 data(用于校验错误等)。
func FailWithData(code errs.ResultCode, message string, data interface{}) Result {
	return newResult(code, message, data)
}

// FromError 从 error 转换为 Result。
// 业务异常(BusinessError) -> 业务码 + HTTP 200; 其它 -> 500 + HTTP 500。
func FromError(err error) (Result, int) {
	if err == nil {
		return OK(nil), http.StatusOK
	}
	if be, ok := err.(*errs.BusinessError); ok {
		// 对齐 Java GlobalExceptionHandler: BusinessException 返回 HTTP 200, 错误信息在 body。
		return newResult(be.Code, be.Message, be.Data), http.StatusOK
	}
	return newResult(errs.InternalError, err.Error(), nil), http.StatusInternalServerError
}

// JSON 向 gin 写入成功响应。
func JSON(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, OK(data))
}

// JSONError 向 gin 写入错误响应(根据 error 类型决定 HTTP 状态码)。
func JSONError(c *gin.Context, err error) {
	r, httpStatus := FromError(err)
	c.JSON(httpStatus, r)
}
