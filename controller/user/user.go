package user

import (
	"GoAI/common/code"
	"GoAI/controller"
	"GoAI/service/user"
	"github.com/gin-gonic/gin"
	"net/http"
)

type (
	// LoginRequest 这里的Username只能是账号登录，和我做的另一个项目有区别（邮箱账号均可)
	LoginRequest struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	// LoginResponse omitempty当字段为空的时候，不返回这个东西
	LoginResponse struct {
		controller.Response
		Token string `json:"token,omitempty"`
	}
	// RegisterRequest 验证码由后端生成，存放到redis中，固然需要先发送一次请求CaptchaRequest,然后用返回的验证码
	//邮箱以及密码进行注册，后续再将账号进行返回
	RegisterRequest struct {
		Email    string `json:"email" binding:"required"`
		Captcha  string `json:"captcha"`
		Password string `json:"password"`
	}
	// RegisterResponse 注册成功之后，直接让其进行登录状态
	RegisterResponse struct {
		controller.Response
		Token string `json:"token,omitempty"`
	}
	CaptchaRequest struct {
		Email string `json:"email" binding:"required"`
	}
	CaptchaResponse struct {
		controller.Response
	}
)

// Login POST /api/v1/user/login
func Login(c *gin.Context) {
	req := &LoginRequest{}
	res := &LoginResponse{}

	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}
	token, code_ := user.Login(req.Username, req.Password)
	if code_ != code.CodeSuccess {
		c.JSON(http.StatusOK, res.CodeOf(code_))
		return
	}
	res.Success()
	res.Token = token
	c.JSON(http.StatusOK, res)
}

// Register POST /api/v1/user/register
func Register(c *gin.Context) {
	req := &RegisterRequest{}
	res := &RegisterResponse{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
	}
	token, code_ := user.Register(req.Email, req.Password, req.Captcha)
	if code_ != code.CodeSuccess {
		c.JSON(http.StatusOK, res.CodeOf(code_))
		return
	}
	res.Success()
	res.Token = token
	c.JSON(http.StatusOK, res)
}

// HandleCaptcha POST /api/v1/user/captcha
func HandleCaptcha(c *gin.Context) {
	req := &CaptchaRequest{}
	res := &CaptchaResponse{}

	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}
	code_ := user.SendCaptcha(req.Email)
	if code_ != code.CodeSuccess {
		c.JSON(http.StatusOK, res.CodeOf(code_))
		return
	}
	res.Success()
	c.JSON(http.StatusOK, res)
}
