package middlewares

import (
	"crypto/subtle"
	"errors"
	"strings"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/OpenListTeam/OpenList/v4/internal/setting"
	"github.com/OpenListTeam/OpenList/v4/server/common"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

// tokenCandidates 返回本次请求可能携带的登录 token：
// Authorization 头（旧客户端/接口调用）优先，其次 HttpOnly Cookie（7 天免密登录）。
// 两个都带上时依次尝试，避免本地残留的旧 token 把有效的免密 Cookie 挡住。
func tokenCandidates(c *gin.Context) []string {
	header := strings.TrimSpace(c.GetHeader("Authorization"))
	cookie, _ := c.Cookie(common.AuthCookieName)
	cookie = strings.TrimSpace(cookie)
	res := make([]string, 0, 2)
	if header != "" {
		res = append(res, header)
	}
	if cookie != "" && cookie != header {
		res = append(res, cookie)
	}
	return res
}

func authenticateToken(token string) (*model.User, error) {
	userClaims, err := common.ParseToken(token)
	if err != nil {
		return nil, err
	}
	user, err := op.GetUserByName(userClaims.Username)
	if err != nil {
		return nil, err
	}
	// validate password timestamp
	if userClaims.PwdTS != user.PwdTS {
		return nil, errors.New("Password has been changed, login please")
	}
	if user.Disabled {
		return nil, errors.New("Current user is disabled, replace please")
	}
	return user, nil
}

// Auth is a middleware that checks if the user is logged in.
// if token is empty, set user to guest
func Auth(allowDisabledGuest bool) func(c *gin.Context) {
	return func(c *gin.Context) {
		tokens := tokenCandidates(c)
		// 不再给“没带 token”的请求自动发游客身份：游客也必须先过人机验证并领取游客 token
		if len(tokens) == 0 {
			_ = allowDisabledGuest
			common.ErrorStrResp(c, "请先登录", 401)
			c.Abort()
			return
		}
		var lastErr error
		for _, token := range tokens {
			if subtle.ConstantTimeCompare([]byte(token), []byte(setting.GetStr(conf.Token))) == 1 {
				admin, err := op.GetAdmin()
				if err != nil {
					common.ErrorResp(c, err, 500)
					c.Abort()
					return
				}
				common.GinAppendValues(c, conf.UserKey, admin)
				log.Debugf("use admin token: %+v", admin)
				c.Next()
				return
			}
			user, err := authenticateToken(token)
			if err != nil {
				lastErr = err
				continue
			}
			common.GinAppendValues(c, conf.UserKey, user)
			log.Debugf("use login token: %+v", user)
			c.Next()
			return
		}
		if lastErr == nil {
			lastErr = errors.New("couldn't handle this token")
		}
		common.ErrorStrResp(c, lastErr.Error(), 401)
		c.Abort()
	}
}

func Authn(c *gin.Context) {
	tokens := tokenCandidates(c)
	if len(tokens) == 0 {
		guest, err := op.GetGuest()
		if err != nil {
			common.ErrorResp(c, err, 500)
			c.Abort()
			return
		}
		common.GinAppendValues(c, conf.UserKey, guest)
		log.Debugf("use empty token: %+v", guest)
		c.Next()
		return
	}
	var lastErr error
	for _, token := range tokens {
		if subtle.ConstantTimeCompare([]byte(token), []byte(setting.GetStr(conf.Token))) == 1 {
			admin, err := op.GetAdmin()
			if err != nil {
				common.ErrorResp(c, err, 500)
				c.Abort()
				return
			}
			common.GinAppendValues(c, conf.UserKey, admin)
			log.Debugf("use admin token: %+v", admin)
			c.Next()
			return
		}
		user, err := authenticateToken(token)
		if err != nil {
			lastErr = err
			continue
		}
		common.GinAppendValues(c, conf.UserKey, user)
		log.Debugf("use login token: %+v", user)
		c.Next()
		return
	}
	if lastErr == nil {
		lastErr = errors.New("couldn't handle this token")
	}
	common.ErrorStrResp(c, lastErr.Error(), 401)
	c.Abort()
}

func AuthNotGuest(c *gin.Context) {
	user := c.Request.Context().Value(conf.UserKey).(*model.User)
	if user.IsGuest() {
		common.ErrorStrResp(c, "You are a guest", 403)
		c.Abort()
	} else {
		c.Next()
	}
}

func AuthAdmin(c *gin.Context) {
	user := c.Request.Context().Value(conf.UserKey).(*model.User)
	if !user.IsAdmin() {
		common.ErrorStrResp(c, "You are not an admin", 403)
		c.Abort()
	} else {
		c.Next()
	}
}
// CurrentOrGuestUser 尝试从 token / Cookie 识别用户；未登录或 token 无效时返回游客账户。
// 用于 /d、/p 等不走 Auth 中间件的下载路由做访问审计。
func CurrentOrGuestUser(c *gin.Context) *model.User {
	for _, token := range tokenCandidates(c) {
		if u, err := authenticateToken(token); err == nil {
			return u
		}
	}
	guest, err := op.GetGuest()
	if err == nil {
		return guest
	}
	return nil
}
