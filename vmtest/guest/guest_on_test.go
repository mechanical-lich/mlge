//go:build ebitenginevmguest

package guest

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/mlge/vmtest/proto"
)

type testHook struct{ panicOn string }

func (h testHook) State() any {
	if h.panicOn == "state" {
		panic("boom")
	}
	return struct {
		Screen string `json:"screen"`
		N      int    `json:"n"`
	}{"title", 3}
}

func (h testHook) Target(name string) (Rect, bool) {
	if name == "ui:ok" {
		return Rect{10, 20, 30, 40}, true
	}
	return Rect{}, false
}

func (h testHook) Candidates() []string { return []string{"ui:ok", "ui:gone"} }

func (h testHook) Debug(cmd string) (string, error) {
	if cmd == "fail" {
		return "", errors.New("nope")
	}
	return "ran " + cmd, nil
}

type client struct {
	c net.Conn
	r *bufio.Reader
}

func pipe(t *testing.T, h Hook) *client {
	a, b := net.Pipe()
	go serve(b, h)
	t.Cleanup(func() { a.Close() })
	return &client{a, bufio.NewReader(a)}
}

func (c *client) call(t *testing.T, req proto.Request) proto.Reply {
	t.Helper()
	_ = c.c.SetDeadline(time.Now().Add(5 * time.Second))
	b, _ := json.Marshal(req)
	if _, err := c.c.Write(append(b, '\n')); err != nil {
		t.Fatal(err)
	}
	line, err := c.r.ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var rep proto.Reply
	if err := json.Unmarshal(line, &rep); err != nil {
		t.Fatal(err)
	}
	return rep
}

func TestServe(t *testing.T) {
	srv.screen = &proto.Screen{W: 640, H: 480}
	c := pipe(t, testHook{})

	rep := c.call(t, proto.Request{Op: proto.OpHello})
	if !rep.OK || rep.Proto != proto.Version || rep.Screen == nil || *rep.Screen != (proto.Screen{640, 480}) {
		t.Errorf("hello = %+v", rep)
	}
	rep = c.call(t, proto.Request{Op: proto.OpState})
	if !rep.OK || rep.State["screen"] != "title" || rep.State["n"] != float64(3) {
		t.Errorf("state = %+v", rep)
	}
	rep = c.call(t, proto.Request{Op: proto.OpTarget, Name: "ui:ok"})
	if !rep.OK || rep.X != 10 || rep.Y != 20 || rep.W != 30 || rep.H != 40 {
		t.Errorf("target = %+v", rep)
	}
	rep = c.call(t, proto.Request{Op: proto.OpTarget, Name: "ui:gone"})
	if rep.OK || !strings.Contains(rep.Error, "does not resolve") {
		t.Errorf("unresolved target = %+v", rep)
	}
	rep = c.call(t, proto.Request{Op: proto.OpTargets})
	if !rep.OK || len(rep.Targets) != 1 || rep.Targets[0] != "ui:ok" {
		t.Errorf("targets = %+v", rep)
	}
	rep = c.call(t, proto.Request{Op: proto.OpDebug, Cmd: "spawn"})
	if !rep.OK || rep.Output != "ran spawn" {
		t.Errorf("debug = %+v", rep)
	}
	rep = c.call(t, proto.Request{Op: proto.OpDebug, Cmd: "fail"})
	if rep.OK || rep.Error != "nope" {
		t.Errorf("debug error = %+v", rep)
	}
	rep = c.call(t, proto.Request{Op: "warp"})
	if rep.OK || rep.Error != "unknown op warp" {
		t.Errorf("unknown op = %+v", rep)
	}
}

func TestServeRecoversFromPanic(t *testing.T) {
	c := pipe(t, testHook{panicOn: "state"})
	rep := c.call(t, proto.Request{Op: proto.OpState})
	if rep.OK || !strings.Contains(rep.Error, "guest panic in state: boom") {
		t.Errorf("panic reply = %+v", rep)
	}
	if rep := c.call(t, proto.Request{Op: proto.OpTarget, Name: "ui:ok"}); !rep.OK {
		t.Errorf("server stopped serving after a panic: %+v", rep)
	}
}

func TestStateMapRejectsNonObjects(t *testing.T) {
	if _, err := stateMap([]int{1}); err == nil {
		t.Error("a list was accepted as state")
	}
	m, err := stateMap(map[string]any{"a": 1})
	if err != nil || m["a"] != 1 {
		t.Errorf("map passes through: %v %v", m, err)
	}
}

// ---- Wrap transparency ----

type baseGame struct{ updates, draws, finals int }

