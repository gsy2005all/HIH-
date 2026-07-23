package result

import (
	"net/http"
	"testing"

	"github.com/shturl/wa-gobackend/pkg/errs"
)

// TestOK 响应封装: code=200 且 success=true。
func TestOK(t *testing.T) {
	r := OK(map[string]int{"x": 1})
	if r.Code != errs.Success {
		t.Errorf("code = %d, want 200", r.Code)
	}
	if !r.Success {
		t.Error("success should be true for OK")
	}
	if r.Timestamp == 0 {
		t.Error("timestamp should be set")
	}
	if r.Message != "success" {
		t.Errorf("message = %q, want success", r.Message)
	}
}

// TestFail 失败响应: success=false。
func TestFail(t *testing.T) {
	r := Fail(errs.BadRequest, "参数错误")
	if r.Success {
		t.Error("success should be false for Fail")
	}
	if r.Code != errs.BadRequest {
		t.Errorf("code = %d, want %d", r.Code, errs.BadRequest)
	}
}

// TestFromError_BusinessError 业务异常 -> HTTP 200 + body 错误码。
func TestFromError_BusinessError(t *testing.T) {
	r, status := FromError(errs.New("用户不存在"))
	if status != http.StatusOK {
		t.Errorf("http status = %d, want 200 (对齐 Java GlobalExceptionHandler)", status)
	}
	if r.Success {
		t.Error("business error should have success=false")
	}
	if r.Code != errs.BadRequest {
		t.Errorf("code = %d, want %d", r.Code, errs.BadRequest)
	}
}

// TestFromError_InternalError 非业务异常 -> HTTP 500。
func TestFromError_InternalError(t *testing.T) {
	_, status := FromError(http.ErrAbortHandler)
	if status != http.StatusInternalServerError {
		t.Errorf("http status = %d, want 500", status)
	}
}

// TestFromError_Nil nil -> 成功响应。
func TestFromError_Nil(t *testing.T) {
	r, status := FromError(nil)
	if status != http.StatusOK {
		t.Errorf("status = %d, want 200", status)
	}
	if !r.Success {
		t.Error("nil error should yield success=true")
	}
}
