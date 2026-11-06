//go:build ebitenginevmguest

package guest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net"
	"os"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/mlge/vmtest/proto"
)

var srv struct {
	mu     sync.Mutex
	active bool
	hook   Hook
	screen *proto.Screen
}

func noop() {}

// Wrap starts the sidecar when the host asked for one (MLGE_VMTEST_SOCKET is
// set) and returns g wrapped so that Update, Draw and DrawFinalScreen run
// under the sidecar's lock. The wrapper keeps every optional interface Ebiten
// looks for on g (LayoutFer, FinalScreenDrawer). Without a host, or with a
// nil hook, it returns g itself.
//
// The logical screen size the host reads from hello is g's Layout(1, 1) at
// the time of the call, which is right for fixed-size games.
func Wrap(g ebiten.Game, h Hook) ebiten.Game {
	if h == nil {
		return g
	}
	w, hh := layoutOf(g)
	srv.screen = &proto.Screen{W: w, H: hh}
	if !Start(h) {
		return g
	}
	return wrap(g)
}

func layoutOf(g ebiten.Game) (int, int) {
	if lf, ok := g.(ebiten.LayoutFer); ok {
		w, h := lf.LayoutF(1, 1)
		return int(math.Ceil(w)), int(math.Ceil(h))
	}
	return g.Layout(1, 1)
}

// Start dials the sidecar socket named by MLGE_VMTEST_SOCKET and serves h on
// it. It reports whether the sidecar is running. Games that cannot use Wrap
// call it once before ebiten.RunGame and take Lock in Update and Draw.
func Start(h Hook) bool {
	path := os.Getenv(proto.SidecarEnv)
	if path == "" || h == nil || srv.active {
		return srv.active
	}
	srv.hook = h
	return startServer(path)
}

// startServer is the sidecar entry point. `vmtest check` looks for this
// symbol to prove release binaries do not contain the guest.
//
//go:noinline
func startServer(path string) bool {
	conn, err := net.Dial("unix", path)
	if err != nil {
		log.Printf("vmtest: sidecar dial: %v", err)
		return false
	}
	srv.active = true
	go serve(conn, srv.hook)
	return true
}

// Lock takes the sidecar lock and returns its unlock; a no-op without a
// sidecar. Wrap takes it for the game, so a wrapped game must not.
func Lock() func() {
	if !srv.active {
		return noop
	}
	srv.mu.Lock()
	return srv.mu.Unlock
}

func serve(conn net.Conn, h Hook) {
	r := bufio.NewReaderSize(conn, 1<<16)
	enc := json.NewEncoder(conn)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			return
		}
		var req proto.Request
		var rep proto.Reply
		if err := json.Unmarshal(line, &req); err != nil {
			rep.Error = err.Error()
		} else {
			srv.mu.Lock()
			rep = handle(h, req)
			srv.mu.Unlock()
		}
		if err := enc.Encode(rep); err != nil {
			return
		}
	}
}

func handle(h Hook, req proto.Request) (rep proto.Reply) {
	defer func() {
		if r := recover(); r != nil {
			rep = proto.Reply{Error: fmt.Sprintf("guest panic in %s: %v", req.Op, r)}
		}
	}()
	switch req.Op {
	case proto.OpHello:
		return proto.Reply{OK: true, Proto: proto.Version, Mlge: proto.MlgeVersion(), Screen: srv.screen}
	case proto.OpState:
		st, err := stateMap(h.State())
		if err != nil {
			return proto.Reply{Error: err.Error()}
		}
		return proto.Reply{OK: true, State: st}
	case proto.OpTarget:
		r, ok := h.Target(req.Name)
		if !ok {
			return proto.Reply{Error: fmt.Sprintf("target %q does not resolve on this screen", req.Name)}
		}
		return proto.Reply{OK: true, X: r.X, Y: r.Y, W: r.W, H: r.H}
	case proto.OpTargets:
		var out []string
		for _, n := range h.Candidates() {
			if _, ok := h.Target(n); ok {
				out = append(out, n)
			}
		}
		return proto.Reply{OK: true, Targets: out}
	case proto.OpDebug:
		out, err := h.Debug(req.Cmd)
		if err != nil {
			return proto.Reply{Error: err.Error()}
		}
		return proto.Reply{OK: true, Output: out}
	}
	return proto.Reply{Error: "unknown op " + req.Op}
}

// stateMap turns a State value into the JSON object the reply carries.
func stateMap(v any) (map[string]any, error) {
	if m, ok := v.(map[string]any); ok {
		return m, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("state: %w", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("state is not a JSON object: %w", err)
	}
	return m, nil
}

// ---- the wrapper ----
//
// Ebiten discovers LayoutFer and FinalScreenDrawer by type assertion, so the
// wrapper must have exactly the optional methods g has: one type per
// combination.

type wrapped struct{ g ebiten.Game }

func (w *wrapped) Update() error {
	defer Lock()()
	return w.g.Update()
}

func (w *wrapped) Draw(screen *ebiten.Image) {
	defer Lock()()
	w.g.Draw(screen)
}

func (w *wrapped) Layout(ow, oh int) (int, int) { return w.g.Layout(ow, oh) }

// Unwrap returns the wrapped game.
func (w *wrapped) Unwrap() ebiten.Game { return w.g }

type wrappedF struct{ *wrapped }

func (w wrappedF) LayoutF(ow, oh float64) (float64, float64) {
	return w.g.(ebiten.LayoutFer).LayoutF(ow, oh)
}

type wrappedD struct{ *wrapped }

func (w wrappedD) DrawFinalScreen(s ebiten.FinalScreen, off *ebiten.Image, m ebiten.GeoM) {
	defer Lock()()
	w.g.(ebiten.FinalScreenDrawer).DrawFinalScreen(s, off, m)
}

type wrappedFD struct{ *wrapped }

func (w wrappedFD) LayoutF(ow, oh float64) (float64, float64) {
	return w.g.(ebiten.LayoutFer).LayoutF(ow, oh)
}

func (w wrappedFD) DrawFinalScreen(s ebiten.FinalScreen, off *ebiten.Image, m ebiten.GeoM) {
	defer Lock()()
	w.g.(ebiten.FinalScreenDrawer).DrawFinalScreen(s, off, m)
}

func wrap(g ebiten.Game) ebiten.Game {
	w := &wrapped{g: g}
	_, f := g.(ebiten.LayoutFer)
	_, d := g.(ebiten.FinalScreenDrawer)
	switch {
	case f && d:
		return wrappedFD{w}
	case f:
		return wrappedF{w}
	case d:
		return wrappedD{w}
	}
	return w
}
