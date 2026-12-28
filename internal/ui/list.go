package ui

import (
	"image/color"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fyneTheme "fyne.io/fyne/v2/theme"

	"mfa_reader/internal/model"
)

// accountList 只为可见行创建卡片。搜索复用账号快照，增删改后才重新读取。
type accountList struct {
	ctx     *appContext
	gen     *codeGen
	view    *fyne.Container
	scroll  *container.Scroll
	content *fyne.Container
	spacer  *canvas.Rectangle
	empty   *canvas.Text

	accounts []model.MFAAccount
	names    []string
	matches  []int
	filter   string

	pool    []*accountCard
	visible []*accountCard
	rowSize fyne.Size
}

func newAccountList(ctx *appContext) *accountList {
	l := &accountList{ctx: ctx, gen: newCodeGen()}
	l.spacer = canvas.NewRectangle(color.Transparent)
	l.content = container.NewWithoutLayout(l.spacer)
	l.scroll = container.NewVScroll(l.content)
	l.scroll.OnScrolled = func(fyne.Position) { l.layoutRows() }

	l.empty = canvas.NewText("", fyneTheme.Color(fyneTheme.ColorNameForeground))
	l.empty.TextSize = 14
	l.empty.Alignment = fyne.TextAlignCenter
	l.view = container.NewStack(container.New(l, l.scroll), container.NewCenter(l.empty))
	return l
}

func (l *accountList) reload(accounts []model.MFAAccount, filter string) {
	// 账号可能已被删除或更换密钥，清除缓存和闲置卡片中的旧引用。
	l.gen.reset()
	for _, card := range l.pool {
		card.account = model.MFAAccount{}
		card.req = codeRequest{}
		card.codeText = ""
	}
	l.accounts = accounts
	l.names = make([]string, len(accounts))
	for i, acc := range accounts {
		l.names[i] = strings.ToLower(acc.AccountName)
	}
	l.render(filter)
}

func (l *accountList) render(filter string) {
	filter = strings.ToLower(strings.TrimSpace(filter))
	if filter != l.filter {
		l.scroll.Offset.Y = 0
		l.filter = filter
	}
	l.matches = l.matches[:0]
	for i, name := range l.names {
		if strings.Contains(name, filter) {
			l.matches = append(l.matches, i)
		}
	}

	if len(l.matches) == 0 {
		l.empty.Text = "没有匹配的账号"
		if len(l.accounts) == 0 {
			l.empty.Text = "暂无账号，点击右上角「添加」开始使用"
		}
		l.empty.Show()
		l.empty.Refresh()
	} else {
		l.empty.Hide()
		if len(l.pool) == 0 {
			card := newAccountCard(l.ctx, l.gen)
			l.rowSize = card.root.MinSize()
			l.pool = append(l.pool, card)
		}
	}

	// 占位对象只声明列表总高度，滚动条据此限制偏移量。
	gap := fyneTheme.Padding()
	height := float32(len(l.matches))*(l.rowSize.Height+gap) - gap
	l.spacer.SetMinSize(fyne.NewSize(l.rowSize.Width, max(0, height)))
	// 先更新滚动范围，避免 Scroll.Refresh 连带重绘上一屏的卡片。
	l.content.Objects = l.content.Objects[:1]
	l.scroll.Refresh()
	l.layoutRows()
}

func (l *accountList) MinSize([]fyne.CanvasObject) fyne.Size {
	return l.scroll.MinSize()
}

// Layout 在窗口尺寸变化时重算可见范围，即使滚动内容的总高度没变。
func (l *accountList) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	l.scroll.Resize(size)
	l.layoutRows()
}

func (l *accountList) layoutRows() {
	// Fyne 可能在隐藏后继续派发布局事件，等重新显示时再绑定卡片。
	if l.ctx.gate.hidden.Load() || l.ctx.closed.Load() {
		return
	}
	size := l.scroll.Size()
	stride := l.rowSize.Height + fyneTheme.Padding()
	first, end := 0, 0
	if size.Height > 0 && len(l.matches) > 0 {
		first = int(l.scroll.Offset.Y / stride)
		end = min(len(l.matches), int(math.Ceil(float64((l.scroll.Offset.Y+size.Height)/stride))))
	}
	for len(l.pool) < end-first {
		l.pool = append(l.pool, newAccountCard(l.ctx, l.gen))
	}

	l.visible = l.visible[:0]
	l.content.Objects = l.content.Objects[:1]
	now := time.Now()
	for i := first; i < end; i++ {
		// 相邻两屏的重叠行继续使用原卡片，只替换滚入的行。
		card := l.pool[i%len(l.pool)]
		card.bind(l.accounts[l.matches[i]], l.gen, now)
		card.root.Move(fyne.NewPos(0, float32(i)*stride))
		card.root.Resize(fyne.NewSize(size.Width, l.rowSize.Height))
		l.visible = append(l.visible, card)
		l.content.Objects = append(l.content.Objects, card.root)
	}
	canvas.Refresh(l.content)
}

func (l *accountList) tick(now time.Time) {
	for _, card := range l.visible {
		card.update(l.gen, now)
	}
}
