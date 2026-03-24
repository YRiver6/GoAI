package user

import (
	"GoAI/common/code"
	"GoAI/common/myemail"
	"GoAI/common/myredis"
	"GoAI/dao/user"
	"GoAI/model"
	"GoAI/utils"
	"GoAI/utils/myjwt"
	"errors"
	"gorm.io/gorm"
	"strings"
)

func Login(username, password string) (string, code.Code) {
	var userInfo *model.User
	var ok bool
	// 1.判断用户是否存在
	if ok, userInfo = CheckUserExist(username); !ok {
		return "", code.CodeUserNotExist
	}
	// 2.判断用户是否账户密码正确
	if userInfo.Password != utils.MD5(password) {
		return "", code.CodeInvalidPassword
	}
	// 3.返回Token
	token, err := myjwt.GenerateToken(userInfo.ID, userInfo.Username)
	if err != nil {
		return "", code.CodeServerBusy
	}
	return token, code.CodeSuccess
}

func Register(email, password, captcha string) (string, code.Code) {
	var ok bool
	var userInfo *model.User
	// 1.先判断用户是否已经存在
	if ok, userInfo = CheckUserExist(email); ok {
		return "", code.CodeUserExist
	}
	// 2.redis缓存中验证码是否有效
	if ok, _ := myredis.CheckCaptchaForEmail(email, captcha); !ok {
		return "", code.CodeInvalidCaptcha
	}
	// 3.生产11位的uuid账号
	username := utils.GetRandomNumbers(11)
	// 4.注册到数据库中
	if ok, userInfo = insertUser(username, email, password); !ok {
		return "", code.CodeServerBusy
	}
	// 5.将账号信息一并发送到对应邮箱上去，后续需要账号登录
	if err := myemail.SendMsg(email, username, myemail.UserNameMsg); err != nil {
		return "", code.CodeServerBusy
	}
	// 6.生产token
	token, err := myjwt.GenerateToken(userInfo.ID, username)
	if err != nil {
		return "", code.CodeServerBusy
	}
	return token, code.CodeSuccess

}

// SendCaptcha 向指定邮箱发送验证码
// 1.先缓存在redis中（2分钟过期）
// 2.发送邮箱
func SendCaptcha(email string) code.Code {
	sendCode := utils.GetRandomNumbers(6)
	// 1.先缓存在redis中（2分钟过期）
	if err := myredis.SetCaptchaForEmail(email, sendCode); err != nil {
		return code.CodeServerBusy
	}
	// 2.发送邮箱
	if err := myemail.SendMsg(email, sendCode, myemail.CodeMsg); err != nil {
		return code.CodeServerBusy
	}
	return code.CodeSuccess
}

func CheckUserExist(identifier string) (bool, *model.User) {
	var getUser *model.User
	var err error
	// 简单的自动识别逻辑：包含 @ 符号则认为是邮箱
	if strings.Contains(identifier, "@") {
		getUser, err = user.GetUserByEmail(identifier)
	} else {
		getUser, err = user.GetUserByUsername(identifier)
	}

	if err != nil {
		// 只有在真正没找到记录时才返回 false
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		// 这里可以根据需要处理数据库连接断开等异常情况
		return false, nil
	}

	return true, getUser
}
func insertUser(username, email, password string) (bool, *model.User) {
	if user, err := user.InsertUser(&model.User{
		Email:    email,
		Name:     username,
		Username: username,
		Password: utils.MD5(password),
	}); err != nil {
		return false, nil
	} else {
		return true, user
	}
}
