package user

import (
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/guid"
	"golang.org/x/crypto/bcrypt"

	"account_service/internal/consts"
	"account_service/internal/dao"
	"account_service/internal/logic/jwt"
	"account_service/internal/model/entity"
)

var (
	ErrEmailExists       = errors.New("email already exists")
	ErrPhoneExists       = errors.New("phone already exists")
	ErrInvalidEmail      = errors.New("invalid email format")
	ErrInvalidPhone      = errors.New("invalid phone format")
	ErrInvalidPassword   = errors.New("invalid password format")
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidCredential = errors.New("invalid email/phone or password")
	ErrUserDisabled      = errors.New("user is disabled")
	ErrUserDeleted       = errors.New("user is deleted")
)

// Service 用户服务
type Service struct{}

// NewService 创建用户服务
func NewService() *Service {
	return &Service{}
}

// RegisterInput 注册输入
type RegisterInput struct {
	Email    string `json:"email" v:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password" v:"required|length:8,32"`
	Nickname string `json:"nickname"`
}

// Register 用户注册
func (s *Service) Register(ctx context.Context, in *RegisterInput) (userID int64, err error) {
	// 1. 参数校验
	if in.Email == "" && in.Phone == "" {
		return 0, errors.New("email or phone is required")
	}

	// 邮箱格式校验
	if in.Email != "" {
		if !isValidEmail(in.Email) {
			return 0, ErrInvalidEmail
		}
	}

	// 手机号格式校验
	if in.Phone != "" {
		if !isValidPhone(in.Phone) {
			return 0, ErrInvalidPhone
		}
	}

	// 密码强度校验
	if !isValidPassword(in.Password) {
		return 0, ErrInvalidPassword
	}

	// 2. 检查邮箱/手机号是否已存在
	if in.Email != "" {
		exists, err := dao.Users.Ctx(ctx).Where("email", in.Email).One()
		if err != nil {
			return 0, err
		}
		if exists != nil {
			return 0, ErrEmailExists
		}
	}

	if in.Phone != "" {
		exists, err := dao.Users.Ctx(ctx).Where("phone", in.Phone).One()
		if err != nil {
			return 0, err
		}
		if exists != nil {
			return 0, ErrPhoneExists
		}
	}

	// 3. 密码加密
	passwordHash, err := hashPassword(in.Password)
	if err != nil {
		return 0, err
	}

	// 4. 生成 UUID
	uuid := guid.S()

	// 5. 插入用户记录
	result, err := dao.Users.Ctx(ctx).Insert(entity.Users{
		Uuid:         uuid,
		Email:        in.Email,
		Phone:        in.Phone,
		PasswordHash: passwordHash,
		Nickname:     in.Nickname,
		Status:       consts.UserStatusNormal,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	})
	if err != nil {
		return 0, err
	}

	userID, err = result.LastInsertId()
	if err != nil {
		return 0, err
	}

	g.Log().Infof(ctx, "User registered successfully: userID=%d, email=%s, phone=%s", userID, in.Email, in.Phone)

	return userID, nil
}

// LoginInput 登录输入
type LoginInput struct {
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Password  string `json:"password" v:"required"`
	IP        string `json:"ip"`
	UserAgent string `json:"user_agent"`
}

