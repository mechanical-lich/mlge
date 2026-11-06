package vmtest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestConfigDefaults(t *testing.T) {
	c, err := LoadConfig(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if c.Guest != "." || c.Scripts != filepath.Join("vmtest", "scripts") || c.Out != filepath.Join("vmtest", "out") {
		t.Errorf("defaults = %+v", c)
	}
	if !reflect.DeepEqual(c.IgnoreStateKeys, []string{"id", "created", "timestamp"}) {
		t.Errorf("ignore = %v", c.IgnoreStateKeys)
	}
	if c.Screen != nil || c.LocalConfig != "" || len(c.Link) != 0 {
		t.Errorf("defaults = %+v", c)
	}
}

func TestConfigRejectsUnknownKey(t *testing.T) {
	_, err := ParseConfig([]byte(`{"guset":"./cmd/game"}`))
	if err == nil || !strings.Contains(err.Error(), "guset") {
		t.Errorf("err = %v", err)
	}
	if _, err := ParseConfig([]byte(`{"screen":{"w":0,"h":10}}`)); err == nil {
		t.Error("zero screen accepted")
	}
}

// Landing Party's file, as the plan gives it.
const lpConfig = `{
  "guest": "./cmd/game",
  "link": ["assets", "data"],
  "local_config": "data/config.local.json",
  "empty_dirs": ["saves"],
  "scripts": "vmtest/scripts",
  "out": "vmtest/out",
  "ignore_state_keys": ["id", "stable_id", "created", "timestamp"],
  "screen": null
}`

func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ConfigFile), []byte(lpConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Guest: "./cmd/game", Link: []string{"assets", "data"}, LocalConfig: "data/config.local.json",
		EmptyDirs: []string{"saves"}, Scripts: "vmtest/scripts", Out: "vmtest/out",
		IgnoreStateKeys: []string{"id", "stable_id", "created", "timestamp"},
	}
	if !reflect.DeepEqual(c, want) {
		t.Errorf("got  %+v\nwant %+v", c, want)
	}
	b, _ := json.Marshal(c)
	c2, err := ParseConfig(b)
	if err != nil || !reflect.DeepEqual(c2, c) {
		t.Errorf("re-parse = %+v, %v", c2, err)
	}
}
