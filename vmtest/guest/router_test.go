package guest

import "testing"

func TestRouter(t *testing.T) {
	var r Router
	r.Handle("tab", func(rest string) (Rect, bool) {
		if rest == "crew" {
			return Rect{1, 2, 3, 4}, true
		}
		return Rect{}, false
	})
	r.Handle("modal", func(rest string) (Rect, bool) {
		return Rect{W: float64(len(rest))}, rest == "craftingModal:close"
	})
	if got, ok := r.Target("tab:crew"); !ok || got != (Rect{1, 2, 3, 4}) {
		t.Errorf("tab:crew = %v %v", got, ok)
	}
	if got, ok := r.Target("modal:craftingModal:close"); !ok || got.W != float64(len("craftingModal:close")) {
		t.Errorf("modal cuts at the first colon only: %v %v", got, ok)
	}
	for _, n := range []string{"tab:quests", "nokind:x", "tab", ""} {
		if _, ok := r.Target(n); ok {
			t.Errorf("%q resolved", n)
		}
	}
	var seen string
	r.Fallback(func(name string) (Rect, bool) { seen = name; return Rect{X: 9}, true })
	if got, ok := r.Target("tab:quests"); !ok || got.X != 9 || seen != "tab:quests" {
		t.Errorf("fallback after a false handler: %v %v %q", got, ok, seen)
	}
	if _, ok := r.Target("dash:x"); !ok || seen != "dash:x" {
		t.Errorf("fallback for an unknown kind: %q", seen)
	}
}
