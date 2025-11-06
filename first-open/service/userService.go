package service

import (
	"errors"
	"first-open/dao"
	"first-open/dto"
	"first-open/models"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func FindAllUsers() ([]models.User, error) {
	users, err := dao.FindAllUser()
	if err != nil {
		return nil, err
	}
	return users, nil
}

func Login(username string, password string) (*models.User, error) {
	user, err := dao.FindByUserName(username)
	if err != nil {
		return nil, errors.New("用户不存在")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("密码不正确")
	}
	return user, nil
}

func Register(user dto.UserRegisterRequest) error {
	if userExist, _ := dao.FindByUserName(user.UserName); userExist != nil {
		fmt.Printf("查询到的 user = %+v\n", userExist)
		return errors.New("用户名:" + userExist.UserName + "已经存在")
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err := dao.CreateUser(models.User{
		UserName:    user.UserName,
		Password:    string(hash),
		Role:        user.Role,
		Email:       user.Email,
		PhoneNumber: user.PhoneNumber,
		CreateTime:  time.Now(),
		UpdateTime:  time.Now(),
		Status:      true, // true -- 账户状态开启
	}); err != nil {
		return errors.New("系统错误，创建失败")
	}
	return nil
}

func ProfileDetail(userID uint) (*dto.UserProfileResponse, error) {
	user, err := dao.FindByUserId(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("用户不存在")
	}
	return &dto.UserProfileResponse{
		UserName:    user.UserName,
		Role:        user.Role,
		PhoneNumber: user.PhoneNumber,
		Email:       user.Email,
		CreateTime:  user.CreateTime,
		UpdateTime:  user.UpdateTime,
		Status:      user.Status,
	}, nil
}

func DeleteUser(userID uint) error {
	user, err := dao.FindByUserId(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("用户不存在")
	}
	return dao.DeleteUserById(userID)
}

func UpdateUserProfile(userID uint, req dto.UserUpdatesRequest) error {

	if existUser, _ := dao.FindByUserName(req.UserName); existUser != nil && existUser.ID != userID {
		return fmt.Errorf("用户名 %s 已被使用", req.UserName)
	}

	updateUser := &models.User{
		ID:          userID,
		UserName:    req.UserName,
		PhoneNumber: req.PhoneNumber,
		Email:       req.Email,
		UpdateTime:  time.Now(),
	}

	if err := dao.UpdateByUserId(userID, updateUser); err != nil {
		return fmt.Errorf("更新用户资料失败: %w", err)
	}

	return nil
}

func UpdateUserStatus(userID uint, status bool) error {
	if existUser, _ := dao.FindByUserId(userID); existUser == nil {
		return fmt.Errorf("没有此ID:%d的用户", userID)
	}
	updateUser := &models.User{
		Status: status,
	}
	err := dao.UpdateStatus(updateUser.ID, updateUser.Status)
	if err != nil {
		return err
	}
	return nil
}
