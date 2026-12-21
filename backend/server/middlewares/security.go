package middlewares

import (
	"github.com/OpenListTeam/OpenList/v4/internal/audit"
	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/server/common"
	"github.com/gin-gonic/gin"
)

func isRootRequest(c *gin.Context) bool {
	for _, token := range tokenCandidates(c) {
		if u, err := authenticateToken(token); err == nil && u.IsRoot() {
			return true
		}
	}
	return false
}

// IPBanCheck 封禁 IP 拦截：被封禁的公网 IP 所有请求直接 403（root 本人不受影响，避免误封自己无法解封）。
func IPBanCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := audit.ClientIP(c)
		if ban, ok := audit.IsBanned(ip); ok {
			if !isRootRequest(c) {
				msg := "您的 IP 已被封禁"
				if ban.Reason != "" {
					msg += "：" + ban.Reason
				}
				common.ErrorStrResp(c, msg, 403)
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

// AuthRoot 仅允许 root 账户访问。
func AuthRoot(c *gin.Context) {
	v, ok := c.Request.Context().Value(conf.UserKey).(*model.User)
	if !ok || v == nil || !v.IsRoot() {
		common.ErrorStrResp(c, "仅 root 账户可以访问", 403)
		c.Abort()
		return
	}
	c.Next()
}
