// Package minuitarget turns minui elements, list rows, tabs and modal parts
// into vmtest target rects. Every function is false for a nil, hidden or
// off-screen target, so a hook can return its result directly.
//
// It is imported only from a game's tagged hook file, so release builds never
// link it even though it carries no build tag itself.
package minuitarget

import (
	"strconv"
	"strings"

	"github.com/mechanical-lich/mlge/ui/minui"
	"github.com/mechanical-lich/mlge/vmtest/guest"
)

// FromRect converts a minui rect.
func FromRect(r minui.Rect) guest.Rect {
	return guest.Rect{X: float64(r.X), Y: float64(r.Y), W: float64(r.Width), H: float64(r.Height)}
}

func from(r minui.Rect, ok bool) (guest.Rect, bool) {
	if !ok {
		return guest.Rect{}, false
	}
	return FromRect(r), true
}

// Element is el's on-screen rect.
func Element(el minui.Element) (guest.Rect, bool) { return from(minui.VisibleRect(el)) }

// ByID is the rect of the element with this id among gui's elements and
// modals.
func ByID(gui *minui.GUI, id string) (guest.Rect, bool) {
	if gui == nil {
		return guest.Rect{}, false
	}
	return Element(gui.FindElement(id))
}

// ListRow is row n of lb, scroll-aware; false when scrolled out of view.
func ListRow(lb *minui.ListBox, n int) (guest.Rect, bool) { return from(lb.RowRect(n)) }

// ListItem is the first row of lb whose text contains text, ignoring case.
func ListItem(lb *minui.ListBox, text string) (guest.Rect, bool) {
	if lb == nil {
		return guest.Rect{}, false
	}
	text = strings.ToLower(text)
	for i, it := range lb.Items {
		if strings.Contains(strings.ToLower(it), text) {
			return ListRow(lb, i)
		}
	}
	return guest.Rect{}, false
}

// Tab is the tab with this id on a tab bar.
func Tab(tb *minui.TabBar, id string) (guest.Rect, bool) {
	if tb == nil {
		return guest.Rect{}, false
	}
	return from(tb.TabRect(id))
}

// PanelTab is the tab button with this id on a tab panel.
func PanelTab(tp *minui.TabPanel, id string) (guest.Rect, bool) {
	if tp == nil {
		return guest.Rect{}, false
	}
	return from(tp.TabRect(id))
}

// Modal resolves sub inside the open modal m:
//
//	close                   the title-bar X (Closeable modals only)
//	row:<list id>:<n>       row n of a list box
//	item:<list id>:<text>   first row of a list box whose text contains text
//	<element id>            any element, searched depth first
//
// m is usually a *minui.Modal; any element works for all but close.
func Modal(m minui.Element, sub string) (guest.Rect, bool) {
	none := guest.Rect{}
	if _, ok := minui.VisibleRect(m); !ok {
		return none, false
	}
	if sub == "close" {
		if mm, ok := m.(*minui.Modal); ok && mm.Closeable {
			return FromRect(mm.CloseRect()), true
		}
		return none, false
	}
	kind, r, _ := strings.Cut(sub, ":")
	if kind == "row" || kind == "item" {
		listID, key, _ := strings.Cut(r, ":")
		lb, ok := minui.FindIn(m, listID).(*minui.ListBox)
		if !ok {
			return none, false
		}
		if kind == "item" {
			return ListItem(lb, key)
		}
		n, err := strconv.Atoi(key)
		if err != nil {
			return none, false
		}
		return ListRow(lb, n)
	}
	return Element(minui.FindIn(m, sub))
}
