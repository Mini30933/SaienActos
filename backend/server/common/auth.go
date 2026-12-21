package common

import (
	"net/http"
	"strings"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/go-cache"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/pkg/errors"
)

var SecretKey []byte

type UserClaims struct {
	Username string `json:"username"`
	PwdTS    int64  `json:"pwd_ts"`
	jwt.RegisteredClaims
}

const (
	// AuthCookieName 是保存登录 token 的 Cookie 名（HttpOnly，前端 JS 不可读）。
	AuthCookieName = "openlist_token"
	// AuthCookieMaxAge 勾选“7天内免密登录”时 Cookie 的有效期（秒）。
	AuthCookieMaxAge = 7 * 24 * 60 * 60
)

// 改为“失效黑名单”而不是“有效白名单”：
// 旧实现把签发过的 token 全放进内存缓存，服务一重启缓存清空，所有已登录设备
// 全部掉线（token is invalidated），7 天免密就无从谈起。
// 现在默认信任签名正确且未过期的 token，只记录主动登出/改密后作废的 token。
var invalidatedTokenCache = cache.NewMemCache[bool]()

func GenerateToken(user *model.User) (tokenString string, err error) {
	claim := UserClaims{
		Username: user.Username,
		PwdTS:    user.PwdTS,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(conf.Conf.TokenExpiresIn) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		}}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	tokenString, err = token.SignedString(SecretKey)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func ParseToken(tokenString string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		return SecretKey, nil
	})
	if IsTokenInvalidated(tokenString) {
		return nil, errors.New("token is invalidated")
	}
	if err != nil {
		if ve, ok := err.(*jwt.ValidationError); ok {
			if ve.Errors&jwt.ValidationErrorMalformed != 0 {
				return nil, errors.New("that's not even a token")
			} else if ve.Errors&jwt.ValidationErrorExpired != 0 {
				return nil, errors.New("token is expired")
			} else if ve.Errors&jwt.ValidationErrorNotValidYet != 0 {
				return nil, errors.New("token not active yet")
			} else {
				return nil, errors.New("couldn't handle this token")
			}
		}
	}
	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("couldn't handle this token")
}

func InvalidateToken(tokenString string) error {
	if tokenString == "" {
		return nil // don't invalidate empty guest token
	}
	invalidatedTokenCache.Set(tokenString, true, cache.WithEx[bool](time.Duration(conf.Conf.TokenExpiresIn)*time.Hour))
	return nil
}

func IsTokenInvalidated(tokenString string) bool {
	_, ok := invalidatedTokenCache.Get(tokenString)
	return ok
}

// SetAuthCookie 在登录成功后写入 HttpOnly Cookie。
// remember=true 时有效期 7 天（关闭浏览器/重开 App 仍免密登录）；
// remember=false 时为会话 Cookie（关闭即失效）。
func SetAuthCookie(c *gin.Context, token string, remember bool) {
	maxAge := 0
	if remember {
		maxAge = AuthCookieMaxAge
	}
	secure := c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(AuthCookieName, token, maxAge, "/", "", secure, true)
}

// ClearAuthCookie 清除登录 Cookie（登出、修改密码后调用）。
func ClearAuthCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(AuthCookieName, "", -1, "/", "", false, true)
}

// RequestToken 取本次请求携带的 token：优先 Authorization 头（兼容旧客户端），
// 没有时回退到 HttpOnly Cookie（7 天免密登录）。
func RequestToken(c *gin.Context) string {
	if token := strings.TrimSpace(c.GetHeader("Authorization")); token != "" {
		return token
	}
	if token, err := c.Cookie(AuthCookieName); err == nil {
		return token
	}
	return ""
}