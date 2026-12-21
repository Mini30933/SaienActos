package handles

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image/png"

	"strings"

	"github.com/OpenListTeam/OpenList/v4/internal/audit"
	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/db"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/OpenListTeam/OpenList/v4/server/common"
	"github.com/OpenListTeam/go-cache"
	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"
)

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password"`
	OtpCode  string `json:"otp_code"`
	// Remember 为 true 时写入 7 天有效的 HttpOnly Cookie，实现 7 天内免密登录
	Remember bool `json:"remember"`
	// 人机验证（登录必须携带）
	CaptchaID   string `json:"captcha_id"`
	CaptchaCode string `json:"captcha_code"`
	// root 账户每次登录必须声明登录人员与本次用途（写入不可删除的审计日志）
	LoginPerson  string `json:"login_person"`
	LoginPurpose string `json:"login_purpose"`
}

// Login Deprecated
func Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	req.Password = model.StaticHash(req.Password)
	loginHash(c, &req)
}

// LoginHash login with password hashed by sha256
func LoginHash(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	loginHash(c, &req)
}

func loginHash(c *gin.Context, req *LoginReq) {
	// 人机验证：每次登录都必须先通过验证码
	if !checkCaptchaOrResp(c, req.CaptchaID, req.CaptchaCode) {
		return
	}
	// check count of login
	ip := audit.ClientIP(c)
	count, ok := model.LoginCache.Get(ip)
	if ok && count >= model.DefaultMaxAuthRetries {
		// 被拒时不能再续期：自动重试的客户端（如凭据失效的 Subsonic/Web 轮询）
		// 会每来一次就刷新锁定窗口，把自己永久锁死。锁定窗口只在计数时设定。
		if strings.EqualFold(strings.TrimSpace(req.Username), "root") {
			audit.LogRootLogin(&model.User{Username: "root", Role: model.ROOT}, c, req.LoginPerson, req.LoginPurpose, "失败：尝试次数过多")
		}
		common.ErrorStrResp(c, model.TooManyAttempts, 429)
		return
	}
	// check username
	user, err := op.GetUserByName(req.Username)
	if err != nil {
		if strings.EqualFold(strings.TrimSpace(req.Username), "root") {
			audit.LogRootLogin(&model.User{Username: "root", Role: model.ROOT}, c, req.LoginPerson, req.LoginPurpose, "失败：用户名或密码错误")
		}
		common.ErrorStrResp(c, model.InvalidUsernameOrPassword, 401)
		model.LoginCache.Set(ip, count+1, cache.WithEx[int](model.DefaultLockDuration))
		return
	}
	// validate password hash
	if err := user.ValidatePwdStaticHash(req.Password); err != nil {
		if user.IsRoot() {
			audit.LogRootLogin(user, c, req.LoginPerson, req.LoginPurpose, "失败：用户名或密码错误")
		}
		common.ErrorStrResp(c, model.InvalidUsernameOrPassword, 401)
		model.LoginCache.Set(ip, count+1, cache.WithEx[int](model.DefaultLockDuration))
		return
	}
	// check 2FA
	if user.OtpSecret != "" {
		if !totp.Validate(req.OtpCode, user.OtpSecret) {
			if user.IsRoot() {
				audit.LogRootLogin(user, c, req.LoginPerson, req.LoginPurpose, "失败：两步验证码错误")
			}
			// 402 - need opt
			common.ErrorStrResp(c, model.Invalid2FACode, 402)
			model.LoginCache.Set(ip, count+1, cache.WithEx[int](model.DefaultLockDuration))
			return
		}
	}
	// root 每次登录必须填写“登录人员 + 本次用途”
	if user.IsRoot() {
		person := strings.TrimSpace(req.LoginPerson)
		purpose := strings.TrimSpace(req.LoginPurpose)
		if person == "" || purpose == "" {
			audit.LogRootLogin(user, c, person, purpose, "失败：未填写登录人员或用途")
			common.ErrorStrResp(c, "root 登录必须填写登录人员和本次用途", 400)
			return
		}
		if len([]rune(person)) > 64 || len([]rune(purpose)) > 300 {
			audit.LogRootLogin(user, c, person, purpose, "失败：登录人员或用途过长")
			common.ErrorStrResp(c, "登录人员（最多 64 字）或用途（最多 300 字）过长", 400)
			return
		}
		audit.LogRootLogin(user, c, person, purpose, "成功")
	}
	// 记录最近一次登录来源 IP（root 控制台账户列表可见）
	user.LastLoginIP = ip
	_ = op.UpdateUser(user)

	// generate token
	token, err := common.GenerateToken(user)
	if err != nil {
		common.ErrorResp(c, err, 500, true)
		return
	}
	// root 不使用 7 天免密，每次登录都必须重新声明登录人员与用途
	remember := req.Remember
	if user.IsRoot() {
		remember = false
	}
	common.SetAuthCookie(c, token, remember)
	common.SuccessResp(c, gin.H{"token": token})
	model.LoginCache.Del(ip)
}

