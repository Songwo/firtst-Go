package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// BindAndValidate 绑定和验证
func BindAndValidate(c *gin.Context, req interface{}) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": err.Error()})
		return false
	}
	return true
}
