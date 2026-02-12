package middleware

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Logger 日志中间件
func Logger(r *ghttp.Request) {
	start := time.Now()

	// 记录请求信息
	g.Log().Infof(r.Context(), "[API] %s %s from %s",
		r.Method, r.URL.Path, r.GetClientIp())

	// 继续处理
	r.Middleware.Next()

	// 记录响应时间
	duration := time.Since(start)
	g.Log().Infof(r.Context(), "[API] %s %s completed in %v",
		r.Method, r.URL.Path, duration)
}

// CORS 跨域中间件
func CORS(r *ghttp.Request) {
	r.Response.CORSDefault()
	r.Middleware.Next()
}
