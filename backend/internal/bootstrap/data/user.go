package data

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/OpenListTeam/OpenList/v4/internal/audit"
	"github.com/OpenListTeam/OpenList/v4/internal/conf"

	"github.com/OpenListTeam/OpenList/v4/cmd/flags"
	"github.com/OpenListTeam/OpenList/v4/internal/db"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/OpenListTeam/OpenList/v4/pkg/utils"
	"github.com/OpenListTeam/OpenList/v4/pkg/utils/random"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

func initUser() {
	initAdmin()
	initGuest()
	initRoot()
	audit.Init()
}

// initRoot 创建最高权限 root 账户（管理管理员 / 查看不可删除的审计日志 / 封禁 IP）。
// 账户一经创建不会自动重建或覆盖；初始密码写入 <data>/root_initial_password.txt（仅创建时写一次）。
func initRoot() {
	_, err := db.GetUserByRole(model.ROOT)
	if err == nil {
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		utils.Log.Fatalf("[init user] Failed to get root user: %v", err)
	}
	username := strings.TrimSpace(os.Getenv("OPENLIST_ROOT_USERNAME"))
	if username == "" {
		username = "root"
	}
	password := os.Getenv("OPENLIST_ROOT_PASSWORD")
	if password == "" {
		password = random.String(20)
	}
	salt := random.String(16)
	root := &model.User{
		Username:   username,
		Salt:       salt,
		PwdHash:    model.TwoHashPwd(password, salt),
		Role:       model.ROOT,
		BasePath:   "/",
		Permission: 0x71FF,
		Authn:      "[]",
	}
	if err := op.CreateUser(root); err != nil {
		utils.Log.Fatalf("[init user] Failed to create root user: %v", err)
	}
	_ = os.MkdirAll(conf.DataDir, 0700)
	pwdFile := filepath.Join(conf.DataDir, "root_initial_password.txt")
	_ = os.WriteFile(pwdFile, []byte(fmt.Sprintf("username=%s\npassword=%s\n", username, password)), 0600)
	fmt.Printf("Root account created (username: %s). Initial password saved to %s\n", username, pwdFile)
}

func initAdmin() {
	_, err := op.GetAdmin()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 系统尚未初始化：仅在开发模式或显式配置 OPENLIST_ADMIN_PASSWORD 时
			// 自动创建管理员；否则交由 Web 安装向导（POST /api/public/init/setup）完成。
			adminPassword := "admin"
			envpass := os.Getenv("OPENLIST_ADMIN_PASSWORD")
			if flags.Dev {
				adminPassword = "admin"
			} else if len(envpass) > 0 {
				adminPassword = envpass
			} else {
				// 未初始化：不自动创建管理员，等待 Web 安装向导。
				return
			}
			salt := random.String(16)
			admin := &model.User{
				Username: "admin",
				Salt:     salt,
				PwdHash:  model.TwoHashPwd(adminPassword, salt),
				Role:     model.ADMIN,
				BasePath: "/",
				Authn:    "[]",
				// 0(can see hidden) - 8(webdav read) & 12(can read archives) - 14(can share)
				Permission: 0x71FF,
			}
			if err := op.CreateUser(admin); err != nil {
				panic(err)
			} else {
				// DO NOT output the password to log file. Only output to console.
				// utils.Log.Infof("Successfully created the admin user and the initial password is: %s", adminPassword)
				fmt.Printf("Successfully created the admin user and the initial password is: %s\n", adminPassword)
			}
		} else {
			utils.Log.Fatalf("[init user] Failed to get admin user: %v", err)
		}
	}
}

func initGuest() {
	_, err := op.GetGuest()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			salt := random.String(16)
			guest := &model.User{
				Username:   "guest",
				PwdHash:    model.TwoHashPwd("guest", salt),
				Salt:       salt,
				Role:       model.GUEST,
				BasePath:   "/",
				Permission: 0,
				Disabled:   true,
				Authn:      "[]",
			}
			if err := db.CreateUser(guest); err != nil {
				utils.Log.Fatalf("[init user] Failed to create guest user: %v", err)
			}
		} else {
			utils.Log.Fatalf("[init user] Failed to get guest user: %v", err)
		}
	}
}
