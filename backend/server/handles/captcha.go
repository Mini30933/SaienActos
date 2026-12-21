package handles

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"math/big"
	mathrand "math/rand"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/OpenListTeam/OpenList/v4/server/common"
	"github.com/gin-gonic/gin"
)

const (
	captchaTTL      = 5 * time.Minute
	captchaLength   = 4
	captchaAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
)

type captchaItem struct {
	code      string
	expiresAt time.Time
}

var (
	captchaMu    sync.Mutex
	captchaStore = map[string]captchaItem{}
	regRateMu    sync.Mutex
	regRateStore = map[string][]time.Time{}
)

// 5x7 点阵字体，保证不依赖外部字体文件，任何环境都能生成验证码图片
var captchaFont = map[rune][7]string{
	'2': {"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	'3': {"11110", "00001", "00001", "01110", "00001", "00001", "11110"},
	'4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	'5': {"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
	'6': {"00110", "01000", "10000", "11110", "10001", "10001", "01110"},
	'7': {"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	'8': {"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	'9': {"01110", "10001", "10001", "01111", "00001", "00010", "01100"},
	'A': {"01110", "10001", "10001", "11111", "10001", "10001", "10001"},
	'B': {"11110", "10001", "10001", "11110", "10001", "10001", "11110"},
	'C': {"01110", "10001", "10000", "10000", "10000", "10001", "01110"},
	'D': {"11100", "10010", "10001", "10001", "10001", "10010", "11100"},
	'E': {"11111", "10000", "10000", "11110", "10000", "10000", "11111"},
	'F': {"11111", "10000", "10000", "11110", "10000", "10000", "10000"},
	'G': {"01110", "10001", "10000", "10111", "10001", "10001", "01111"},
	'H': {"10001", "10001", "10001", "11111", "10001", "10001", "10001"},
	'J': {"00111", "00010", "00010", "00010", "00010", "10010", "01100"},
	'K': {"10001", "10010", "10100", "11000", "10100", "10010", "10001"},
	'L': {"10000", "10000", "10000", "10000", "10000", "10000", "11111"},
	'M': {"10001", "11011", "10101", "10101", "10001", "10001", "10001"},
	'N': {"10001", "11001", "10101", "10011", "10001", "10001", "10001"},
	'P': {"11110", "10001", "10001", "11110", "10000", "10000", "10000"},
	'Q': {"01110", "10001", "10001", "10001", "10101", "10010", "01101"},
	'R': {"11110", "10001", "10001", "11110", "10100", "10010", "10001"},
	'S': {"01111", "10000", "10000", "01110", "00001", "00001", "11110"},
	'T': {"11111", "00100", "00100", "00100", "00100", "00100", "00100"},
	'U': {"10001", "10001", "10001", "10001", "10001", "10001", "01110"},
	'V': {"10001", "10001", "10001", "10001", "10001", "01010", "00100"},
	'W': {"10001", "10001", "10001", "10101", "10101", "11011", "10001"},
	'X': {"10001", "10001", "01010", "00100", "01010", "10001", "10001"},
	'Y': {"10001", "10001", "01010", "00100", "00100", "00100", "00100"},
	'Z': {"11111", "00001", "00010", "00100", "01000", "10000", "11111"},
}

func randInt(max int) int {
	if max <= 0 {
		return 0
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return mathrand.Intn(max)
	}
	return int(n.Int64())
}

func newCaptchaID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func newCaptchaCode() string {
	var sb strings.Builder
	for i := 0; i < captchaLength; i++ {
		sb.WriteByte(captchaAlphabet[randInt(len(captchaAlphabet))])
	}
	return sb.String()
}

func renderCaptchaPNG(code string) ([]byte, error) {
	const (
		w      = 156
		h      = 56
		scale  = 4
		glyphW = 5 * scale
	)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := color.RGBA{238, 245, 255, 255}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, bg)
		}
	}
	// 浅色噪点（先铺底，不遮字）
	for i := 0; i < 130; i++ {
		x, y := randInt(w), randInt(h)
		c := color.RGBA{uint8(170 + randInt(70)), uint8(185 + randInt(55)), uint8(215 + randInt(35)), 255}
		img.SetRGBA(x, y, c)
	}
	// 干扰线（画在字符下面，字符保持清晰）
	for i := 0; i < 4; i++ {
		x1, y1 := randInt(w), randInt(h)
		x2, y2 := randInt(w), randInt(h)
		c := color.RGBA{uint8(150 + randInt(60)), uint8(175 + randInt(50)), uint8(220 + randInt(30)), 255}
		dx, dy := x2-x1, y2-y1
		steps := abs(dx)
		if abs(dy) > steps {
			steps = abs(dy)
		}
		if steps == 0 {
			continue
		}
		for st := 0; st <= steps; st++ {
			x := x1 + dx*st/steps
			y := y1 + dy*st/steps
			if x >= 0 && x < w && y >= 0 && y < h {
				img.SetRGBA(x, y, c)
			}
		}
	}
	// 字符（深色，清晰大号）
	palette := []color.RGBA{
		{20, 45, 130, 255}, {25, 60, 160, 255}, {30, 64, 175, 255},
		{10, 95, 90, 255}, {95, 35, 170, 255}, {150, 20, 70, 255},
		{140, 65, 0, 255},
	}
	padX := 12
	step := (w - padX*2 - glyphW) / (captchaLength - 1)
	for i, ch := range code {
		glyph, ok := captchaFont[ch]
		if !ok {
			continue
		}
		col := palette[randInt(len(palette))]
		baseX := padX + i*step + randInt(3) - 1
		baseY := 12 + randInt(5) - 2
		slant := randInt(3) - 1
		for row := 0; row < 7; row++ {
			for col2 := 0; col2 < 5; col2++ {
				if glyph[row][col2] != '1' {
					continue
				}
				ox := baseX + col2*scale + row*slant
				oy := baseY + row*scale
				for dy := 0; dy < scale-1; dy++ {
					for dx := 0; dx < scale; dx++ {
						x, y := ox+dx, oy+dy
						if x >= 1 && x < w-1 && y >= 1 && y < h-1 {
							img.SetRGBA(x, y, col)
						}
					}
				}
			}
		}
	}
	// 少量细点提高干扰
	for i := 0; i < 30; i++ {
		x, y := randInt(w), randInt(h)
		c := color.RGBA{uint8(120 + randInt(70)), uint8(140 + randInt(60)), uint8(190 + randInt(40)), 255}
		img.SetRGBA(x, y, c)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func issueCaptcha() (string, string, error) {
	code := newCaptchaCode()
	id := newCaptchaID()
	now := time.Now()
	captchaMu.Lock()
	for k, v := range captchaStore {
		if now.After(v.expiresAt) {
			delete(captchaStore, k)
		}
	}
	if len(captchaStore) > 20000 {
		captchaStore = map[string]captchaItem{}
	}
	captchaStore[id] = captchaItem{code: code, expiresAt: now.Add(captchaTTL)}
	captchaMu.Unlock()
	pngData, err := renderCaptchaPNG(code)
	if err != nil {
		return "", "", err
	}
	return id, "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngData), nil
}

// verifyCaptcha 校验并消耗一次性验证码（无论对错都立即作废，防止暴力重试）
func verifyCaptcha(id, code string) bool {
	id = strings.TrimSpace(id)
	code = strings.ToUpper(strings.TrimSpace(code))
	if id == "" || code == "" {
		return false
	}
	captchaMu.Lock()
	item, ok := captchaStore[id]
	if ok {
		delete(captchaStore, id)
	}
	captchaMu.Unlock()
	if !ok || time.Now().After(item.expiresAt) {
		return false
	}
	return code == item.code
}

func checkCaptchaOrResp(c *gin.Context, id, code string) bool {
	if verifyCaptcha(id, code) {
		return true
	}
	common.ErrorStrResp(c, "captcha is invalid or expired", 400)
	return false
}

func GetCaptcha(c *gin.Context) {
	id, img, err := issueCaptcha()
	if err != nil {
		common.ErrorResp(c, err, 500, true)
		return
	}
	common.SuccessResp(c, gin.H{
		"captcha_id": id,
		"image":      img,
	})
}

type captchaReq struct {
	CaptchaID   string `json:"captcha_id"`
	CaptchaCode string `json:"captcha_code"`
	Remember    bool   `json:"remember"`
}

type registerReq struct {
	Username    string `json:"username" binding:"required"`
	Password    string `json:"password" binding:"required"`
	CaptchaID   string `json:"captcha_id"`
	CaptchaCode string `json:"captcha_code"`
}

var registerUsernameRe = regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`)

func allowRegisterRate(c *gin.Context) bool {
	ip := c.ClientIP()
	now := time.Now()
	regRateMu.Lock()
	defer regRateMu.Unlock()
	ts := regRateStore[ip]
	kept := ts[:0]
	for _, t := range ts {
		if now.Sub(t) < time.Hour {
			kept = append(kept, t)
		}
	}
	if len(kept) >= 5 {
		regRateStore[ip] = kept
		return false
	}
	kept = append(kept, now)
	regRateStore[ip] = kept
	return true
}

// GuestLogin 游客访问：必须先通过人机验证，再签发游客 token
func GuestLogin(c *gin.Context) {
	var req captchaReq
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	if !checkCaptchaOrResp(c, req.CaptchaID, req.CaptchaCode) {
		return
	}
	guest, err := op.GetGuest()
	if err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	if guest.Disabled {
		common.ErrorStrResp(c, "游客访问未开启", 403)
		return
	}
	token, err := common.GenerateToken(guest)
	if err != nil {
		common.ErrorResp(c, err, 500, true)
		return
	}
	common.SetAuthCookie(c, token, false)
	common.SuccessResp(c, gin.H{"token": token})
}

// Register 注册普通用户：必须通过人机验证，注册成功直接返回登录 token
func Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}
	if !checkCaptchaOrResp(c, req.CaptchaID, req.CaptchaCode) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if !registerUsernameRe.MatchString(req.Username) {
		common.ErrorStrResp(c, "用户名需为 3-32 位字母、数字或下划线", 400)
		return
	}
	if len(req.Password) < 6 || len(req.Password) > 64 {
		common.ErrorStrResp(c, "密码长度需为 6-64 位", 400)
		return
	}
	lower := strings.ToLower(req.Username)
	if lower == "guest" || lower == "admin" || lower == "root" {
		common.ErrorStrResp(c, "该用户名不可用", 400)
		return
	}
	if _, err := op.GetUserByName(req.Username); err == nil {
		common.ErrorStrResp(c, "用户名已存在", 409)
		return
	}
	if !allowRegisterRate(c) {
		common.ErrorStrResp(c, "注册过于频繁，请稍后再试", 429)
		return
	}
	user := &model.User{
		Username: req.Username,
		Role:     model.GENERAL,
		BasePath: "/",
		// 普通注册用户：只读权限（可读归档 + WebDAV 只读），不可上传/删除/改设置
		Permission: (1 << 8) | (1 << 12),
		Authn:      "[]",
	}
	user.SetPassword(req.Password)
	user.Password = ""
	if err := op.CreateUser(user); err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	created, err := op.GetUserByName(req.Username)
	if err != nil {
		common.ErrorResp(c, err, 500)
		return
	}
	token, err := common.GenerateToken(created)
	if err != nil {
		common.ErrorResp(c, err, 500, true)
		return
	}
	common.SetAuthCookie(c, token, false)
	common.SuccessResp(c, gin.H{"token": token})
}