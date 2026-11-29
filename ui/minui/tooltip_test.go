package minui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A tooltip shows only while its target shows: a row on a hidden page keeps
// its rectangle under the cursor but is not hovered.
func TestTooltipHiddenTarget(t *testing.T) {
	page := NewPanel("page")
	page.SetPosition(100, 50)
	page.SetSize(300, 200)
	row := NewButton("row", "Go")
	row.SetPosition(10, 20)
	row.SetSize(80, 30)
	page.AddChild(row)

	tt := NewTooltip("tt")
	tt.Title = "Row"
	tt.Delay = 2
	tt.SetTarget(row)
	x, y := row.GetAbsolutePosition()
	hover := func(n int) {
		for i := 0; i < n; i++ {
			tt.update(x+5, y+5)
		}
	}

	hover(2)
	assert.True(t, tt.IsVisible(), "shown target after the delay")

	page.SetVisible(false)
	hover(1)
	assert.False(t, tt.IsVisible(), "hid with its page")
	hover(5)
	assert.False(t, tt.IsVisible(), "hidden page is never hovered")

	page.SetVisible(true)
	row.SetVisible(false)
	hover(5)
	assert.False(t, tt.IsVisible(), "hidden target is never hovered")

	row.SetVisible(true)
	hover(2)
	assert.True(t, tt.IsVisible(), "shown again")
	tt.update(x-50, y)
	assert.False(t, tt.IsVisible(), "cursor off the target")
}

// The manager shows no tooltip for a hidden target, so one on the shown page
// under the same spot is the one drawn.
func TestTooltipManagerHiddenTarget(t *testing.T) {
	tabs := NewPanel("tabs")
	tabs.SetSize(300, 200)
	shownPage, hiddenPage := NewPanel("a"), NewPanel("b")
	for _, p := range []*Panel{shownPage, hiddenPage} {
		p.SetSize(300, 200)
		tabs.AddChild(p)
	}
	a, b := NewButton("rowA", "A"), NewButton("rowB", "B")
	for i, r := range []*Button{a, b} {
		r.SetSize(80, 30)
		[]*Panel{shownPage, hiddenPage}[i].AddChild(r)
	}
	hiddenPage.SetVisible(false)

	tm := NewTooltipManager()
	ta := tm.Register(a, "A", "", nil)
	tb := tm.Register(b, "B", "", nil)
	ta.Delay, tb.Delay = 1, 1
	x, y := a.GetAbsolutePosition()
	for _, tt := range []*Tooltip{ta, tb} {
		tt.update(x+5, y+5)
	}
	assert.True(t, ta.IsVisible())
	assert.False(t, tb.IsVisible())
}
