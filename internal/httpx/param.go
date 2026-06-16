package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func IDParam(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		Error(c, 400, "invalid "+name, nil)
		return 0, false
	}
	return id, true
}

func QueryInt64(c *gin.Context, name string) (int64, bool, error) {
	raw := c.Query(name)
	if raw == "" {
		return 0, false, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false, err
	}
	return id, true, nil
}
