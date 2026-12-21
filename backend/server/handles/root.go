package handles

import (
	"bytes"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jdeng/goheif"
	"golang.org/x/image/bmp"

	"github.com/OpenListTeam/OpenList/v4/internal/audit"
	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/db"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/OpenListTeam/OpenList/v4/server/common"
	"github.com/gin-gonic/gin"
)

const (
	maxAvatarBytes = 10 << 20 // 10MB
	avatarDirName  = "avatars"
)

// 头像允许保存的扩展名（BMP / HEIC 会转成 JPG，AVIF 浏览器可直接显示）
var avatarExts = []string{"jpg", "png", "webp", "gif", "avif"}

func reservedUsername(name string) bool {
	switch strings.ToLower(name) {
	case "guest", "admin", "root":
		return true
	}
	return false
}

func currentUser(c *gin.Context) *model.User {
	v, _ := c.Request.Context().Value(conf.UserKey).(*model.User)
	return v
}

// detectAvatarExt 识别头像格式（按文件内容魔数，文件名扩展名兜底）。
func detectAvatarExt(data []byte, filename string) string {
	ct := http.DetectContentType(data)
	switch ct {
	case "image/jpeg":
		return "jpg"
	case "image/png":
		return "png"
	case "image/gif":
		return "gif"
	case "image/webp":
		return "webp"
	case "image/bmp":
		return "bmp"
	}
	if len(data) >= 12 && string(data[4:8]) == "ftyp" {
		brand := strings.ToLower(string(data[8:12]))
		switch {
		case strings.HasPrefix(brand, "avif"), strings.HasPrefix(brand, "avis"):
			return "avif"
		case strings.HasPrefix(brand, "heic"), strings.HasPrefix(brand, "heix"),
			strings.HasPrefix(brand, "hevc"), strings.HasPrefix(brand, "hevx"),
			strings.HasPrefix(brand, "heim"), strings.HasPrefix(brand, "heis"),
			strings.HasPrefix(brand, "hevm"), strings.HasPrefix(brand, "hevs"),
			brand == "mif1", brand == "msf1":
			return "heic"
		}
	}
	switch strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), ".")) {
	case "heic", "heif":
		return "heic"
	case "avif":
		return "avif"
	case "bmp":
		return "bmp"
	}
	return ""
}

// normalizeAvatar 把上传的头像规整成浏览器能显示的格式：
// JPG / PNG / WebP / GIF / AVIF 原样保留，BMP 和 HEIC / HEIF 转成 JPG。
func normalizeAvatar(data []byte, filename string) ([]byte, string, bool) {
	ext := detectAvatarExt(data, filename)
	switch ext {
	case "jpg", "png", "webp", "gif", "avif":
		return data, ext, true
	case "bmp":
		img, err := bmp.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, "", false
		}
		return encodeAvatarJPEG(img)
	case "heic":
		img, err := goheif.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, "", false
		}
		return encodeAvatarJPEG(img)
	}
	return nil, "", false
}

func encodeAvatarJPEG(img image.Image) ([]byte, string, bool) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		return nil, "", false
	}
	return buf.Bytes(), "jpg", true
}

// saveAvatarData 保存头像并更新用户的头像版本号。
func saveAvatarData(user *model.User, data []byte, filename string) (string, error) {
	data, ext, ok := normalizeAvatar(data, filename)
	if !ok {
		return "", errInvalidAvatar
	}
	dir := filepath.Join(conf.DataDir, avatarDirName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	// 清理旧头像文件
	for _, e := range append(append([]string{}, avatarExts...), "bmp") {
		_ = os.Remove(filepath.Join(dir, strconv.FormatUint(uint64(user.ID), 10)+"."+e))
	}
	target := filepath.Join(dir, strconv.FormatUint(uint64(user.ID), 10)+"."+ext)
	if err := os.WriteFile(target, data, 0644); err != nil {
		return "", err
	}
	version := strconv.FormatInt(time.Now().UnixNano(), 10)
	user.Avatar = version
	if err := op.UpdateUser(user); err != nil {
		return "", err
	}
	return version, nil
}

type simpleError string

func (e simpleError) Error() string { return string(e) }

const errInvalidAvatar = simpleError("仅支持 10MB 以内的 JPG / PNG / WebP / GIF / BMP / AVIF / HEIC 图片")

func readAvatarFromForm(c *gin.Context) ([]byte, string, error) {
	fh, err := c.FormFile("file")
	if err != nil {
		return nil, "", simpleError("请选择头像图片")
	}
	if fh.Size > maxAvatarBytes {
		return nil, "", errInvalidAvatar
	}
	f, err := fh.Open()
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxAvatarBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > maxAvatarBytes {
		return nil, "", errInvalidAvatar
	}
	return data, fh.Filename, nil
}

// UploadMyAvatar 当前登录用户上传/更换自己的头像。
func UploadMyAvatar(c *gin.Context) {
	user := currentUser(c)
	if user == nil || user.IsGuest() {
		common.ErrorStrResp(c, "游客不能设置头像", 403)
		return
	}
	data, filename, err := readAvatarFromForm(c)
	if err != nil {
		common.ErrorStrResp(c, err.Error(), 400)
		return
	}
	version, err := saveAvatarData(user, data, filename)
	if err != nil {
		common.ErrorStrResp(c, err.Error(), 400)
		return
	}
	common.SuccessResp(c, gin.H{"avatar": version})
}

// GetAvatar 读取指定用户头像（不需要登录，方便 <img> 直接加载）。
func GetAvatar(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Status(404)
		return
	}
	dir := filepath.Join(conf.DataDir, avatarDirName)
	for _, ext := range avatarExts {
		p := filepath.Join(dir, strconv.FormatUint(id, 10)+"."+ext)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			c.Header("Cache-Control", "no-cache")
			if ext == "avif" {
				c.Header("Content-Type", "image/avif")
			}
			c.File(p)
			return
		}
	}
	c.Status(404)
}

