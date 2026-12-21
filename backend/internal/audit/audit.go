// Package audit 审计日志（只追加）、登录声明与 IP 封禁缓存。
package audit

import (
	"errors"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/db"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

const (
	ActionRootLogin = "root_login"
	ActionManage    = "管理操作"
	ActionList      = "浏览目录"
	ActionView      = "查看"
	ActionDownload  = "下载"
	ActionShareDown = "下载(分享)"
)

// ClientIP 只认 TCP 对端地址，不信任 X-Forwarded-For 等可伪造的请求头。
func ClientIP(c *gin.Context) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(c.Request.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(c.Request.RemoteAddr)
}

func NormalizeIP(ip string) (string, bool) {
	ip = strings.TrimSpace(ip)
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return "", false
	}
	if v4 := parsed.To4(); v4 != nil {
		return v4.String(), true
	}
	return parsed.String(), true
}

var (
	workerOnce sync.Once
	logCh      = make(chan *model.AuditLog, 2048)

	banMu   sync.RWMutex
	banList []model.IPBan
)

func ensureWorker() {
	workerOnce.Do(func() {
		go func() {
			for l := range logCh {
				if err := db.CreateAuditLog(l); err != nil {
					log.Warnf("[audit] write log failed: %v", err)
				}
			}
		}()
	})
}

// Init 加载封禁列表并启动异步写入协程（必须在数据库迁移之后调用）。
func Init() {
	ensureWorker()
	ReloadBans()
}

func ReloadBans() {
	bans, err := db.ListIPBans()
	if err != nil {
		log.Warnf("[audit] load ip bans failed: %v", err)
		return
	}
	banMu.Lock()
	banList = bans
	banMu.Unlock()
}

func Bans() []model.IPBan {
	banMu.RLock()
	defer banMu.RUnlock()
	out := make([]model.IPBan, len(banList))
	copy(out, banList)
	return out
}

func IsBanned(ip string) (model.IPBan, bool) {
	ip = strings.TrimSpace(ip)
	banMu.RLock()
	defer banMu.RUnlock()
	for _, b := range banList {
		if b.IP == ip {
			return b, true
		}
	}
	return model.IPBan{}, false
}

var ErrInvalidIP = errors.New("IP 地址格式不正确")

func AddBan(ip, reason, by string) (*model.IPBan, error) {
	norm, ok := NormalizeIP(ip)
	if !ok {
		return nil, ErrInvalidIP
	}
	ban := &model.IPBan{IP: norm, Reason: strings.TrimSpace(reason), CreatedBy: by, CreatedAt: time.Now()}
	if err := db.AddIPBan(ban); err != nil {
		return nil, err
	}
	ReloadBans()
	return ban, nil
}

func RemoveBan(id uint) error {
	if err := db.DeleteIPBan(id); err != nil {
		return err
	}
	ReloadBans()
	return nil
}

// Log 异步写入（接口请求路径上不阻塞响应）。
func Log(l model.AuditLog) {
	ensureWorker()
	if l.CreatedAt.IsZero() {
		l.CreatedAt = time.Now()
	}
	select {
	case logCh <- &l:
	default:
		log.Warnf("[audit] log queue is full, drop action=%s user=%s", l.Action, l.Username)
	}
}

func LogRootLogin(user *model.User, c *gin.Context, person, purpose, result string) {
	ensureWorker()
	entry := &model.AuditLog{
		CreatedAt: time.Now(),
		UserID:    user.ID,
		Username:  user.Username,
		Role:      user.Role,
		IP:        ClientIP(c),
		Action:    ActionRootLogin,
		Detail:    result,
		Person:    strings.TrimSpace(person),
		Purpose:   strings.TrimSpace(purpose),
		Result:    result,
		UserAgent: c.GetHeader("User-Agent"),
	}
	if err := db.CreateAuditLog(entry); err != nil {
		log.Warnf("[audit] write root login log failed: %v", err)
	}
}

// LogAccess 记录一次文件访问（浏览目录 / 查看 / 下载）。
func LogAccess(user *model.User, c *gin.Context, action, detail string) {
	if user == nil {
		return
	}
	Log(model.AuditLog{
		UserID:    user.ID,
		Username:  user.Username,
		Role:      user.Role,
		IP:        ClientIP(c),
		Action:    action,
		Detail:    detail,
		UserAgent: c.GetHeader("User-Agent"),
	})
}

func LogManage(user *model.User, c *gin.Context, detail string) {
	if user == nil {
		return
	}
	Log(model.AuditLog{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		IP:       ClientIP(c),
		Action:   ActionManage,
		Detail:   detail,
	})
}

// List 查询审计日志（只读）。
func List(f db.AuditFilter) ([]model.AuditLog, int64, error) {
	return db.ListAuditLogs(f)
}
