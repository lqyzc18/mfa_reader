package ui

import (
	"encoding/base32"
	"fmt"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fyneTheme "fyne.io/fyne/v2/theme"

	"mfa_reader/internal/model"
	"mfa_reader/internal/theme"
)

func listAccounts(n int) []model.MFAAccount {
	accounts := make([]model.MFAAccount, n)
	for i := range accounts {
		accounts[i] = model.MFAAccount{
			AccountName: fmt.Sprintf("Example %04d", i),
			Secret:      base32.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%010d", i))),
		}
	}
	return accounts
}

func testAccountList(t testing.TB, accounts []model.MFAAccount) *accountList {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)
	app.Settings().SetTheme(fyneTheme.DefaultTheme())
	window := app.NewWindow("test")
	t.Cleanup(window.Close)
	l := newAccountList(&appContext{app: app, window: window, gate: newRefreshGate(), showToast: func(string) {}})
	l.ctx.resumeList = l.layoutRows
	l.reload(accounts, "")
	window.SetContent(l.view)
	window.Resize(fyne.NewSize(400, 550))
	window.Show()
	return l
}

func TestWindowResumeUpdatesCardsBeforeShow(t *testing.T) {
	l := testAccountList(t, listAccounts(10))
	card := l.visible[0]
	l.ctx.hideWindow()
	card.lastIndex = -1
	l.layoutRows()
	if card.lastIndex != -1 {
		t.Fatal("窗口隐藏时布局事件不应更新卡片")
	}
	l.ctx.showWindow()
	if card.lastIndex == -1 || l.ctx.gate.hidden.Load() || len(l.ctx.gate.wake) == 0 {
		t.Fatal("重新显示时应立即更新可见卡片并唤醒定时器")
	}
}

func TestAccountListVisibleRows(t *testing.T) {
	accounts := listAccounts(1000)
	l := testAccountList(t, accounts)
	initial := len(l.visible)
	if initial == 0 || initial > 8 || len(l.gen.cache) != initial {
		t.Fatalf("首屏展示 %d 张卡片，出码 %d 个账号", initial, len(l.gen.cache))
	}
	if l.visible[0].account != accounts[0] {
		t.Fatal("首屏未展示第一个账号")
	}
	l.scroll.ScrollToBottom()
	last := l.visible[len(l.visible)-1]
	if last.account != accounts[len(accounts)-1] || len(l.pool) > initial+1 {
		t.Fatalf("滚动到底部后末项为 %q，共创建了 %d 张卡片", last.title.Text, len(l.pool))
	}
	offset := l.scroll.Offset.Y
	accounts[len(accounts)-1].AccountName = "尾行"
	l.reload(accounts, "")
	if l.scroll.Offset.Y != offset || l.visible[len(l.visible)-1].title.Text != "尾行" {
		t.Fatal("编辑后应保持滚动位置并更新末行")
	}

	l.ctx.window.Resize(fyne.NewSize(550, 1050))
	if len(l.visible) <= initial || l.visible[len(l.visible)-1].account.AccountName != "尾行" {
		t.Fatal("窗口放大后未补齐可见行")
	}
	l.reload(accounts[:2], "")
	if l.scroll.Offset.Y != 0 || len(l.visible) != 2 || l.visible[0].account != accounts[0] {
		t.Fatal("账号变少后应自动修正滚动位置")
	}
}

func TestAccountListSearchAndReuse(t *testing.T) {
	accounts := listAccounts(100)
	acc := &accounts[93]
	acc.AccountName = "支付平台 Admin"
	acc.Pinned, acc.Period, acc.Digits, acc.Algorithm = true, 60, 8, "SHA256"
	l := testAccountList(t, accounts)
	l.scroll.ScrollToBottom()
	l.render("  平台 aDmin  ")
	if l.scroll.Offset.Y != 0 || len(l.visible) != 1 || l.empty.Visible() {
		t.Fatal("搜索结果应从顶部显示唯一匹配项")
	}
	now := time.Unix(55, 0)
	l.tick(now)
	card := l.visible[0]
	want := newCodeGen().Text(requestFor(*acc), now)
	if card.title.Text != "★ 支付平台 Admin" || card.codeLabel.Text != want ||
		card.copyHint.Text != "点击验证码复制 · SHA256 / 60s / 8位" ||
		card.remainLabel.Text != "5s" || card.remainLabel.Color != theme.AlertRed {
		t.Fatal("复用卡片后账号名、验证码、参数或倒计时未同步更新")
	}
	menu := l.ctx.accountMenu(card.account)
	l.render("  ")
	l.tick(now)
	if card != l.visible[0] || card.account != accounts[0] ||
		card.codeLabel.Text != newCodeGen().Text(requestFor(accounts[0]), now) ||
		card.copyHint.Text != "点击验证码复制" || card.title.Text != accounts[0].AccountName {
		t.Fatal("清空搜索后卡片残留了之前账号的信息")
	}
	if menu.Items[0].Label != "取消置顶" || l.ctx.accountMenu(card.account).Items[0].Label != "置顶" {
		t.Fatal("菜单状态未对应打开时的账号")
	}

	l.render("missing")
	if len(l.visible) != 0 || !l.empty.Visible() || l.empty.Text != "没有匹配的账号" {
		t.Fatal("无匹配时应清空卡片并显示提示")
	}
	l.tick(now.Add(20 * time.Second))
	if card.remain != 5 {
		t.Fatal("不可见的卡片不应继续刷新")
	}
	l.reload(nil, "")
	if len(l.visible) != 0 || !l.empty.Visible() || !strings.Contains(l.empty.Text, "暂无账号") {
		t.Fatal("账号列表为空时应显示添加提示")
	}
	if len(l.gen.cache) != 0 || card.req.secret != "" || card.account.Secret != "" {
		t.Fatal("清空账号后不应继续保留密钥引用")
	}
}

func TestReusedCardCopiesBoundAccount(t *testing.T) {
	accounts := listAccounts(20)
	l := testAccountList(t, accounts)
	l.render("0019")
	card := l.visible[0]
	pos := l.ctx.app.Driver().AbsolutePositionForObject(card.codeLabel)
	pos.X += card.codeLabel.Size().Width / 2
	pos.Y += card.codeLabel.Size().Height / 2
	before := time.Now()
	test.TapCanvas(l.ctx.window.Canvas(), pos)
	after := time.Now()
	got := l.ctx.app.Clipboard().Content()
	req := requestFor(accounts[19])
	for _, at := range []time.Time{before, after} {
		want := newCodeGen().Text(req, at.Add(soonExpireSeconds*time.Second))
		if got == strings.ReplaceAll(want, " ", "") {
			return
		}
	}
	t.Fatal("点击复用后的卡片未复制当前账号的验证码")
}

func BenchmarkAccountList(b *testing.B) {
	for _, count := range []int{5, 100} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			l := testAccountList(b, listAccounts(count))
			b.Run("Search", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					l.render([]string{"  example 0004 ", ""}[i%2])
				}
			})
			l.render("")
			instant := time.Unix(1000020, 0)
			l.tick(instant)
			r := &liveRefresher{gate: newRefreshGate(), refresh: func(time.Time) { l.tick(instant) }}
			b.Run("Tick", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					instant = instant.Add(time.Second)
					r.tick(func() bool { return false })
				}
			})
		})
	}
}