type updateProfileReq struct {
	Username    string `json:"username"`
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// UpdateMyProfile 个人主页：只允许改头像（另有接口）、用户名、密码。
func UpdateMyProfile(c *gin.Context) {
	user := currentUser(c)
	if user == nil || user.IsGuest() {
		common.ErrorStrResp(c, "游客不能修改个人资料", 403)
		return
	}
	var req updateProfileReq
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	newName := strings.TrimSpace(req.Username)
	needRelogin := false
	if newName != "" && newName != user.Username {
		if user.IsRoot() {
			common.ErrorStrResp(c, "root 账户的用户名不可修改", 400)
			return
		}
		if !registerUsernameRe.MatchString(newName) {
			common.ErrorStrResp(c, "用户名需为 3-32 位字母、数字或下划线", 400)
			return
		}
		if reservedUsername(newName) {
			common.ErrorStrResp(c, "该用户名不可用", 400)
			return
		}
		if exist, err := op.GetUserByName(newName); err == nil && exist.ID != user.ID {
			common.ErrorStrResp(c, "用户名已存在", 409)
			return
		}
		user.Username = newName
		needRelogin = true
	}
	if req.NewPassword != "" {
		if len(req.NewPassword) < 6 || len(req.NewPassword) > 64 {
			common.ErrorStrResp(c, "新密码长度需为 6-64 位", 400)
			return
		}
		if req.OldPassword == "" {
			common.ErrorStrResp(c, "请输入原密码", 400)
			return
		}
		if err := user.ValidateRawPassword(req.OldPassword); err != nil {
			common.ErrorStrResp(c, "原密码不正确", 400)
			return
		}
		user.SetPassword(req.NewPassword)
		needRelogin = true
	}
	if err := op.UpdateUser(user); err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	if needRelogin {
		// 改名或改密后旧 token 失效，清掉免密 Cookie，前端跳回登录页
		common.ClearAuthCookie(c)
	}
	common.SuccessResp(c, gin.H{
		"username": user.Username,
		"avatar":   user.Avatar,
		"role":     user.Role,
		"relogin":  needRelogin,
	})
}

// ---------- root 专用接口 ----------

func RootListUsers(c *gin.Context) {
	users, err := db.GetAllUsers()
	if err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	common.SuccessResp(c, users)
}

type rootCreateUserReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func RootCreateUser(c *gin.Context) {
	actor := currentUser(c)
	var req rootCreateUserReq
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	name := strings.TrimSpace(req.Username)
	if !registerUsernameRe.MatchString(name) {
		common.ErrorStrResp(c, "用户名需为 3-32 位字母、数字或下划线", 400)
		return
	}
	if reservedUsername(name) {
		common.ErrorStrResp(c, "该用户名不可用", 400)
		return
	}
	if len(req.Password) < 6 || len(req.Password) > 64 {
		common.ErrorStrResp(c, "密码长度需为 6-64 位", 400)
		return
	}
	if _, err := op.GetUserByName(name); err == nil {
		common.ErrorStrResp(c, "用户名已存在", 409)
		return
	}
	u := &model.User{
		Username:   name,
		Role:       model.ADMIN,
		BasePath:   "/",
		Permission: 0x71FF,
		Authn:      "[]",
	}
	u.SetPassword(req.Password)
	u.Password = ""
	if err := op.CreateUser(u); err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	audit.LogManage(actor, c, "创建管理员账户 "+name)
	common.SuccessResp(c)
}

type rootUpdateUserReq struct {
	ID       uint   `json:"id" binding:"required"`
	Username string `json:"username"`
	Password string `json:"password"`
	Disabled *bool  `json:"disabled"`
}

func RootUpdateUser(c *gin.Context) {
	actor := currentUser(c)
	var req rootUpdateUserReq
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	target, err := op.GetUserById(req.ID)
	if err != nil {
		common.ErrorStrResp(c, "账户不存在", 404)
		return
	}
	if target.IsRoot() {
		common.ErrorStrResp(c, "root 账户不可在此修改", 403)
		return
	}
	if target.IsGuest() {
		common.ErrorStrResp(c, "游客账户不可在此修改", 403)
		return
	}
	name := strings.TrimSpace(req.Username)
	if name != "" && name != target.Username {
		if !registerUsernameRe.MatchString(name) || reservedUsername(name) {
			common.ErrorStrResp(c, "用户名需为 3-32 位字母、数字或下划线，且不能为保留名", 400)
			return
		}
		if exist, err := op.GetUserByName(name); err == nil && exist.ID != target.ID {
			common.ErrorStrResp(c, "用户名已存在", 409)
			return
		}
		target.Username = name
	}
	if req.Password != "" {
		if len(req.Password) < 6 || len(req.Password) > 64 {
			common.ErrorStrResp(c, "密码长度需为 6-64 位", 400)
			return
		}
		target.SetPassword(req.Password)
		target.Password = ""
	}
	if req.Disabled != nil {
		target.Disabled = *req.Disabled
	}
	target.Password = ""
	if err := op.UpdateUser(target); err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	audit.LogManage(actor, c, "修改账户 "+target.Username)
	common.SuccessResp(c)
}

func RootDeleteUser(c *gin.Context) {
	actor := currentUser(c)
	var req struct {
		ID uint `json:"id" binding:"required"`
	}
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	target, err := op.GetUserById(req.ID)
	if err != nil {
		common.ErrorStrResp(c, "账户不存在", 404)
		return
	}
	if target.IsRoot() {
		common.ErrorStrResp(c, "root 账户不可删除", 403)
		return
	}
	if target.IsGuest() {
		common.ErrorStrResp(c, "游客账户不可删除", 403)
		return
	}
	if err := op.RootDeleteUserById(req.ID); err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	audit.LogManage(actor, c, "删除账户 "+target.Username)
	common.SuccessResp(c)
}

func RootUploadAvatar(c *gin.Context) {
	actor := currentUser(c)
	id, err := strconv.ParseUint(c.PostForm("user_id"), 10, 64)
	if err != nil {
		common.ErrorStrResp(c, "缺少用户 ID", 400)
		return
	}
	target, err := op.GetUserById(uint(id))
	if err != nil {
		common.ErrorStrResp(c, "账户不存在", 404)
		return
	}
	data, filename, err := readAvatarFromForm(c)
	if err != nil {
		common.ErrorStrResp(c, err.Error(), 400)
		return
	}
	version, err := saveAvatarData(target, data, filename)
	if err != nil {
		common.ErrorStrResp(c, err.Error(), 400)
		return
	}
	audit.LogManage(actor, c, "更换账户头像 "+target.Username)
	common.SuccessResp(c, gin.H{"avatar": version})
}

// RootListAudit 查询审计日志（只读，没有任何修改或删除日志的接口）。
func RootListAudit(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	perPage, _ := strconv.Atoi(c.Query("per_page"))
	logs, total, err := audit.List(db.AuditFilter{
		Category: c.Query("category"),
		Username: strings.TrimSpace(c.Query("username")),
		IP:       strings.TrimSpace(c.Query("ip")),
		Keyword:  strings.TrimSpace(c.Query("keyword")),
		Page:     page,
		PerPage:  perPage,
	})
	if err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	common.SuccessResp(c, common.PageResp{Content: logs, Total: total})
}

func RootListBans(c *gin.Context) {
	common.SuccessResp(c, audit.Bans())
}

func RootAddBan(c *gin.Context) {
	actor := currentUser(c)
	var req struct {
		IP     string `json:"ip"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	ban, err := audit.AddBan(req.IP, req.Reason, actor.Username)
	if err != nil {
		common.ErrorStrResp(c, err.Error(), 400)
		return
	}
	audit.LogManage(actor, c, "封禁 IP "+ban.IP+" 原因："+ban.Reason)
	common.SuccessResp(c, ban)
}

func RootDeleteBan(c *gin.Context) {
	actor := currentUser(c)
	var req struct {
		ID uint `json:"id" binding:"required"`
	}
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	if err := audit.RemoveBan(req.ID); err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	audit.LogManage(actor, c, "解除 IP 封禁 #"+strconv.FormatUint(uint64(req.ID), 10))
	common.SuccessResp(c)
}
