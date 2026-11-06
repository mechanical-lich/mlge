package minui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVisibleRect(t *testing.T) {
	p := NewPanel("p")
	p.SetPosition(100, 50)
	p.SetSize(300, 200)
	b := NewButton("b", "Go")
	b.SetPosition(10, 20)
	b.SetSize(80, 30)
	p.AddChild(b)

	r, ok := VisibleRect(b)
	require.True(t, ok)
	x, y := b.GetAbsolutePosition()
	assert.Equal(t, Rect{X: x, Y: y, Width: 80, Height: 30}, r)
	assert.GreaterOrEqual(t, x, 110)
	assert.GreaterOrEqual(t, y, 70)

	p.SetVisible(false)
	_, ok = VisibleRect(b)
	assert.False(t, ok, "hidden ancestor")
	p.SetVisible(true)

	b.SetSize(0, 30)
	_, ok = VisibleRect(b)
	assert.False(t, ok, "empty rect")

	_, ok = VisibleRect(nil)
	assert.False(t, ok)
	var nb *Button
	_, ok = VisibleRect(nb)
	assert.False(t, ok, "typed nil")
}

func TestFindElementSearchesModals(t *testing.T) {
	g := NewGUI()
	p := NewPanel("root")
	inner := NewButton("inner", "x")
	p.AddChild(inner)
	g.AddElement(p)
	m := NewModal("dlg", "Dialog", 200, 100)
	ok := NewButton("ok", "OK")
	m.AddChild(ok)
	g.AddModal(m)

	assert.Equal(t, Element(inner), g.FindElement("inner"))
	assert.Equal(t, Element(ok), g.FindElement("ok"))
	assert.Nil(t, g.FindElementByID("ok"), "FindElementByID keeps searching elements only")
	assert.Nil(t, g.FindElement("missing"))
	assert.Equal(t, []Element{m}, g.Modals())

	assert.Equal(t, Element(ok), FindIn(m, "ok"))
	assert.Equal(t, Element(m), FindIn(m, "dlg"))
	assert.Nil(t, FindIn(m, "inner"))
	assert.Nil(t, FindIn(nil, "ok"))
}

func TestListBoxRowRect(t *testing.T) {
	items := make([]string, 20)
	for i := range items {
		items[i] = "item"
	}
	lb := NewListBox("lb", items)
	lb.SetPosition(40, 60)
	lb.SetSize(200, 100) // 1px border: content 98 high, four whole rows
	lb.Layout()
	c := lb.contentRect()
	h := lb.ItemHeight()
	assert.Equal(t, 20, h)

	r, ok := lb.RowRect(0)
	require.True(t, ok)
	assert.Equal(t, Rect{X: c.X, Y: c.Y, Width: c.Width, Height: h}, r)
	r, ok = lb.RowRect(3)
	require.True(t, ok)
	assert.Equal(t, c.Y+3*h, r.Y)
	_, ok = lb.RowRect(4)
	assert.False(t, ok, "row 4 is cut off by the bottom edge")
	_, ok = lb.RowRect(20)
	assert.False(t, ok)
	_, ok = lb.RowRect(-1)
	assert.False(t, ok)

	lb.ScrollTo(10)
	r, ok = lb.RowRect(10)
	require.True(t, ok, "ScrollTo brings the row into view")
	assert.LessOrEqual(t, r.Y+r.Height, c.Y+c.Height)
	_, ok = lb.RowRect(0)
	assert.False(t, ok, "row 0 scrolled out of view")

	lb.ScrollTo(0)
	r, ok = lb.RowRect(0)
	require.True(t, ok)
	assert.Equal(t, c.Y, r.Y)

	lb.ScrollTo(19)
	r, ok = lb.RowRect(19)
	require.True(t, ok)
	assert.Equal(t, c.Y+c.Height-h, r.Y, "scrolled to the bottom, the last row sits on the bottom edge")

	lb.SetVisible(false)
	_, ok = lb.RowRect(19)
	assert.False(t, ok)

	var nl *ListBox
	_, ok = nl.RowRect(0)
	assert.False(t, ok)
}

func TestTabBarTabRect(t *testing.T) {
	tb := NewTabBar("tabs", Rect{X: 10, Y: 5, Width: 600, Height: 28}, TabsTop)
	tb.AddTab("a", "Alpha").AddTab("b", "B")
	st := tb.Style
	icon := &Icon{Width: 16, Height: 16, Scale: 1}
	tb.Tabs = append(tb.Tabs, TabItem{ID: "c", Label: "Charlie", Icon: icon, Enabled: true})

	wA := max(st.Pad*2+5*(st.FontSize*6/10+1), st.MinTabW)
	wB := max(st.Pad*2+1*(st.FontSize*6/10+1), st.MinTabW)
	wC := max(st.Pad*2+16+4+7*(st.FontSize*6/10+1), st.MinTabW)

	r, ok := tb.TabRect("a")
	require.True(t, ok)
	assert.Equal(t, Rect{X: 10, Y: 5, Width: wA, Height: 28}, r)
	r, ok = tb.TabRect("b")
	require.True(t, ok)
	assert.Equal(t, Rect{X: 10 + wA, Y: 5, Width: wB, Height: 28}, r)
	r, ok = tb.TabRect("c")
	require.True(t, ok)
	assert.Equal(t, Rect{X: 10 + wA + wB, Y: 5, Width: wC, Height: 28}, r, "icon widens the tab")

	_, ok = tb.TabRect("zzz")
	assert.False(t, ok)
	tb.SetVisible(false)
	_, ok = tb.TabRect("a")
	assert.False(t, ok)
}

func TestTabPanelTabRect(t *testing.T) {
	tp := NewTabPanel("tp", 400, 300)
	tp.SetPosition(20, 30)
	tp.AddTab("one", "One", NewPanel("c1"))
	tp.AddTab("two", "Two", NewPanel("c2"))
	r1, ok := tp.TabRect("one")
	require.True(t, ok)
	r2, ok := tp.TabRect("two")
	require.True(t, ok)
	ax, ay := tp.GetAbsolutePosition()
	assert.Equal(t, ax, r1.X)
	assert.Equal(t, ay, r1.Y)
	assert.Equal(t, tp.TabHeight, r1.Height)
	assert.Equal(t, r1.X+r1.Width, r2.X)
	_, ok = tp.TabRect("three")
	assert.False(t, ok)
}

func TestModalCloseRect(t *testing.T) {
	m := NewModal("m", "Title", 300, 200)
	m.SetPosition(100, 80)
	x, y := m.GetAbsolutePosition()
	assert.Equal(t, Rect{X: x + m.GetBounds().Width - 28, Y: y + 4, Width: 24, Height: 22}, m.CloseRect())
	assert.Equal(t, m.closeRectAt(x, y), m.CloseRect(), "the rect Update and Draw use")
}
