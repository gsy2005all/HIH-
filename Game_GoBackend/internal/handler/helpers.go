package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shturl/wa-gobackend/pkg/errs"
)

// parseIDParam 解析路径中的 int64 id 参数。
func parseIDParam(c *gin.Context, name string) (int64, error) {
	raw := c.Param(name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errs.NewBadRequest("无效的 id 参数")
	}
	return id, nil
}
