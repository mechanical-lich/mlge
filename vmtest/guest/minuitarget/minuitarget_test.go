package minuitarget

import (
	"testing"

	"github.com/mechanical-lich/mlge/ui/minui"
)

func build() (*minui.GUI, *minui.Modal, *minui.ListBox, *minui.Button) {
	g := minui.NewGUI()
	p := minui.NewPanel("root")
	p.SetPosition(0, 0)
	p.SetSize(800, 600)
	btn := minui.NewButton("go", "Go")
	btn.SetPosition(10, 10)
	btn.SetSize(60, 24)
	p.AddChild(btn)
	g.AddElement(p)

	m := minui.NewModal("dlg", "Dialog", 300, 260)
	m.SetPosition(200, 100)
	m.SetVisible(true)
	lb := minui.NewListBox("list", []string{"Iron Ore", "Basic Metallurgy", "Sleeping Bag"})
	lb.SetPosition(0, 0)
	lb.SetSize(200, 100)
	m.AddChild(lb)
	ok := minui.NewButton("ok", "OK")
	ok.SetPosition(0, 120)
	ok.SetSize(60, 24)
	m.AddChild(ok)
	g.AddModal(m)
	return g, m, lb, ok
}

func TestByIDAndModal(t *testing.T) {
	g, m, lb, ok := build()
	if r, found := ByID(g, "go"); !found || r.W != 60 || r.H != 24 {
		t.Errorf("ByID(go) = %v %v", r, found)
	}
	if _, found := ByID(g, "ok"); !found {
		t.Error("ByID searches modals")
	}
	if _, found := ByID(nil, "go"); found {
		t.Error("nil gui")
	}

	want := FromRect(m.CloseRect())
	if r, found := Modal(m, "close"); !found || r != want {
		t.Errorf("close = %v %v, want %v", r, found, want)
	}
	okRect, _ := minui.VisibleRect(ok)
	if r, found := Modal(m, "ok"); !found || r != FromRect(okRect) {
		t.Errorf("ok = %v %v", r, found)
	}
	row1, _ := lb.RowRect(1)
	if r, found := Modal(m, "row:list:1"); !found || r != FromRect(row1) {
		t.Errorf("row:list:1 = %v %v", r, found)
	}
	if r, found := Modal(m, "item:list:basic metallurgy"); !found || r != FromRect(row1) {
		t.Errorf("item match is case-insensitive: %v %v", r, found)
	}
	for _, sub := range []string{"row:list:9", "row:list:x", "item:list:nothing", "row:missing:0", "missing"} {
		if _, found := Modal(m, sub); found {
			t.Errorf("%s resolved", sub)
		}
	}
	m.Closeable = false
	if _, found := Modal(m, "close"); found {
		t.Error("close on a modal without a close button")
	}
	m.Closeable = true
	m.SetVisible(false)
	if _, found := Modal(m, "ok"); found {
		t.Error("closed modal resolved")
	}
	if _, found := Modal(nil, "ok"); found {
		t.Error("nil modal resolved")
	}
}

func TestListRowScrolled(t *testing.T) {
	items := make([]string, 30)
	for i := range items {
		items[i] = "row"
	}
	items[25] = "target"
	lb := minui.NewListBox("l", items)
	lb.SetSize(200, 100)
	if _, ok := ListItem(lb, "target"); ok {
		t.Fatal("a row below the fold resolved")
	}
	lb.ScrollTo(25)
	r, ok := ListItem(lb, "target")
	if !ok {
		t.Fatal("scrolled row did not resolve")
	}
	want, _ := lb.RowRect(25)
	if r != FromRect(want) {
		t.Errorf("row = %v, want %v", r, want)
	}
}

func TestTabs(t *testing.T) {
	tb := minui.NewTabBar("tb", minui.Rect{X: 5, Y: 6, Width: 500, Height: 30}, minui.TabsTop)
	tb.AddTab("a", "Alpha").AddTab("b", "Beta")
	ra, _ := tb.TabRect("b")
	if r, ok := Tab(tb, "b"); !ok || r != FromRect(ra) {
		t.Errorf("Tab = %v %v", r, ok)
	}
	if _, ok := Tab(nil, "b"); ok {
		t.Error("nil bar")
	}
	tp := minui.NewTabPanel("tp", 300, 200)
	tp.AddTab("x", "X", minui.NewPanel("c"))
	if _, ok := PanelTab(tp, "x"); !ok {
		t.Error("PanelTab")
	}
}