// LoginOutput 登录输出
type LoginOutput struct {
	UserID       int64  `json:"user_id"`
	UUID         string `json:"uuid"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	Nickname     string `json:"nickname"`
	Avatar       string `json:"avatar"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// Login 用户登录
func (s *Service) Login(ctx context.Context, in *LoginInput) (*LoginOutput, error) {
	// 1. 参数校验
	if in.Email == "" && in.Phone == "" {
		return nil, errors.New("email or phone is required")
	}

	// 2. 查询用户
	var user *entity.Users
	var loginType int
	var err error

	if in.Email != "" {
		user, err = s.GetUserByEmail(ctx, in.Email)
		loginType = consts.LoginTypeEmail
	} else {
		user, err = s.GetUserByPhone(ctx, in.Phone)
		loginType = consts.LoginTypePhone
	}

	if err != nil {
		// 记录失败日志
		_ = s.RecordLoginLog(ctx, 0, loginType, in.IP, in.UserAgent, consts.LoginStatusFailed, err.Error())
		return nil, ErrInvalidCredential
	}

	// 3. 校验密码
	if !checkPassword(in.Password, user.PasswordHash) {
		// 记录失败日志
		_ = s.RecordLoginLog(ctx, user.Id, loginType, in.IP, in.UserAgent, consts.LoginStatusFailed, "invalid password")
		return nil, ErrInvalidCredential
	}

	// 4. 检查用户状态
	if user.Status == consts.UserStatusDisabled {
		_ = s.RecordLoginLog(ctx, user.Id, loginType, in.IP, in.UserAgent, consts.LoginStatusFailed, "user disabled")
		return nil, ErrUserDisabled
	}
	if user.Status == consts.UserStatusDeleted {
		_ = s.RecordLoginLog(ctx, user.Id, loginType, in.IP, in.UserAgent, consts.LoginStatusFailed, "user deleted")
		return nil, ErrUserDeleted
	}

	// 5. 生成 Token
	accessToken, err := jwt.GenerateAccessToken(user.Id, user.Uuid, user.Email, user.Phone)
	if err != nil {
		g.Log().Errorf(ctx, "Failed to generate access token: %v", err)
		return nil, errors.New("failed to generate token")
	}

	refreshToken, err := jwt.GenerateRefreshToken(user.Id)
	if err != nil {
		g.Log().Errorf(ctx, "Failed to generate refresh token: %v", err)
		return nil, errors.New("failed to generate token")
	}

	// 6. 保存 Refresh Token
	_, err = dao.RefreshTokens.Ctx(ctx).Insert(entity.RefreshTokens{
		UserId:    user.Id,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(time.Duration(consts.JWTRefreshTokenExpire) * time.Second),
		CreatedAt: time.Now(),
	})
	if err != nil {
		g.Log().Errorf(ctx, "Failed to save refresh token: %v", err)
	}

	// 7. 记录成功日志
	_ = s.RecordLoginLog(ctx, user.Id, loginType, in.IP, in.UserAgent, consts.LoginStatusSuccess, "")

	g.Log().Infof(ctx, "User logged in successfully: userID=%d", user.Id)

	return &LoginOutput{
		UserID:       user.Id,
		UUID:         user.Uuid,
		Email:        user.Email,
		Phone:        user.Phone,
		Nickname:     user.Nickname,
		Avatar:       user.Avatar,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// GetUserByEmail 根据邮箱获取用户
func (s *Service) GetUserByEmail(ctx context.Context, email string) (*entity.Users, error) {
	var user *entity.Users
	err := dao.Users.Ctx(ctx).Where("email", email).Scan(&user)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// GetUserByPhone 根据手机号获取用户
func (s *Service) GetUserByPhone(ctx context.Context, phone string) (*entity.Users, error) {
	var user *entity.Users
	err := dao.Users.Ctx(ctx).Where("phone", phone).Scan(&user)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// GetUserByID 根据ID获取用户
func (s *Service) GetUserByID(ctx context.Context, userID int64) (*entity.Users, error) {
	var user *entity.Users
	err := dao.Users.Ctx(ctx).Where("id", userID).Scan(&user)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// RecordLoginLog 记录登录日志
func (s *Service) RecordLoginLog(ctx context.Context, userID int64, loginType int, ip, userAgent string, status int, failReason string) error {
	// 生成设备指纹 (简化版: IP + UserAgent 的哈希)
	deviceFingerprint := generateDeviceFingerprint(ip, userAgent)

	_, err := dao.LoginLogs.Ctx(ctx).Insert(entity.LoginLogs{
		UserId:            userID,
		LoginType:         loginType,
		Ip:                ip,
		UserAgent:         userAgent,
		DeviceFingerprint: deviceFingerprint,
		Status:            status,
		FailReason:        failReason,
		CreatedAt:         time.Now(),
	})

	return err
}

// UpdateProfile 更新用户资料
func (s *Service) UpdateProfile(ctx context.Context, userID int64, nickname, avatar string) error {
	_, err := dao.Users.Ctx(ctx).Where("id", userID).Update(g.Map{
		"nickname":   nickname,
		"avatar":     avatar,
		"updated_at": time.Now(),
	})
	return err
}

// ChangePassword 修改密码
func (s *Service) ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) error {
	// 1. 获取用户
	user, err := s.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	// 2. 校验旧密码
	if !checkPassword(oldPassword, user.PasswordHash) {
		return errors.New("old password is incorrect")
	}

	// 3. 校验新密码强度
	if !isValidPassword(newPassword) {
		return ErrInvalidPassword
	}

	// 4. 加密新密码
	newPasswordHash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}

	// 5. 更新密码
	_, err = dao.Users.Ctx(ctx).Where("id", userID).Update(g.Map{
		"password_hash": newPasswordHash,
		"updated_at":    time.Now(),
	})

	return err
}

// ============ 工具函数 ============

// hashPassword 密码加密
func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// checkPassword 密码校验
func checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// isValidEmail 邮箱格式校验
func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

// isValidPhone 手机号格式校验 (简化版,仅支持中国手机号)
func isValidPhone(phone string) bool {
	pattern := `^1[3-9]\d{9}$`
	matched, _ := regexp.MatchString(pattern, phone)
	return matched
}

// isValidPassword 密码强度校验
// 至少8位,包含大小写字母和数字
func isValidPassword(password string) bool {
	if len(password) < consts.PasswordMinLength || len(password) > consts.PasswordMaxLength {
		return false
	}

	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)

	return hasUpper && hasLower && hasDigit
}

// generateDeviceFingerprint 生成设备指纹
func generateDeviceFingerprint(ip, userAgent string) string {
	hash := md5.Sum([]byte(ip + userAgent))
	return fmt.Sprintf("%x", hash)
}
