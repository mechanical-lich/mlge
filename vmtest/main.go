package vmtest

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const usageText = `usage:
  vmtest run [flags] SCRIPT      play a script, write frames to <out>/<script>/<label>/
  vmtest targets [flags] SCRIPT  play a script, then list every target name resolvable at its end
  vmtest diff [flags] SCRIPT A B compare two labelled runs of a script (or: diff DIR_A DIR_B)
  vmtest check [-repo DIR]       prove release builds of the guest carry no vmtest code

Run it from the game's module (go tool vmtest) so host and guest share one
Ebiten. Configuration is the repository's vmtest.json; see mlge docs/vmtest.md.`

// errUsage makes Main print usage and return 2.
var errUsage = errors.New("usage")

func usage() { panic(errUsage) }

// Main is the vmtest command: it runs args (without the program name) and
// returns the exit status. ebiten.RunGame needs the main goroutine, so call
// it from main.
func Main(args []string) (code int) {
	defer func() {
		if r := recover(); r != nil {
			if r != errUsage {
				panic(r)
			}
			fmt.Fprintln(os.Stderr, usageText)
			code = 2
		}
	}()
	if len(args) < 1 {
		usage()
	}
	switch args[0] {
	case "run":
		return cmdRun(args[1:])
	case "targets":
		return cmdTargets(args[1:])
	case "diff":
		return cmdDiff(args[1:])
	case "check":
		return cmdCheck(args[1:])
	case "-h", "-help", "--help", "help":
		fmt.Println(usageText)
		return 0
	}
	usage()
	return 2
}

// runFlags are shared by run and targets.
type runFlags struct {
	label      string
	out        string
	frameEvery int
	full       bool
	record     bool
	repo       string
	cfg        Config
}

func (f *runFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&f.label, "label", "", "run label (default: short git hash)")
	fs.StringVar(&f.out, "out", "", "output directory (default <out>/<script>/<label>, out from vmtest.json)")
	fs.IntVar(&f.frameEvery, "frame-every", -1, "render a discarded frame every N ticks of a wait (1 = real-play pacing)")
	fs.BoolVar(&f.record, "record", false, "also write every rendered frame of the run to <out>/rec/NNNNNN.png (a frame per tick unless -frame-every says otherwise), for a video")
	fs.BoolVar(&f.full, "full", false, "write frames at physical size instead of the logical screen size")
	fs.StringVar(&f.repo, "repo", ".", "repository root (holds vmtest.json)")
}

// parse parses args and loads the repository's config.
func (f *runFlags) parse(fs *flag.FlagSet, args []string) error {
	f.register(fs)
	fs.Parse(args)
	if fs.NArg() != 1 {
		usage()
	}
	var err error
	f.cfg, err = LoadConfig(f.repo)
	return err
}

// scriptPath resolves a script name or path.
func scriptPath(repo string, cfg Config, arg string) string {
	if strings.HasSuffix(arg, ".jsonl") || strings.ContainsRune(arg, filepath.Separator) {
		return arg
	}
	return filepath.Join(repo, cfg.Scripts, arg+".jsonl")
}

func gitLabel(repo string) string {
	out, err := exec.Command("git", "-C", repo, "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return "run"
	}
	return strings.TrimSpace(string(out))
}

func cmdRun(args []string) int {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	var f runFlags
	if err := f.parse(fs, args); err != nil {
		fmt.Fprintln(os.Stderr, "vmtest:", err)
		return 1
	}
	res, err := play(f, fs.Arg(0), nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "vmtest:", err)
	}
	if res != nil {
		fmt.Printf("%s: %s  (%s)\n", res.Script, map[bool]string{true: "PASS", false: "FAIL"}[res.OK], res.Dir)
	}
	if err != nil || res == nil || !res.OK {
		return 1
	}
	return 0
}

func cmdTargets(args []string) int {
	fs := flag.NewFlagSet("targets", flag.ExitOnError)
	var f runFlags
	if err := f.parse(fs, args); err != nil {
		fmt.Fprintln(os.Stderr, "vmtest:", err)
		return 1
	}
	if f.label == "" {
		f.label = "targets"
	}
	var names []string
	res, err := play(f, fs.Arg(0), func(s Session) error {
		var err error
		names, err = s.Targets()
		return err
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "vmtest:", err)
		return 1
	}
	if !res.OK {
		fmt.Fprintf(os.Stderr, "vmtest: script failed: %s\n", res.Error)
		return 1
	}
	for _, n := range names {
		fmt.Println(n)
	}
	return 0
}

func cmdDiff(args []string) int {
	fs := flag.NewFlagSet("diff", flag.ExitOnError)
	threshold := fs.Float64("threshold", 0.2, "changed-pixel percentage that counts as different")
	tol := fs.Int("tol", 8, "per-channel tolerance")
	ignore := fs.String("ignore", "", "state keys to ignore, comma separated (default vmtest.json's ignore_state_keys)")
	repo := fs.String("repo", ".", "repository root (holds vmtest.json)")
	fs.Parse(args)
	cfg, err := LoadConfig(*repo)
	if err != nil {
		fmt.Fprintln(os.Stderr, "vmtest:", err)
		return 2
	}
	keys := cfg.IgnoreStateKeys
	if *ignore != "" {
		keys = strings.Split(*ignore, ",")
	}
	var a, b string
	switch fs.NArg() {
	case 2: // two directories
		a, b = fs.Arg(0), fs.Arg(1)
	case 3: // script and two labels
		name := fs.Arg(0)
		if sc, err := ParseFile(scriptPath(*repo, cfg, name)); err == nil && sc.Header.Name != "" {
			name = sc.Header.Name
		}
		a = filepath.Join(*repo, cfg.Out, name, fs.Arg(1))
		b = filepath.Join(*repo, cfg.Out, name, fs.Arg(2))
	default:
		usage()
	}
	rep, err := CompareRuns(a, b, DiffOptions{
		Threshold: *threshold, Tolerance: *tol, DiffDir: b, IgnoreKeys: keys,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "vmtest:", err)
		return 2
	}
	fmt.Printf("A: %s\nB: %s\n\n%s", a, b, rep.Format(*threshold))
	if rep.Failed() {
		fmt.Printf("\nDIFFERENT (diff_<frame>.png written to %s)\n", b)
		return 1
	}
	fmt.Println("\nSAME within threshold")
	return 0
}