func (g *baseGame) Update() error              { g.updates++; return nil }
func (g *baseGame) Draw(*ebiten.Image)         { g.draws++ }
func (g *baseGame) Layout(w, h int) (int, int) { return 320, 200 }

type fGame struct{ baseGame }

func (g *fGame) LayoutF(w, h float64) (float64, float64) { return 320.5, 200 }

type dGame struct{ baseGame }

func (g *dGame) DrawFinalScreen(ebiten.FinalScreen, *ebiten.Image, ebiten.GeoM) { g.finals++ }

type fdGame struct{ baseGame }

func (g *fdGame) LayoutF(w, h float64) (float64, float64)                        { return 320.5, 200 }
func (g *fdGame) DrawFinalScreen(ebiten.FinalScreen, *ebiten.Image, ebiten.GeoM) { g.finals++ }

func TestWrapKeepsOptionalInterfaces(t *testing.T) {
	for _, tc := range []struct {
		name   string
		g      ebiten.Game
		lf, fd bool
	}{
		{"plain", &baseGame{}, false, false},
		{"LayoutF", &fGame{}, true, false},
		{"DrawFinalScreen", &dGame{}, false, true},
		{"both", &fdGame{}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := wrap(tc.g)
			if w == tc.g {
				t.Fatal("not wrapped")
			}
			lf, gotLF := w.(ebiten.LayoutFer)
			fd, gotFD := w.(ebiten.FinalScreenDrawer)
			if gotLF != tc.lf {
				t.Errorf("LayoutFer = %v, want %v", gotLF, tc.lf)
			}
			if gotFD != tc.fd {
				t.Errorf("FinalScreenDrawer = %v, want %v", gotFD, tc.fd)
			}
			if gotLF {
				if x, _ := lf.LayoutF(1, 1); x != 320.5 {
					t.Errorf("LayoutF not forwarded: %v", x)
				}
			}
			if gotFD {
				fd.DrawFinalScreen(nil, nil, ebiten.GeoM{})
			}
			_ = w.Update()
			w.Draw(nil)
			if x, y := w.Layout(1, 1); x != 320 || y != 200 {
				t.Errorf("Layout not forwarded: %d,%d", x, y)
			}
			b := base(tc.g)
			if b.updates != 1 || b.draws != 1 || (tc.fd && b.finals != 1) {
				t.Errorf("forwarded calls: %+v", *b)
			}
			if u, ok := w.(interface{ Unwrap() ebiten.Game }); !ok || u.Unwrap() != tc.g {
				t.Error("Unwrap does not return the game")
			}
		})
	}
}

func base(g ebiten.Game) *baseGame {
	switch g := g.(type) {
	case *baseGame:
		return g
	case *fGame:
		return &g.baseGame
	case *dGame:
		return &g.baseGame
	case *fdGame:
		return &g.baseGame
	}
	return nil
}

func TestLayoutOf(t *testing.T) {
	if w, h := layoutOf(&baseGame{}); w != 320 || h != 200 {
		t.Errorf("Layout: %d,%d", w, h)
	}
	if w, h := layoutOf(&fGame{}); w != 321 || h != 200 {
		t.Errorf("LayoutF rounds up: %d,%d", w, h)
	}
}

func TestWrapWithoutHostReturnsGame(t *testing.T) {
	t.Setenv(proto.SidecarEnv, "")
	g := &baseGame{}
	if Wrap(g, testHook{}) != ebiten.Game(g) {
		t.Error("wrapped without a host")
	}
	if Wrap(g, nil) != ebiten.Game(g) {
		t.Error("wrapped with a nil hook")
	}
}

func TestLockHeldDuringRequests(t *testing.T) {
	srv.active = true
	defer func() { srv.active = false }()
	entered := make(chan struct{})
	release := make(chan struct{})
	c := pipe(t, blockingHook{entered, release})
	done := make(chan proto.Reply)
	go func() { done <- c.call(t, proto.Request{Op: proto.OpState}) }()
	<-entered
	w := wrap(&baseGame{})
	updated := make(chan struct{})
	go func() { _ = w.Update(); close(updated) }()
	select {
	case <-updated:
		t.Fatal("Update ran while a request held the lock")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	<-done
	<-updated
}

type blockingHook struct{ entered, release chan struct{} }

func (h blockingHook) State() any {
	close(h.entered)
	<-h.release
	return map[string]any{}
}
func (blockingHook) Target(string) (Rect, bool)   { return Rect{}, false }
func (blockingHook) Candidates() []string         { return nil }
func (blockingHook) Debug(string) (string, error) { return "", nil }
