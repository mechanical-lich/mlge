package vmtest

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ServerSymbol is the guest sidecar's entry point. Release binaries must not
// contain it; guest binaries that use package guest must.
const ServerSymbol = "github.com/mechanical-lich/mlge/vmtest/guest.startServer"

// ForbiddenDeps are packages a release (untagged) build of the guest must not
// depend on. Package vmtest/guest itself is allowed: untagged, it is a stub.
var ForbiddenDeps = []string{
	"github.com/hajimehoshi/ebiten/v2/exp/vmhost",
	"github.com/mechanical-lich/mlge/vmtest",
	"github.com/mechanical-lich/mlge/vmtest/proto",
	"github.com/mechanical-lich/mlge/vmtest/guest/minuitarget",
}

const guestPkg = "github.com/mechanical-lich/mlge/vmtest/guest"

// Check proves release builds of cfg.Guest carry no vmtest code: the untagged
// package graph has none of ForbiddenDeps, and the untagged binary has
// neither ServerSymbol nor any cfg.CheckSymbols, while the tagged binary has
// every symbol it should (ServerSymbol when it uses package guest, and
// cfg.CheckSymbols), so the check can fail. Binaries are left in binDir.
func Check(repo string, cfg Config, binDir string) error {
	deps, err := goList(repo, cfg.Guest, "")
	if err != nil {
		return err
	}
	var bad []string
	for _, d := range ForbiddenDeps {
		if deps[d] {
			bad = append(bad, d)
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("release build of %s depends on %s", cfg.Guest, strings.Join(bad, ", "))
	}
	tagged, err := goList(repo, cfg.Guest, GuestTag)
	if err != nil {
		return err
	}
	syms := append([]string(nil), cfg.CheckSymbols...)
	if tagged[guestPkg] {
		syms = append(syms, ServerSymbol)
	}
	if len(syms) == 0 {
		return errors.New("nothing to check: the guest does not use mlge/vmtest/guest and vmtest.json has no check_symbols")
	}
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return err
	}
	rel, _ := filepath.Abs(filepath.Join(binDir, "release"))
	gst, _ := filepath.Abs(filepath.Join(binDir, "guest"))
	if err := goBuild(repo, cfg.Guest, "", rel); err != nil {
		return err
	}
	if err := goBuild(repo, cfg.Guest, GuestTag, gst); err != nil {
		return err
	}
	relSyms, err := nm(repo, rel)
	if err != nil {
		return err
	}
	gstSyms, err := nm(repo, gst)
	if err != nil {
		return err
	}
	for _, s := range syms {
		if strings.Contains(relSyms, s) {
			return fmt.Errorf("release binary contains %s", s)
		}
		if !strings.Contains(gstSyms, s) {
			return fmt.Errorf("guest binary lacks %s, so this check proves nothing", s)
		}
	}
	return nil
}

func goList(repo, pkg, tags string) (map[string]bool, error) {
	args := []string{"list", "-deps"}
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	cmd := exec.Command("go", append(args, pkg)...)
	cmd.Dir = repo
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list %s: %v\n%s", pkg, err, stderr.String())
	}
	deps := map[string]bool{}
	for _, l := range strings.Fields(string(out)) {
		deps[l] = true
	}
	return deps, nil
}

func goBuild(repo, pkg, tags, bin string) error {
	args := []string{"build", "-o", bin}
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	cmd := exec.Command("go", append(args, pkg)...)
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("go build %s: %v\n%s", pkg, err, out)
	}
	return nil
}

func nm(repo, bin string) (string, error) {
	cmd := exec.Command("go", "tool", "nm", bin)
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go tool nm %s: %v", bin, err)
	}
	return string(out), nil
}

func cmdCheck(args []string) int {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	repo := fs.String("repo", ".", "repository root (holds vmtest.json)")
	fs.Parse(args)
	if fs.NArg() != 0 {
		usage()
	}
	cfg, err := LoadConfig(*repo)
	if err != nil {
		fmt.Fprintln(os.Stderr, "vmtest check:", err)
		return 1
	}
	if err := Check(*repo, cfg, filepath.Join(*repo, cfg.Out, ".bin")); err != nil {
		fmt.Fprintln(os.Stderr, "vmtest check:", err)
		return 1
	}
	fmt.Println("vmtest check: ok (release binary has no guest code; guest binary has it)")
	return 0
}
