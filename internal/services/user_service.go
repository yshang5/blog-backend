package services

import (
	"blog-backend/internal/models"
	"blog-backend/internal/repository"
	"blog-backend/pkg/jwt"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

func Register(username, password, email string) error {
	//检查邮箱、用户名是否已经存在
	existingUser, _ := repository.GetUserByUsername(username)
	if existingUser != nil {
		return errors.New("用户名已存在")
	}

	existingUser, _ = repository.GetUserByEmail(email)
	if existingUser != nil {
		return errors.New("邮箱已存在")
	}

	encrypted, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码加密出现错误")
	}

	user := models.User{
		Username: username,
		Email:    email,
		Password: string(encrypted),
	}

	err = repository.CreateUser(&user)
	if err != nil {
		return err
	}
	return nil
}

func Login(username, password string) (string, error) {
	// 修改1：检查错误
	user, err := repository.GetUserByUsername(username)
	if err != nil {
		return "", errors.New("用户名或密码错误") // 修改2：统一错误信息
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("用户名或密码错误") // 修改3：统一错误信息
	}

	// 修改4：第二个参数应该是 user.Username，不是 password！
	return jwt.GenerateToken(user.ID, user.Username)
}

func GetUserInfo(userID uint) (*models.User, error) {
	user, err := repository.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	// 修改5：清空密码字段
	user.Password = ""
	return user, nil
}
