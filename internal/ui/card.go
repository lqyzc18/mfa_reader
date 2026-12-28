package ui

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fyneTheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"mfa_reader/internal/model"
	"mfa_reader/internal/theme"
)

const cardWidth float32 = 380

// accountCard 由列表复用，账号和控件只在 UI 线程更新。
type accountCard struct {
	root        *fyne.Container
	account     model.MFAAccount
	req         codeRequest
	title       *widget.Label
	copyHint    *canvas.Text
	mfaTheme    *theme.MFATheme
	codeLabel   *widget.Label
	codeText    string
	progress    *widget.ProgressBar
	remainLabel *canvas.Text
	remain      int
	lastIndex   int64
}

func newAccountCard(ctx *appContext, gen *codeGen) *accountCard {
	card := &accountCard{mfaTheme: theme.NewMFATheme()}
	card.codeLabel = widget.NewLabel("0000 0000")
	card.codeLabel.Alignment = fyne.TextAlignCenter
	card.codeLabel.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}

	card.copyHint = canvas.NewText("点击验证码复制", fyneTheme.Color(fyneTheme.ColorNamePlaceHolder))
	card.copyHint.TextSize = 11
	card.copyHint.Alignment = fyne.TextAlignCenter

	copyBtn := widget.NewButton("", func() {
		code, upcoming := card.copyCode(gen, time.Now())
		if code != "" {
			ctx.copyCode(code, upcoming)
		}
	})
	copyBtn.Importance = widget.LowImportance

	clickableCode := container.NewStack(
		copyBtn,
		container.NewPadded(container.NewVBox(card.codeLabel, card.copyHint)),
	)
	largeLabel := container.NewThemeOverride(clickableCode, card.mfaTheme)

	card.progress = widget.NewProgressBar()
	card.progress.TextFormatter = func() string { return "" }
	card.remainLabel = canvas.NewText("600s", fyneTheme.Color(fyneTheme.ColorNameForeground))
	card.remainLabel.TextSize = 12
	card.remainLabel.Alignment = fyne.TextAlignTrailing

	progressRow := container.New(countdownLayout{card.remainLabel.MinSize()},
		container.NewThemeOverride(card.progress, card.mfaTheme), card.remainLabel)

	var more *widget.Button
	more = widget.NewButtonWithIcon("", fyneTheme.MoreVerticalIcon(), func() {
		menu := ctx.accountMenu(card.account)
		widget.ShowPopUpMenuAtRelativePosition(menu, ctx.window.Canvas(), fyne.NewPos(0, more.Size().Height), more)
	})
	more.Importance = widget.LowImportance

	card.title = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	card.title.Truncation = fyne.TextTruncateEllipsis
	header := container.NewBorder(nil, nil, nil, more, card.title)
	content := container.NewVBox(header, largeLabel, progressRow)

	bg := canvas.NewRectangle(fyneTheme.Color(fyneTheme.ColorNameOverlayBackground))
	bg.CornerRadius = 12
	bg.Shadow = canvas.Shadow{
		Variant:    canvas.DropShadow,
		BlurRadius: 8,
		Offset:     fyne.Position{X: 0, Y: 2},
		Color:      color.RGBA{A: 30},
	}
	bg.SetMinSize(fyne.NewSize(cardWidth, 0))

	card.root = container.NewPadded(container.NewStack(bg, container.NewPadded(content)))
	return card
}

// 倒计时按最长的 600s 预留宽度，位数变化时进度条不会跳动。
type countdownLayout struct {
	labelSize fyne.Size
}

func (l countdownLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return l.labelSize.AddWidthHeight(32, 8)
}

func (l countdownLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	const barHeight = 6
	bar, label := objects[0], objects[1]
	gap := fyneTheme.Padding() * 2
	right := size.Width - gap - l.labelSize.Width
	label.Move(fyne.NewPos(right, 0))
	label.Resize(fyne.NewSize(l.labelSize.Width, size.Height))
	bar.Move(fyne.NewPos(gap, (size.Height-barHeight)/2))
	bar.Resize(fyne.NewSize(max(0, right-2*gap), barHeight))
}

func (c *accountCard) bind(acc model.MFAAccount, gen *codeGen, now time.Time) {
	if c.account != acc || c.codeText == "" {
		c.account = acc
		c.req = requestFor(acc)
		title := acc.AccountName
		if acc.Pinned {
			title = "★ " + title
		}
		c.title.SetText(title)
		hint := "点击验证码复制"
		if summary := acc.ParamsSummary(); summary != "" {
			hint += " · " + summary
		}
		if c.copyHint.Text != hint {
			c.copyHint.Text = hint
			c.copyHint.Refresh()
		}
		c.codeText = ""
	}
	c.update(gen, now)
}

func (c *accountCard) update(gen *codeGen, now time.Time) {
	if index := periodOf(now, c.req.period); c.codeText == "" || c.lastIndex != index {
		c.lastIndex = index
		c.codeText = gen.Text(c.req, now)
		c.codeLabel.SetText(c.codeText)
	}
	remain := remainingSeconds(now, c.req.period)
	ratio := progressRatio(remain, c.req.period)
	if remain != c.remain || c.progress.Value != ratio {
		c.setCountdown(ratio, remain)
	}
}

// 点击可能早于本秒的界面刷新，按点击时间选码，避免跨周期时多跳一组。
func (c *accountCard) copyCode(gen *codeGen, now time.Time) (string, bool) {
	if c.codeText == "" || c.codeText == "Error" {
		return "", false
	}
	remain := remainingSeconds(now, c.req.period)
	upcoming := shouldCopyUpcoming(remain, c.req.period)
	if upcoming {
		now = now.Add(time.Duration(remain) * time.Second)
	}
	code := gen.Text(c.req, now)
	if code == "" || code == "Error" {
		return "", false
	}
	return code, upcoming
}

func (c *accountCard) setCountdown(value float64, remain int) {
	if c.progress.Value != value {
		c.mfaTheme.SetPrimaryColor(theme.GetProgressColor(value))
		c.progress.SetValue(value)
	}
	c.remain = remain
	c.remainLabel.Text = formatRemain(remain)
	c.remainLabel.Color = theme.RemainTextColor(value)
	c.remainLabel.Refresh()
}

func formatRemain(remain int) string {
	return fmt.Sprintf("%ds", remain)
}
