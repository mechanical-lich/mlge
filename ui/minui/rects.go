package minui

import "reflect"

// isNil reports whether el is nil or an interface holding a nil pointer.
func isNil(el Element) bool {
	if el == nil {
		return true
	}
	v := reflect.ValueOf(el)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

// VisibleRect returns el's rect in screen coordinates. It is false when el is
// nil, el or any ancestor is hidden, or the rect is empty.
func VisibleRect(el Element) (Rect, bool) {
	if isNil(el) {
		return Rect{}, false
	}
	if !shown(el) {
		return Rect{}, false
	}
	x, y := el.GetAbsolutePosition()
	b := el.GetBounds()
	if b.Width <= 0 || b.Height <= 0 {
		return Rect{}, false
	}
	return Rect{X: x, Y: y, Width: b.Width, Height: b.Height}, true
}

// shown reports whether n and every ancestor are visible.
func shown(n interface {
	IsVisible() bool
	GetParent() Element
}) bool {
	if !n.IsVisible() {
		return false
	}
	for e := n.GetParent(); !isNil(e); e = e.GetParent() {
		if !e.IsVisible() {
			return false
		}
	}
	return true
}

// FindIn returns root or the first of its descendants (depth first) whose ID
// is id, or nil.
func FindIn(root Element, id string) Element {
	if isNil(root) {
		return nil
	}
	if root.GetID() == id {
		return root
	}
	for _, c := range root.GetChildren() {
		if f := FindIn(c, id); f != nil {
			return f
		}
	}
	return nil
}

// FindElement finds an element by ID among the GUI's elements and then its
// modals, searching children. FindElementByID searches elements only.
func (g *GUI) FindElement(id string) Element {
	if el := g.findInElements(id, g.elements); el != nil {
		return el
	}
	return g.findInElements(id, g.modals)
}

// Modals returns the modals added with AddModal, in draw order. The slice is
// a copy; the modals are not.
func (g *GUI) Modals() []Element {
	return append([]Element(nil), g.modals...)
}

// contentRect is the list's content area in screen coordinates.
func (lb *ListBox) contentRect() Rect {
	x, y := lb.GetAbsolutePosition()
	return GetContentBounds(Rect{X: x, Y: y, Width: lb.bounds.Width, Height: lb.bounds.Height}, lb.GetComputedStyle())
}

// ItemHeight is the height of one row in pixels.
func (lb *ListBox) ItemHeight() int { return lb.itemHeight }

// RowRect returns row i's rect in screen coordinates, accounting for the
// scroll position. It is false when i is out of range, the list (or an
// ancestor) is hidden, or the row is not wholly inside the visible area.
func (lb *ListBox) RowRect(i int) (Rect, bool) {
	if lb == nil || i < 0 || i >= len(lb.Items) {
		return Rect{}, false
	}
	if !shown(lb) {
		return Rect{}, false
	}
	c := lb.contentRect()
	r := Rect{X: c.X, Y: c.Y + i*lb.itemHeight - lb.scrollOffset, Width: c.Width, Height: lb.itemHeight}
	if r.Y < c.Y || r.Y+r.Height > c.Y+c.Height {
		return Rect{}, false
	}
	return r, true
}

// ScrollTo scrolls the least distance that brings row i wholly into view.
func (lb *ListBox) ScrollTo(i int) {
	if i < 0 || i >= len(lb.Items) {
		return
	}
	c := lb.contentRect()
	top := i * lb.itemHeight
	if top < lb.scrollOffset {
		lb.scrollOffset = top
	} else if top+lb.itemHeight > lb.scrollOffset+c.Height {
		lb.scrollOffset = top + lb.itemHeight - c.Height
	}
	maxScroll := max(len(lb.Items)*lb.itemHeight-c.Height, 0)
	lb.scrollOffset = min(max(lb.scrollOffset, 0), maxScroll)
}

// TabRect returns the rect of the tab with this id in screen coordinates; it
// is false when there is no such tab or the bar (or an ancestor) is hidden.
func (tb *TabBar) TabRect(id string) (Rect, bool) {
	if tb == nil || !shown(tb) {
		return Rect{}, false
	}
	return tabRectIn(tabStripLayout(tb.region(), tb.Position, tb.Tabs, tb.Style), tb.Tabs, id)
}

// TabRect returns the rect of the tab button with this id in screen
// coordinates; it is false when there is no such tab or the panel (or an
// ancestor) is hidden.
func (tp *TabPanel) TabRect(id string) (Rect, bool) {
	if tp == nil || !shown(tp) {
		return Rect{}, false
	}
	items := tp.tabItems()
	return tabRectIn(tabStripLayout(tp.stripRegion(), tp.TabPosition, items, tp.tabStyle()), items, id)
}

func tabRectIn(rects []Rect, tabs []TabItem, id string) (Rect, bool) {
	for i, t := range tabs {
		if t.ID == id {
			return rects[i], true
		}
	}
	return Rect{}, false
}

// CloseRect is the title-bar close button's rect in screen coordinates (the
// button exists only when Closeable).
func (m *Modal) CloseRect() Rect {
	x, y := m.GetAbsolutePosition()
	return m.closeRectAt(x, y)
}

func (m *Modal) closeRectAt(absX, absY int) Rect {
	return Rect{X: absX + m.bounds.Width - 28, Y: absY + 4, Width: 24, Height: 22}
}
