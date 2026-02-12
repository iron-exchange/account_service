package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"account_service/internal/logic/jwt"
)

// Auth JWT 认证中间件
func Auth(r *ghttp.Request) {
	// 从 Header 获取 Token
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		r.Response.WriteJson(g.Map{
			"code":    1002,
			"message": "missing authorization header",
			"data":    nil,
		})
		r.ExitAll()
		return
	}

	// 解析 Bearer Token
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		r.Response.WriteJson(g.Map{
			"code":    1002,
			"message": "invalid authorization header format",
			"data":    nil,
		})
		r.ExitAll()
		return
	}

	tokenString := parts[1]

	// 验证 Token
	claims, err := jwt.ParseToken(tokenString)
	if err != nil {
		message := "invalid token"
		if err == jwt.ErrExpiredToken {
			message = "token expired"
		}

		r.Response.WriteJson(g.Map{
			"code":    1002,
			"message": message,
			"data":    nil,
		})
		r.ExitAll()
		return
	}

	// 将用户信息存入上下文
	r.SetCtxVar("user_id", claims.UserID)
	r.SetCtxVar("uuid", claims.UUID)
	r.SetCtxVar("email", claims.Email)
	r.SetCtxVar("phone", claims.Phone)

	// 继续处理
	r.Middleware.Next()
}

// GetUserID 从上下文获取用户ID
func GetUserID(r *ghttp.Request) int64 {
	userID := r.GetCtxVar("user_id")
	if userID.IsNil() {
		return 0
	}
	return userID.Int64()
}

// GetUUID 从上下文获取用户UUID
func GetUUID(r *ghttp.Request) string {
	uuid := r.GetCtxVar("uuid")
	if uuid.IsNil() {
		return ""
	}
	return uuid.String()
}
