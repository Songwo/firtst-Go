package handler

import (
	"first-open/dto"
	"first-open/middleware"
	"first-open/models"
	"first-open/service"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetAllList(c *gin.Context) {

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("pageSize", "10")

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	lists, total, err := service.GetAllLists(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 返回分页数据
	c.JSON(http.StatusOK, gin.H{
		"data":     lists,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func CreateList(c *gin.Context) {

	var request dto.AddListRequest
	middleware.BindAndValidate(c, &request)

	if err := service.CreateList(models.List{
		Content:    request.Content,
		CreateTime: time.Now(),
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": err.Error(),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"msg": "SUCCESSFUL",
	})
}

func GetListById(c *gin.Context) {
	listId := c.Param("l-id")
	if listId == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少List-ID",
		})
		return
	}
	id, err := strconv.Atoi(listId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "List-ID格式错误",
		})
		return
	}
	list, err := service.GetListByID(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": err.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"data": list,
	})
}

func SearchList(c *gin.Context) {
	var contentRequest dto.SearchRequest
	middleware.BindAndValidate(c, &contentRequest)
	lists, err := service.SearchLists(contentRequest.Content)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": err.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"data": lists,
	})
}

func UpdateList(c *gin.Context) {
	var updateRequest dto.UpdateListRequest
	middleware.BindAndValidate(c, &updateRequest)
	err := service.UpdateList(updateRequest)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": err.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "UPDATE_SUCCESSFUL",
	})
}

func DeleteList(c *gin.Context) {
	listId := c.Param("d-id")
	if listId == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少List-ID",
		})
		return
	}
	id, err := strconv.Atoi(listId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "List-ID格式错误",
		})
		return
	}
	err = service.DeleteList(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": err.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "DELETE_SUCCESSFUL",
	})
}

func GetListsByStatus(c *gin.Context) {
	var statusListRequest dto.StatusRequest
	middleware.BindAndValidate(c, &statusListRequest)
	lists, err := service.GetListsByStatus(statusListRequest.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"data": lists,
	})
}

func GetListByCreateTime(c *gin.Context) {
	var timeRequest dto.TimeRequest
	middleware.BindAndValidate(c, &timeRequest)
	lists, err := service.GetListsByTime(timeRequest.OrderType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"data": lists,
	})
}

func UpdateListStatus(c *gin.Context) {
	listId := c.Param("s-id")
	if listId == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少List-ID",
		})
		return
	}
	id, err := strconv.Atoi(listId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "List-ID格式错误",
		})
		return
	}
	list, _ := service.GetListByID(uint(id))
	err = service.UpdateList(dto.UpdateListRequest{
		Id:      list.ID,
		Content: list.Content,
		Status:  !list.Status,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "UPDATE_STATUS_SUCCESSFUL",
	})
}
