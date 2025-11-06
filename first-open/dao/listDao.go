package dao

import (
	"first-open/config"
	"first-open/dto"
	"first-open/models"
	"fmt"
)

// GetAllList 获取所有待办项
func GetAllList(page int, pageSize int) ([]models.List, int64, error) {
	var lists []models.List
	var total int64

	offset := (page - 1) * pageSize
	
	if err := config.DB.Model(&models.List{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := config.DB.Model(&models.List{}).Offset(offset).Limit(pageSize).Find(&lists).Error; err != nil {
		return nil, 0, err
	}
	return lists, total, nil
}

// FindListByID 根据ID查询单个待办项
func FindListByID(id uint) (*models.List, error) {
	var list models.List
	if err := config.DB.First(&list, id).Error; err != nil {
		return nil, fmt.Errorf("根据ID查询失败: %w", err)
	}
	return &list, nil
}

// SearchListByContent 模糊查询（支持模糊匹配）
func SearchListByContent(keyword string) ([]models.List, error) {
	var lists []models.List
	pattern := fmt.Sprintf("%%%s%%", keyword) // 模糊匹配
	if err := config.DB.Where("content LIKE ?", pattern).Find(&lists).Error; err != nil {
		return nil, fmt.Errorf("按内容搜索失败: %w", err)
	}
	return lists, nil
}

// AddList 添加新的待办项
func AddList(list *models.List) error {
	if err := config.DB.Create(list).Error; err != nil {
		return fmt.Errorf("添加待办失败: %w", err)
	}
	return nil
}

// DeleteList 删除待办项
func DeleteList(id uint) error {
	if err := config.DB.Delete(&models.List{}, id).Error; err != nil {
		return fmt.Errorf("删除待办失败: %w", err)
	}
	return nil
}

// UpdateList 根据 ID 更新待办项（支持布尔值 false）
func UpdateList(list *dto.UpdateListRequest) error {
	// 使用 map 明确指定要更新的字段，避免 GORM 忽略零值
	updateData := map[string]interface{}{
		"content": list.Content,
		"status":  list.Status,
	}

	if err := config.DB.Model(&models.List{}).
		Where("id = ?", list.Id).
		Updates(updateData).Error; err != nil {
		return fmt.Errorf("更新待办失败: %w", err)
	}
	return nil
}

// GetListByStatus 根据状态查询
func GetListByStatus(status bool) ([]models.List, error) {
	var lists []models.List
	if err := config.DB.Where("status = ?", status).Find(&lists).Error; err != nil {
		return nil, fmt.Errorf("按状态查询失败: %w", err)
	}
	return lists, nil
}

// GetAllListByTime 按时间排序查询
// orderType 可以传入 "asc" 或 "desc"
func GetAllListByTime(orderType string) ([]models.List, error) {
	var lists []models.List
	order := "create_time " + orderType
	if err := config.DB.Order(order).Find(&lists).Error; err != nil {
		return nil, fmt.Errorf("按时间排序查询失败: %w", err)
	}
	return lists, nil
}
