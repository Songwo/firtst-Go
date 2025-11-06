package service

import (
	"errors"
	"first-open/dao"
	"first-open/dto"
	"first-open/models"
	"fmt"
)

// 获取所有帖子
func GetAllLists(page int, pageSize int) ([]models.List, int64, error) {
	lists, total, err := dao.GetAllList(page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("获取帖子列表失败: %w", err)
	}
	return lists, total, nil
}

// 根据 ID 获取帖子
func GetListByID(listID uint) (*models.List, error) {
	list, err := dao.FindListByID(listID)
	if err != nil {
		return nil, fmt.Errorf("ID=%d 的帖子不存在: %w", listID, err)
	}
	return list, nil
}

// 根据内容模糊搜索帖子
func SearchLists(content string) ([]models.List, error) {
	lists, err := dao.SearchListByContent(content)
	if err != nil {
		return nil, fmt.Errorf("搜索帖子失败: %w", err)
	}
	return lists, nil
}

// CreateList 添加帖子
func CreateList(list models.List) error {
	if err := dao.AddList(&list); err != nil {
		return fmt.Errorf("添加帖子失败: %w", err)
	}
	return nil
}

// UpdateList 更新帖子
func UpdateList(list dto.UpdateListRequest) error {
	if listTemp, _ := dao.FindListByID(list.Id); listTemp == nil {
		return fmt.Errorf("ID=%d 的帖子不存在", list.Id)
	}
	if err := dao.UpdateList(&list); err != nil {
		return fmt.Errorf("更新帖子失败(ID=%d): %w", list.Id, err)
	}
	return nil
}

// DeleteList 删除帖子
func DeleteList(listID uint) error {
	if err := dao.DeleteList(listID); err != nil {
		return fmt.Errorf("删除帖子失败(ID=%d): %w", listID, err)
	}
	return nil
}

// GetListsByStatus 按状态查询帖子
func GetListsByStatus(status bool) ([]models.List, error) {
	lists, err := dao.GetListByStatus(status)
	if err != nil {
		return nil, fmt.Errorf("按状态查询帖子失败: %w", err)
	}
	return lists, nil
}

// GetListsByTime 按时间排序获取帖子（orderType = asc / desc）
func GetListsByTime(orderType string) ([]models.List, error) {
	if orderType != "asc" && orderType != "desc" {
		return nil, errors.New("orderType 参数必须为 'asc' 或 'desc'")
	}
	lists, err := dao.GetAllListByTime(orderType)
	if err != nil {
		return nil, fmt.Errorf("按时间获取帖子失败: %w", err)
	}
	return lists, nil
}
