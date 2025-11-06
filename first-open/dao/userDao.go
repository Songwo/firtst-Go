package dao

import (
	"errors"
	"first-open/config"
	"first-open/models"

	"gorm.io/gorm"
)

// FindByUserName 根据用户名查询用户
func FindByUserName(username string) (*models.User, error) {
	var user models.User
	result := config.DB.Where("user_name = ?", username).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, result.Error
}

// FindByUserId 根据用户ID查询用户
func FindByUserId(userID uint) (*models.User, error) {
	var user models.User
	result := config.DB.Where("id = ?", userID).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, result.Error
}

// CreateUser 创建用户
func CreateUser(user models.User) error {
	return config.DB.Create(&user).Error
}

// FindAllUser 查询所有用户
func FindAllUser() ([]models.User, error) {
	var users []models.User
	err := config.DB.Find(&users).Error
	return users, err
}

// DeleteUserById 删除用户
func DeleteUserById(userID uint) error {
	//Delete(删除的类型[是一个地址],条件)
	return config.DB.Delete(&models.User{}, userID).Error
}

func UpdateByUserId(id uint, user *models.User) error {
	return config.DB.Model(&models.User{}).Where("id = ?", id).Updates(user).Error
}

// UpdateStatus 更新用户状态
func UpdateStatus(userId uint, status bool) error {
	return config.DB.Model(&models.User{}).Where("id = ?", userId).Update("status", status).Error
}
