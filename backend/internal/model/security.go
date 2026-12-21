package model

import "time"

// AuditLog 安全审计日志：只追加，数据库触发器禁止 UPDATE / DELETE。
// 记录 root 登录声明（登录人 + 用途）以及所有账号/游客的文件浏览、查看、下载行为。
type AuditLog struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"created_at" gorm:"index"`
	UserID    uint      `json:"user_id" gorm:"index"`
	Username  string    `json:"username" gorm:"index"`
	Role      int       `json:"role"`
	IP        string    `json:"ip" gorm:"index"`
	Action    string    `json:"action" gorm:"index"`
	Detail    string    `json:"detail" gorm:"type:text"`
	Person    string    `json:"person"`
	Purpose   string    `json:"purpose"`
	Result    string    `json:"result"`
	UserAgent string    `json:"user_agent" gorm:"type:text"`
}

// IPBan 被封禁的公网 IP
type IPBan struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	IP        string    `json:"ip" gorm:"uniqueIndex"`
	Reason    string    `json:"reason"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}
