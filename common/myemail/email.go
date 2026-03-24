package myemail

import (
	"fmt"
	"github.com/spf13/viper"
	"gopkg.in/gomail.v2"
)

const (
	CodeMsg     = "GoAI验证码如下(验证码仅限于2分钟有效): "
	UserNameMsg = "GoAI的账号如下，请保留好，后续可以用账号/邮箱登录 "
)

func SendMsg(email, code, msg string) error {
	m := gomail.NewMessage()
	//alias := viper.GetString("email.alias")
	host := viper.GetString("email.host")
	port := viper.GetInt("email.port")
	username := viper.GetString("email.username")
	password := viper.GetString("email.password")

	//发件人
	m.SetHeader("From", username)
	//收件人
	m.SetHeader("To", email)
	//主题
	m.SetHeader("Subject", "来自GoAI的信息")
	//正文 text/plain 纯文本
	m.SetBody("text/plain", msg+" "+code)
	//配置SMTP服务器和授权码，587
	dialer := gomail.NewDialer(host, port, username, password)

	//发送邮件
	if err := dialer.DialAndSend(m); err != nil {
		fmt.Printf("DialAndSend error: %v\n", err)
		return err
	}
	fmt.Printf("SendMsg success!\n")
	return nil
}
