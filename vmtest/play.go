package vmtest

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// Result is written to result.json.
type Result struct {
	Script     string  `json:"script"`
	Label      string  `json:"label"`
	Dir        string  `json:"dir"`
	OK         bool    `json:"ok"`
	Error      string  `json:"error,omitempty"`
	FailedLine int     `json:"failed_line,omitempty"`
	Ticks      int     `json:"ticks"`
	Frames     int     `json:"frames_rendered"`
	ElapsedMS  int64   `json:"elapsed_ms"`
	TickMS     int64   `json:"tick_ms"`
	FrameMS    int64   `json:"frame_ms"`
	MSPerFrame float64 `json:"ms_per_frame"`
	HostFPS    float64 `json:"host_updates_per_s"`
	Launches   int     `json:"launches"`
	LaunchMS   []int64 `json:"launch_ms"`
	Scale      float64 `json:"device_scale"`
	Screen     [2]int  `json:"screen"`
	GuestProto int     `json:"guest_proto"`
	GuestMlge  string  `json:"guest_mlge,omitempty"`
	GuestExit  string  `json:"guest_exit,omitempty"`
	GuestPanic bool    `json:"guest_panic,omitempty"`
}

// play runs one script; after, if non-nil, runs on the script goroutine once the
// script has passed, with the live session.
func play(f runFlags, arg string, after func(Session) error) (*Result, error) {
	path := scriptPath(f.repo, f.cfg, arg)
	script, err := ParseFile(path)
	if err != nil {
		return nil, err
	}
	name := script.Header.Name
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(path), ".jsonl")
	}
	if f.label == "" {
		f.label = gitLabel(f.repo)
	}
	if f.out == "" {
		f.out = filepath.Join(f.repo, f.cfg.Out, name, f.label)
	}
	dir, err := NewDir(f.out)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	dir.Echo = os.Stderr
	res := &Result{Script: name, Label: f.label, Dir: f.out}

	guestLog, err := os.Create(filepath.Join(f.out, "guest.log"))
	if err != nil {
		return nil, err
	}
	defer guestLog.Close()

	sandbox, _ := filepath.Abs(filepath.Join(f.out, "sandbox"))
	if err := MakeSandbox(f.repo, sandbox, f.cfg, script.Header.Config); err != nil {
		return nil, fmt.Errorf("sandbox: %w", err)
	}
	bin := filepath.Join(sandbox, "guest")
	t := time.Now()
	if err := BuildGuest(f.repo, f.cfg.Guest, bin, guestLog); err != nil {
		return nil, fmt.Errorf("build guest (see %s): %w", guestLog.Name(), err)
	}
	dir.Logf("built guest in %d ms", time.Since(t).Milliseconds())
	// The guest binary is tens of megabytes and every run builds its own,
	// so it is removed once the run is over: kept, a few hundred runs fill
	// the output directory with gigabytes of executables nobody reads.
	defer os.Remove(bin)

	frameEvery := script.Header.FrameEvery
	if f.frameEvery >= 0 {
		frameEvery = f.frameEvery
	}
	h2 := newHost(hostConfig{
		binary: bin, guestLog: guestLog, dir: dir, screen: f.cfg.Screen, full: f.full,
	})
	runner := &Runner{S: h2, Out: dir, FrameEvery: frameEvery}
	if f.record {
		rec, err := NewRecording(filepath.Join(f.out, "rec"))
		if err != nil {
			return nil, err
		}
		defer rec.Close()
		runner.Record = rec.Write
		fps := 60
		if frameEvery > 1 {
			fps = 60 / frameEvery
		}
		dir.Logf("recording to %s at %d fps (ffmpeg -framerate %d -i %s/%%06d.png ...)", rec.Path, fps, fps, rec.Path)
	}

	start := time.Now()
	if err := h2.launch(); err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	var runErr error
	h2.script = func() {
		runErr = runner.Run(script)
		if runErr == nil && after != nil {
			runErr = after(h2)
		}
	}
	ebiten.SetWindowSize(320, 240)
	ebiten.SetWindowTitle("vmtest host")
	ebiten.SetWindowVisible(false)
	ebiten.SetVsyncEnabled(false)
	ebiten.SetTPS(1000)
	if err := ebiten.RunGame(h2); err != nil && !errors.Is(err, ebiten.Termination) {
		runErr = errors.Join(runErr, err)
	}
	exitErr := h2.finish()

	res.Ticks = runner.Tick()
	res.Frames = runner.FramesRun
	res.ElapsedMS = time.Since(start).Milliseconds()
	res.TickMS = runner.TickTime.Milliseconds()
	res.FrameMS = runner.FrameTime.Milliseconds()
	if runner.FramesRun > 0 {
		res.MSPerFrame = float64(runner.FrameTime.Microseconds()) / 1000 / float64(runner.FramesRun)
	}
	if s := time.Since(start).Seconds(); s > 0 {
		res.HostFPS = float64(h2.hostUpdates) / s
	}
	res.Launches = len(h2.launchMS)
	res.LaunchMS = h2.launchMS
	res.Scale = h2.scale
	res.Screen = [2]int{h2.logicalW, h2.logicalH}
	res.GuestProto, res.GuestMlge = h2.guestProto, h2.guestMlge
	if exitErr != nil {
		res.GuestExit = exitErr.Error()
	}
	res.GuestPanic = guestPanicked(guestLog.Name())
	if res.GuestPanic && runErr == nil {
		runErr = errors.New("guest panicked (see guest.log)")
	}
	res.OK = runErr == nil
	if runErr != nil {
		res.Error = runErr.Error()
		var se *StepError
		if errors.As(runErr, &se) {
			res.FailedLine = se.Step.Line
		}
	}
	dir.Logf("result: ok=%v ticks=%d frames=%d elapsed=%dms tick=%dms frame=%dms (%.1f ms/frame) host=%.0f updates/s",
		res.OK, res.Ticks, res.Frames, res.ElapsedMS, res.TickMS, res.FrameMS, res.MSPerFrame, res.HostFPS)
	b, _ := json.MarshalIndent(res, "", "  ")
	_ = os.WriteFile(filepath.Join(f.out, "result.json"), b, 0o644)
	return res, nil
}

func guestPanicked(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, "panic: ") || strings.Contains(s, "fatal error: ")
}
