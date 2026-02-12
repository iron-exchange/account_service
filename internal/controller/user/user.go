package user

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"account_service/internal/controller/middleware"
	"account_service/internal/logic/user"
)

// Controller 用户控制器
type Controller struct {
	userService *user.Service
}

// NewController 创建用户控制器
func NewController() *Controller {
	return &Controller{
		userService: user.NewService(),
	}
}

// Register 用户注册
// POST /api/v1/user/register
func (c *Controller) Register(r *ghttp.Request) {
	var req user.RegisterInput
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code":    1001,
			"message": "invalid parameters",
			"data":    nil,
		})
		return
	}

	userID, err := c.userService.Register(r.Context(), &req)
	if err != nil {
		code := 5000
		message := err.Error()

		// 根据错误类型返回不同错误码
		switch err {
		case user.ErrEmailExists:
			code = 2001
			message = "email already exists"
		case user.ErrPhoneExists:
			code = 2002
			message = "phone already exists"
		case user.ErrInvalidEmail:
			code = 1002
			message = "invalid email format"
		case user.ErrInvalidPhone:
			code = 1003
			message = "invalid phone format"
		case user.ErrInvalidPassword:
			code = 1004
			message = "password must be 8-32 characters and contain uppercase, lowercase and digits"
		}

		r.Response.WriteJson(g.Map{
			"code":    code,
			"message": message,
			"data":    nil,
		})
		return
	}

	r.Response.WriteJson(g.Map{
		"code":    0,
		"message": "success",
		"data": g.Map{
			"user_id": userID,
		},
	})
}

// Login 用户登录
// POST /api/v1/user/login
func (c *Controller) Login(r *ghttp.Request) {
	var req user.LoginInput
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code":    1001,
			"message": "invalid parameters",
			"data":    nil,
		})
		return
	}

	// 获取 IP 和 UserAgent
	req.IP = r.GetClientIp()
	req.UserAgent = r.Header.Get("User-Agent")

	result, err := c.userService.Login(r.Context(), &req)
	if err != nil {
		code := 5000
		message := err.Error()

		switch err {
		case user.ErrInvalidCredential:
			code = 2003
			message = "invalid email/phone or password"
		case user.ErrUserDisabled:
			code = 2004
			message = "user is disabled"
		case user.ErrUserDeleted:
			code = 2005
			message = "user is deleted"
		}

		r.Response.WriteJson(g.Map{
			"code":    code,
			"message": message,
			"data":    nil,
		})
		return
	}

	r.Response.WriteJson(g.Map{
		"code":    0,
		"message": "success",
		"data":    result,
	})
}

// GetProfile 获取用户资料
// GET /api/v1/user/profile
func (c *Controller) GetProfile(r *ghttp.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		r.Response.WriteJson(g.Map{
			"code":    1002,
			"message": "unauthorized",
			"data":    nil,
		})
		return
	}

	user, err := c.userService.GetUserByID(r.Context(), userID)
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code":    5000,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	r.Response.WriteJson(g.Map{
		"code":    0,
		"message": "success",
		"data": g.Map{
			"user_id":  user.Id,
			"uuid":     user.Uuid,
			"email":    user.Email,
			"phone":    user.Phone,
			"nickname": user.Nickname,
			"avatar":   user.Avatar,
			"status":   user.Status,
		},
	})
}

// UpdateProfile 更新用户资料
// PUT /api/v1/user/profile
func (c *Controller) UpdateProfile(r *ghttp.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		r.Response.WriteJson(g.Map{
			"code":    1002,
			"message": "unauthorized",
			"data":    nil,
		})
		return
	}

	var req struct {
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatar"`
	}
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code":    1001,
			"message": "invalid parameters",
			"data":    nil,
		})
		return
	}

	err := c.userService.UpdateProfile(r.Context(), userID, req.Nickname, req.Avatar)
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code":    5000,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	r.Response.WriteJson(g.Map{
		"code":    0,
		"message": "success",
		"data":    nil,
	})
}

// ChangePassword 修改密码
// POST /api/v1/user/change-password
func (c *Controller) ChangePassword(r *ghttp.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		r.Response.WriteJson(g.Map{
			"code":    1002,
			"message": "unauthorized",
			"data":    nil,
		})
		return
	}

	var req struct {
		OldPassword string `json:"old_password" v:"required"`
		NewPassword string `json:"new_password" v:"required|length:8,32"`
	}
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code":    1001,
			"message": "invalid parameters",
			"data":    nil,
		})
		return
	}

	err := c.userService.ChangePassword(r.Context(), userID, req.OldPassword, req.NewPassword)
	if err != nil {
		code := 5000
		message := err.Error()

		if err == user.ErrInvalidPassword {
			code = 1004
			message = "password must be 8-32 characters and contain uppercase, lowercase and digits"
		}

		r.Response.WriteJson(g.Map{
			"code":    code,
			"message": message,
			"data":    nil,
		})
		return
	}

	r.Response.WriteJson(g.Map{
		"code":    0,
		"message": "success",
		"data":    nil,
	})
}

// RegisterRoutes 注册路由
func (c *Controller) RegisterRoutes(group *ghttp.RouterGroup) {
	// 公开接口 (无需认证)
	group.POST("/register", c.Register)
	group.POST("/login", c.Login)

	// 需要认证的接口
	group.Group("/", func(authGroup *ghttp.RouterGroup) {
		authGroup.Middleware(middleware.Auth)
		authGroup.GET("/profile", c.GetProfile)
		authGroup.PUT("/profile", c.UpdateProfile)
		authGroup.POST("/change-password", c.ChangePassword)
	})
}
