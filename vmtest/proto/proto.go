// Package proto is the sidecar protocol between the vmtest host and a game
// running as an Ebitengine VM guest: one JSON object per line each way. It has
// no dependencies beyond the standard library so the guest hook and the host
// share it.
package proto

import (
	"fmt"
	"runtime/debug"
)

// Version is the sidecar protocol version. Adding an op or a field keeps it;
// changing or removing one bumps it. A guest that predates the hello op
// answers it with an error and counts as version 0.
const Version = 1

// SidecarEnv names the environment variable that carries the sidecar socket
// path from host to guest.
const SidecarEnv = "MLGE_VMTEST_SOCKET"

// Module is the engine's module path, used to report its version.
const Module = "github.com/mechanical-lich/mlge"

// Request ops.
const (
	OpHello   = "hello"
	OpState   = "state"
	OpTarget  = "target"
	OpTargets = "targets"
	OpDebug   = "debug"
)

// Request is one host-to-guest line.
type Request struct {
	Op   string `json:"op"`
	Name string `json:"name,omitempty"`
	Cmd  string `json:"cmd,omitempty"`
}

// Screen is a logical screen size in pixels.
type Screen struct {
	W int `json:"w"`
	H int `json:"h"`
}

// Reply is one guest-to-host line.
type Reply struct {
	OK      bool           `json:"ok"`
	Error   string         `json:"error,omitempty"`
	State   map[string]any `json:"state,omitempty"`
	X       float64        `json:"x,omitempty"`
	Y       float64        `json:"y,omitempty"`
	W       float64        `json:"w,omitempty"`
	H       float64        `json:"h,omitempty"`
	Targets []string       `json:"targets,omitempty"`
	Output  string         `json:"output,omitempty"`

	// hello
	Proto  int     `json:"proto,omitempty"`
	Mlge   string  `json:"mlge,omitempty"`
	Screen *Screen `json:"screen,omitempty"`
}

// CheckVersion returns an error naming both sides when a guest's protocol
// version (from its hello reply) is not one this host speaks. Version 0, a
// guest without hello, is accepted: its ops are wire-identical.
func CheckVersion(guest int, guestMlge string) error {
	if guest == 0 || guest == Version {
		return nil
	}
	return fmt.Errorf("guest speaks vmtest protocol %d (mlge %s), host speaks %d (mlge %s); build both from the same mlge",
		guest, orUnknown(guestMlge), Version, orUnknown(MlgeVersion()))
}

func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}

// MlgeVersion is the mlge module version linked into this binary, "(devel)"
// when mlge is the main module, or "" when build info is unavailable.
func MlgeVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	if bi.Main.Path == Module {
		return bi.Main.Version
	}
	for _, d := range bi.Deps {
		if d.Path == Module {
			if d.Replace != nil {
				return d.Version + " => " + d.Replace.Path
			}
			return d.Version
		}
	}
	return ""
}
