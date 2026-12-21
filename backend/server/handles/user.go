package handles

import (
	"strconv"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/db"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/OpenListTeam/OpenList/v4/server/common"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func ListUsers(c *gin.Context) {
	var req model.PageReq
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	req.Validate()
	log.Debugf("%+v", req)
	actor, _ := c.Request.Context().Value(conf.UserKey).(*model.User)
	if actor != nil && actor.IsRoot() {
		users, total, err := op.GetUsers(req.Page, req.PerPage)
		if err != nil {
			common.ErrorResp(c, err, 500, true)
			return
		}
		common.SuccessResp(c, common.PageResp{Content: users, Total: total})
		return
	}
	// 非 root 管理员看不到、也改不了 root 账户
	all, err := db.GetAllUsers()
	if err != nil {
		common.ErrorResp(c, err, 500, true)
		return
	}
	filtered := make([]model.User, 0, len(all))
	for _, u := range all {
		if u.IsRoot() {
			continue
		}
		u.Password = ""
		u.PwdHash = ""
		u.Salt = ""
		filtered = append(filtered, u)
	}
	total := int64(len(filtered))
	start := (req.Page - 1) * req.PerPage
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + req.PerPage
	if end > len(filtered) {
		end = len(filtered)
	}
	common.SuccessResp(c, common.PageResp{Content: filtered[start:end], Total: total})
}

func CreateUser(c *gin.Context) {
	var req model.User
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	if req.IsAdmin() || req.IsGuest() {
		common.ErrorStrResp(c, "admin or guest user can not be created", 400, true)
		return
	}
	req.SetPassword(req.Password)
	req.Password = ""
	req.Authn = "[]"
	if err := op.CreateUser(&req); err != nil {
		common.ErrorResp(c, err, 500, true)
	} else {
		common.SuccessResp(c)
	}
}

func UpdateUser(c *gin.Context) {
	var req model.User
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	user, err := op.GetUserById(req.ID)
	if err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	actor, _ := c.Request.Context().Value(conf.UserKey).(*model.User)
	if user.IsRoot() || (user.IsAdmin() && (actor == nil || !actor.IsRoot())) {
		common.ErrorStrResp(c, "没有权限修改该账户", 403)
		return
	}
	if user.Role != req.Role {
		common.ErrorStrResp(c, "role can not be changed", 400)
		return
	}
	if req.Password == "" {
		req.PwdHash = user.PwdHash
		req.Salt = user.Salt
	} else {
		req.SetPassword(req.Password)
		req.Password = ""
	}
	if req.OtpSecret == "" {
		req.OtpSecret = user.OtpSecret
	}
	if req.Disabled && req.IsAdmin() && (actor == nil || !actor.IsRoot()) {
		common.ErrorStrResp(c, "admin user can not be disabled", 400)
		return
	}
	if err := op.UpdateUser(&req); err != nil {
		common.ErrorResp(c, err, 500)
	} else {
		common.SuccessResp(c)
	}
}

func DeleteUser(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	actor, _ := c.Request.Context().Value(conf.UserKey).(*model.User)
	target, err := op.GetUserById(uint(id))
	if err != nil {
		common.ErrorStrResp(c, "账户不存在", 404)
		return
	}
	if target.IsRoot() || (target.IsAdmin() && (actor == nil || !actor.IsRoot())) {
		common.ErrorStrResp(c, "没有权限删除该账户", 403)
		return
	}
	if target.IsAdmin() {
		err = op.RootDeleteUserById(uint(id))
	} else {
		err = op.DeleteUserById(uint(id))
	}
	if err != nil {
		common.ErrorResp(c, err, 500)
	} else {
		common.SuccessResp(c)
	}
}

func GetUser(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	user, err := op.GetUserById(uint(id))
	if err != nil {
		common.ErrorResp(c, err, 500, true)
		return
	}
	actor, _ := c.Request.Context().Value(conf.UserKey).(*model.User)
	if user.IsRoot() && (actor == nil || !actor.IsRoot()) {
		common.ErrorStrResp(c, "没有权限查看该账户", 403)
		return
	}
	common.SuccessResp(c, user)
}

func Cancel2FAById(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	actor, _ := c.Request.Context().Value(conf.UserKey).(*model.User)
	if target, err := op.GetUserById(uint(id)); err == nil {
		if target.IsRoot() || (target.IsAdmin() && (actor == nil || !actor.IsRoot())) {
			common.ErrorStrResp(c, "没有权限操作该账户", 403)
			return
		}
	}
	if err := op.Cancel2FAById(uint(id)); err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	common.SuccessResp(c)
}

func DelUserCache(c *gin.Context) {
	username := c.Query("username")
	err := op.DelUserCache(username)
	if err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	common.SuccessResp(c)
}
