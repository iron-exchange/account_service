package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"account_service/internal/controller/middleware"
	"account_service/internal/controller/user"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()

			// 全局中间件
			s.Use(middleware.CORS)
			s.Use(middleware.Logger)

			// 注册路由
			s.Group("/api/v1", func(group *ghttp.RouterGroup) {
				// 用户模块
				group.Group("/user", func(userGroup *ghttp.RouterGroup) {
					userCtrl := user.NewController()
					userCtrl.RegisterRoutes(userGroup)
				})

				// 健康检查
				group.GET("/health", func(r *ghttp.Request) {
					r.Response.WriteJson(g.Map{
						"status": "ok",
						"time":   g.Timestamp(),
					})
				})
			})

			s.Run()
			return nil
		},
	}
)
