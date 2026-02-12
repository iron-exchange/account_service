package consts

// 用户状态
const (
	UserStatusNormal   = 1 // 正常
	UserStatusDisabled = 2 // 禁用
	UserStatusDeleted  = 3 // 注销
)

// 登录类型
const (
	LoginTypeEmail = 1 // 邮箱登录
	LoginTypePhone = 2 // 手机号登录
)

// 登录状态
const (
	LoginStatusSuccess = 1 // 成功
	LoginStatusFailed  = 2 // 失败
)

// JWT 配置
const (
	JWTAccessTokenExpire  = 3600      // Access Token 过期时间 (秒) - 1小时
	JWTRefreshTokenExpire = 86400 * 7 // Refresh Token 过期时间 (秒) - 7天
)

// 密码规则
const (
	PasswordMinLength = 8  // 密码最小长度
	PasswordMaxLength = 32 // 密码最大长度
)

// 验证码
const (
	VerifyCodeLength = 6   // 验证码长度
	VerifyCodeExpire = 300 // 验证码过期时间 (秒) - 5分钟
)
