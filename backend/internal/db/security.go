package db

import (
	"fmt"
	"strings"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/model"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// EnsureAuditImmutability 给审计日志表加上 SQLite 触发器，从数据库层面禁止修改和删除，
// 即使有人拿到了接口或 ORM 句柄也删不掉历史记录。
func EnsureAuditImmutability() error {
	if db.Dialector.Name() != "sqlite" {
		return nil
	}
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(&model.AuditLog{}); err != nil {
		return err
	}
	table := stmt.Schema.Table
	qs := []string{
		fmt.Sprintf("CREATE TRIGGER IF NOT EXISTS `%s_no_update` BEFORE UPDATE ON `%s` BEGIN SELECT RAISE(ABORT, 'audit log is append-only'); END;", table, table),
		fmt.Sprintf("CREATE TRIGGER IF NOT EXISTS `%s_no_delete` BEFORE DELETE ON `%s` BEGIN SELECT RAISE(ABORT, 'audit log is append-only'); END;", table, table),
	}
	for _, q := range qs {
		if err := db.Exec(q).Error; err != nil {
			return err
		}
	}
	return nil
}

func CreateAuditLog(l *model.AuditLog) error {
	if l.CreatedAt.IsZero() {
		l.CreatedAt = time.Now()
	}
	return db.Create(l).Error
}

type AuditFilter struct {
	Category string // login / access / manage / ""
	Username string
	IP       string
	Keyword  string
	Page     int
	PerPage  int
}

func ListAuditLogs(f AuditFilter) (logs []model.AuditLog, total int64, err error) {
	q := db.Model(&model.AuditLog{})
	switch f.Category {
	case "login":
		q = q.Where("action = ?", "root_login")
	case "access":
		q = q.Where("action IN ?", []string{"浏览目录", "查看", "下载", "下载(分享)"})
	case "manage":
		q = q.Where("action = ?", "管理操作")
	}
	if f.Username != "" {
		q = q.Where("username = ?", f.Username)
	}
	if f.IP != "" {
		q = q.Where("ip = ?", f.IP)
	}
	if f.Keyword != "" {
		like := "%" + strings.TrimSpace(f.Keyword) + "%"
		q = q.Where("(detail LIKE ? OR person LIKE ? OR purpose LIKE ? OR username LIKE ?)", like, like, like, like)
	}
	if err = q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PerPage < 1 || f.PerPage > 200 {
		f.PerPage = 30
	}
	err = q.Order("id DESC").Offset((f.Page - 1) * f.PerPage).Limit(f.PerPage).Find(&logs).Error
	return logs, total, err
}

func ListIPBans() (bans []model.IPBan, err error) {
	err = db.Order("id DESC").Find(&bans).Error
	return bans, err
}

func AddIPBan(b *model.IPBan) error {
	return db.Create(b).Error
}

func DeleteIPBan(id uint) error {
	return db.Delete(&model.IPBan{}, id).Error
}

func DeleteIPBanByIP(ip string) error {
	return db.Where("ip = ?", ip).Delete(&model.IPBan{}).Error
}

func DeleteUserByIDRaw(id uint) error {
	return db.Delete(&model.User{}, id).Error
}

func GetAllUsers() (users []model.User, err error) {
	err = db.Order("id ASC").Find(&users).Error
	return users, err
}

var _ = log.Debug