type UserResp struct {
	model.User
	Otp bool `json:"otp"`
}

// CurrentUser get current user by token
// if token is empty, return guest user
func CurrentUser(c *gin.Context) {
	user := c.Request.Context().Value(conf.UserKey).(*model.User)
	userResp := UserResp{
		User: *user,
	}
	userResp.Password = ""
	if userResp.OtpSecret != "" {
		userResp.Otp = true
	}
	common.SuccessResp(c, userResp)
}

func UpdateCurrent(c *gin.Context) {
	var req model.User
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	user := c.Request.Context().Value(conf.UserKey).(*model.User)
	if user.IsGuest() {
		common.ErrorStrResp(c, model.GuestCannotUpdateProfile, 403)
		return
	}
	ssoID := req.SsoID
	if req.SsoID != "" && req.SsoID != user.SsoID {
		claims, err := parseSSOBindingToken(c, req.SsoID, ssoBindingProofPurpose)
		if err != nil {
			common.ErrorStrResp(c, "invalid or expired SSO binding proof", 400)
			return
		}
		boundUser, err := db.GetUserBySSOID(claims.SsoID)
		if err == nil && boundUser.ID != user.ID {
			common.ErrorStrResp(c, "SSO account is already bound to another user", 409)
			return
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			common.ErrorResp(c, err, 500)
			return
		}
		ssoID = claims.SsoID
	}
	user.Username = req.Username
	pwdChanged := req.Password != ""
	if pwdChanged {
		user.SetPassword(req.Password)
	}
	user.SsoID = ssoID
	if err := op.UpdateUser(user); err != nil {
		common.ErrorResp(c, err, 500)
	} else {
		if pwdChanged {
			// 改密后旧 token 因 PwdTS 变化自动失效，同时清掉免密 Cookie
			common.ClearAuthCookie(c)
		}
		common.SuccessResp(c)
	}
}

func Generate2FA(c *gin.Context) {
	user := c.Request.Context().Value(conf.UserKey).(*model.User)
	if user.IsGuest() {
		common.ErrorStrResp(c, model.GuestCannotGenerate2FA, 403)
		return
	}
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "OpenList",
		AccountName: user.Username,
	})
	if err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	img, err := key.Image(400, 400)
	if err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	// to base64
	var buf bytes.Buffer
	png.Encode(&buf, img)
	b64 := base64.StdEncoding.EncodeToString(buf.Bytes())
	common.SuccessResp(c, gin.H{
		"qr":     "data:image/png;base64," + b64,
		"secret": key.Secret(),
	})
}

type Verify2FAReq struct {
	Code   string `json:"code" binding:"required"`
	Secret string `json:"secret" binding:"required"`
}

func Verify2FA(c *gin.Context) {
	var req Verify2FAReq
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	user := c.Request.Context().Value(conf.UserKey).(*model.User)
	if user.IsGuest() {
		common.ErrorStrResp(c, model.GuestCannotGenerate2FA, 403)
		return
	}
	if !totp.Validate(req.Code, req.Secret) {
		common.ErrorStrResp(c, model.Invalid2FACode, 400)
		return
	}
	user.OtpSecret = req.Secret
	if err := op.UpdateUser(user); err != nil {
		common.ErrorResp(c, err, 500)
	} else {
		common.SuccessResp(c)
	}
}

func LogOut(c *gin.Context) {
	token := common.RequestToken(c)
	err := common.InvalidateToken(token)
	common.ClearAuthCookie(c)
	if err != nil {
		common.ErrorResp(c, err, 500)
	} else {
		common.SuccessResp(c)
	}
}
