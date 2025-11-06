package handler

import (
	"first-open/dto"
	"first-open/middleware"
	"first-open/service"
	"first-open/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	var req dto.UserLoginRequest

	if !middleware.BindAndValidate(c, &req) {
		return
	}

	user, err := service.Login(req.UserName, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	token, err := utils.GenerateToken(user.ID, user.UserName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Token 生成失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"msg":   "登录成功",
		"token": token,
		"user": gin.H{
			"id":        user.ID,
			"user_name": user.UserName,
		},
	})
}

func Register(c *gin.Context) {

	var userRequest dto.UserRegisterRequest

	if !middleware.BindAndValidate(c, &userRequest) {
		return
	}

	err := service.Register(userRequest)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"msg": "注册成功",
	})

}

func ProfileDetail(c *gin.Context) {
	// 从路由中提取参数
	userID := c.Param("p-id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少用户ID",
		})
		return
	}

	id, err := strconv.Atoi(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "用户ID格式错误",
		})
		return
	}

	userProfileResponse, err := service.ProfileDetail(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": userProfileResponse,
	})
}

func DeleteUser(c *gin.Context) {
	userID := c.Param("d-id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少用户ID",
		})
		return
	}
	id, err := strconv.Atoi(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "用户ID格式错误",
		})
		return
	}
	err = service.DeleteUser(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "删除成功",
	})

}

func AllUsers(c *gin.Context) {
	users, err := service.FindAllUsers()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": users,
	})
}

func UpdateUser(c *gin.Context) {
	var userUpdateRequest dto.UserUpdatesRequest
	middleware.BindAndValidate(c, &userUpdateRequest)
	err := service.UpdateUserProfile(userUpdateRequest.ID, userUpdateRequest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "UPDATE_USER_SUCCESS",
	})

}

func UpdateUserStatus(c *gin.Context) {
	var userStatusUpdateRequest dto.UserStatusRequest
	middleware.BindAndValidate(c, &userStatusUpdateRequest)
	err := service.UpdateUserStatus(userStatusUpdateRequest.ID, userStatusUpdateRequest.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "UPDATE_USER_SUCCESS",
	})
}
