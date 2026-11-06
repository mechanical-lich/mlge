// Package guest is the game side of vmtest: the Hook a game implements, Wrap,
// and the sidecar server. The server is compiled only with the
// ebitenginevmguest build tag; without it Wrap returns the game unchanged and
// nothing else is linked, so release builds carry no test code.
//
// See docs/vmtest.md in mlge.
package guest

import "strings"

// Rect is a target in logical screen pixels.
type Rect struct{ X, Y, W, H float64 }

// Hook is the game's side of the sidecar. Every method runs on the sidecar
// goroutine while the lock that the wrapped Update and Draw also take is held,
// so it may read any game state without races and costs no ticks.
type Hook interface {
	// State is the summary scripts assert on: any value that marshals to a
	// JSON object (a map or a struct with json tags).
	State() any
	// Target resolves a target name to a rect; false means "not on this
	// screen".
	Target(name string) (Rect, bool)
	// Candidates are the names worth probing for `vmtest targets` and the
	// FAIL log; the engine keeps those Target resolves.
	Candidates() []string
	// Debug runs a game debug command and returns its output.
	Debug(cmd string) (string, error)
}

// Router dispatches target names of the form kind:rest to a handler per kind.
// Kinds are the game's own; the engine reserves none. The zero value is ready
// to use.
type Router struct {
	kinds    map[string]func(rest string) (Rect, bool)
	fallback func(name string) (Rect, bool)
}

// Handle registers fn for names "kind:..."; fn receives what follows the
// first colon ("" for a bare "kind"). A later Handle for the same kind
// replaces the earlier one.
func (r *Router) Handle(kind string, fn func(rest string) (Rect, bool)) {
	if r.kinds == nil {
		r.kinds = map[string]func(string) (Rect, bool){}
	}
	r.kinds[kind] = fn
}

// Fallback registers fn for names whose kind has no handler, or whose handler
// returned false. It receives the whole name.
func (r *Router) Fallback(fn func(name string) (Rect, bool)) { r.fallback = fn }

// Target resolves name through its kind's handler, then the fallback.
func (r *Router) Target(name string) (Rect, bool) {
	kind, rest, _ := strings.Cut(name, ":")
	if fn := r.kinds[kind]; fn != nil {
		if rect, ok := fn(rest); ok {
			return rect, true
		}
	}
	if r.fallback != nil {
		return r.fallback(name)
	}
	return Rect{}, false
}
