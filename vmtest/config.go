package vmtest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mechanical-lich/mlge/vmtest/proto"
)

// ConfigFile is the per-game configuration file at the repository root.
const ConfigFile = "vmtest.json"

// Config is a game's vmtest.json. Paths are relative to the repository root.
type Config struct {
	// Guest is the main package built with the guest tag (default ".").
	Guest string `json:"guest"`
	// Link lists files and directories symlinked into the sandbox so the
	// guest finds them relative to its working directory. A directory that
	// holds LocalConfig is recreated and its other children linked, so the
	// local config can be replaced.
	Link []string `json:"link"`
	// LocalConfig, if set, is written in the sandbox from the script
	// header's config ({} without one) instead of being linked.
	LocalConfig string `json:"local_config"`
	// EmptyDirs are created empty in the sandbox (saves, caches).
	EmptyDirs []string `json:"empty_dirs"`
	// Scripts is where bare script names are looked up (default
	// vmtest/scripts).
	Scripts string `json:"scripts"`
	// Out is where runs are written (default vmtest/out).
	Out string `json:"out"`
	// IgnoreStateKeys are state fields diff skips (default
	// DefaultIgnoreKeys).
	IgnoreStateKeys []string `json:"ignore_state_keys"`
	// Screen overrides the logical screen size the guest reports in hello;
	// required for a guest that predates hello.
	Screen *proto.Screen `json:"screen"`
	// CheckSymbols are extra substrings `vmtest check` requires in the
	// guest binary and forbids in the release binary (the game's own hook).
	CheckSymbols []string `json:"check_symbols"`
}

// DefaultConfig is the configuration used for fields vmtest.json leaves out.
func DefaultConfig() Config {
	return Config{
		Guest:           ".",
		Scripts:         filepath.Join("vmtest", "scripts"),
		Out:             filepath.Join("vmtest", "out"),
		IgnoreStateKeys: append([]string(nil), DefaultIgnoreKeys...),
	}
}

// LoadConfig reads repo/vmtest.json over the defaults. A missing file gives
// the defaults; unknown keys are an error.
func LoadConfig(repo string) (Config, error) {
	b, err := os.ReadFile(filepath.Join(repo, ConfigFile))
	if errors.Is(err, os.ErrNotExist) {
		return DefaultConfig(), nil
	}
	if err != nil {
		return Config{}, err
	}
	return ParseConfig(b)
}

// ParseConfig decodes a vmtest.json over the defaults.
func ParseConfig(b []byte) (Config, error) {
	c := DefaultConfig()
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", ConfigFile, err)
	}
	if c.Guest == "" {
		c.Guest = "."
	}
	if c.Scripts == "" {
		c.Scripts = DefaultConfig().Scripts
	}
	if c.Out == "" {
		c.Out = DefaultConfig().Out
	}
	if c.IgnoreStateKeys == nil {
		c.IgnoreStateKeys = append([]string(nil), DefaultIgnoreKeys...)
	}
	if c.Screen != nil && (c.Screen.W <= 0 || c.Screen.H <= 0) {
		return Config{}, fmt.Errorf("%s: screen must be positive, got %dx%d", ConfigFile, c.Screen.W, c.Screen.H)
	}
	return c, nil
}
