package ui

import (
	"strings"
	"sync"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"mfa_reader/internal/model"
)

// codeRequest 描述生成一个验证码所需的全部参数。
// 字段均为可比较类型，因此可直接作为缓存键。
type codeRequest struct {
	secret    string
	digits    int
	period    int
	algorithm string
}

// requestFor 从账号提取生成参数，密钥取标准化后的值。
func requestFor(acc model.MFAAccount) codeRequest {
	return codeRequest{
		secret:    acc.NormalizeSecret(),
		digits:    acc.EffectiveDigits(),
		period:    acc.EffectivePeriod(),
		algorithm: acc.EffectiveAlgorithm(),
	}
}

// periodOf 返回 now 所属的周期序号；周期长度按账号各自的设置换算，切换即需重新出码。
func periodOf(now time.Time, period int) int64 {
	return now.Unix() / int64(normalizePeriod(period))
}

// remainingSeconds 返回当前周期剩余秒数（1~period）。
func remainingSeconds(now time.Time, period int) int {
	p := int64(normalizePeriod(period))
	return int(p - now.Unix()%p)
}

// soonExpireSeconds 是复制时改用下一周期验证码的阈值。
// 剩余时间短于这个值时，当前码往往在粘贴前就失效。
const soonExpireSeconds = 5

// shouldCopyUpcoming 判断点击复制时是否改用下一周期的验证码。
// 周期本身不长于阈值时仍复制当前码，否则界面上永远不会复制正在显示的码。
func shouldCopyUpcoming(remain, period int) bool {
	p := normalizePeriod(period)
	return p > soonExpireSeconds && remain > 0 && remain <= soonExpireSeconds
}

// progressRatio 将剩余秒数换算为进度条比例（0~1）。
func progressRatio(remain, period int) float64 {
	return float64(remain) / float64(normalizePeriod(period))
}

func normalizePeriod(period int) int {
	if period <= 0 {
		return model.DefaultPeriod
	}
	return period
}

// formatTOTPCode 按位数分组显示验证码：6 位为 "XXX XXX"，8 位为 "XXXX XXXX"，
// 其他长度保持原样；生成失败返回 "Error"。
func formatTOTPCode(code string, digits int, err error) string {
	if err != nil {
		return "Error"
	}
	switch {
	case digits == 6 && len(code) == 6:
		return code[:3] + " " + code[3:]
	case digits == 8 && len(code) == 8:
		return code[:4] + " " + code[4:]
	}
	return code
}

// codeGen 按「参数 + 周期序号」缓存生成的验证码：同一周期内重复渲染不再重复计算 HMAC。
// 列表展示和点击复制共用同一份缓存。
type codeGen struct {
	mu    sync.Mutex
	cache map[codeRequest]codeEntry
}

type codeEntry struct {
	index int64
	text  string
}

// 缓存上限，防止长期运行/频繁增删导致内存无限增长。
const codeCacheLimit = 512

func newCodeGen() *codeGen {
	return &codeGen{cache: make(map[codeRequest]codeEntry)}
}

func (g *codeGen) reset() {
	g.mu.Lock()
	defer g.mu.Unlock()
	clear(g.cache)
}

// Text 返回 req 在 now 所属周期内的格式化验证码。
func (g *codeGen) Text(req codeRequest, now time.Time) string {
	index := periodOf(now, req.period)

	g.mu.Lock()
	defer g.mu.Unlock()

	e, ok := g.cache[req]
	if ok && e.index == index {
		return e.text
	}
	code, err := totp.GenerateCodeCustom(req.secret, now, totp.ValidateOpts{
		Period:    uint(normalizePeriod(req.period)),
		Digits:    otp.Digits(req.digits),
		Algorithm: algorithmOf(req.algorithm),
	})
	text := formatTOTPCode(code, req.digits, err)
	if !ok && len(g.cache) >= codeCacheLimit {
		g.evictLocked(now)
	}
	g.cache[req] = codeEntry{index: index, text: text}
	return text
}

// 不同刷新周期的序号不能直接比较。优先回收已过期的码，仍满时只腾出一个位置。
func (g *codeGen) evictLocked(now time.Time) {
	for req, entry := range g.cache {
		if entry.index < periodOf(now, req.period) {
			delete(g.cache, req)
		}
	}
	if len(g.cache) >= codeCacheLimit {
		for req := range g.cache {
			delete(g.cache, req)
			break
		}
	}
}

// algorithmOf 把数据文件中的算法名换算为库的枚举，未知取值回落到 SHA1。
func algorithmOf(name string) otp.Algorithm {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "SHA256":
		return otp.AlgorithmSHA256
	case "SHA512":
		return otp.AlgorithmSHA512
	default:
		return otp.AlgorithmSHA1
	}
}
