package vmtest

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestEndToEnd builds cmd/vmtest and runs examples/vmguest's smoke script
// through it, then runs vmtest check on the example. It needs a window
// server and the main thread of its own process, so it runs only with
// MLGE_VMTEST_E2E=1 (make vmtest-e2e).
func TestEndToEnd(t *testing.T) {
	if os.Getenv("MLGE_VMTEST_E2E") != "1" {
		t.Skip("set MLGE_VMTEST_E2E=1 to run (needs a window server)")
	}
	example, err := filepath.Abs(filepath.Join("..", "examples", "vmguest"))
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "vmtest")
	if out, err := exec.Command("go", "build", "-o", bin, "../cmd/vmtest").CombinedOutput(); err != nil {
		t.Fatalf("build vmtest: %v\n%s", err, out)
	}
	out := filepath.Join(t.TempDir(), "run")
	cmd := exec.Command(bin, "run", "-label", "e2e", "-out", out, "smoke")
	cmd.Dir = example
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("vmtest run: %v\n%s", err, b)
	}
	var res Result
	b, err := os.ReadFile(filepath.Join(out, "result.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &res); err != nil {
		t.Fatal(err)
	}
	if !res.OK || res.Launches != 2 || res.GuestProto != 1 || res.Screen != [2]int{320, 240} {
		t.Errorf("result = %+v", res)
	}
	frames, _ := filepath.Glob(filepath.Join(out, "[0-9][0-9][0-9][0-9]_*.png"))
	states, _ := filepath.Glob(filepath.Join(out, "state_*.json"))
	if len(frames) != 2 || len(states) != 2 {
		t.Errorf("frames %v, states %v", frames, states)
	}

	if _, err := os.Stat(filepath.Join(out, "sandbox", "guest")); !os.IsNotExist(err) {
		t.Errorf("the guest binary is still in the sandbox after the run (err %v)", err)
	}

	check := exec.Command(bin, "check")
	check.Dir = example
	if b, err := check.CombinedOutput(); err != nil {
		t.Fatalf("vmtest check: %v\n%s", err, b)
	}
}
