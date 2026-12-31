package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/diag"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/tui"
	"github.com/sss7526/morse/internal/update"
)

// latestURL is where the update check asks for the newest release. Tests
// replace it.
var latestURL = update.LatestURL

// errBinding stands in the log for a refused key binding.
var errBinding = errors.New("a key binding was refused")

// runProgram runs the TUI, without a renderer where it writes for a screen
// reader. Tests replace it.
var runProgram = func(cfg *tui.Config) error {
	if cfg.Say != nil {
		in, done, err := keyboard()
		if err != nil {
			return err
		}
		defer done()
		return withRawInput(in, os.Stdout, func() error {
			_, err := tea.NewProgram(tui.New(cfg), tea.WithoutRenderer(), tea.WithInput(in)).Run()
			return err
		})
	}
	return withoutTabs(os.Stdin, func() error {
		_, err := tea.NewProgram(tui.New(cfg)).Run()
		return err
	})
}

type trainConfig struct {
	flags    *settingFlags
	latency  time.Duration
	dataPath string
	// logPath is the diagnostic log's file, or "" for no log.
	logPath string
	// screenReader is the -screen-reader flag, or nil when the command line
	// lacks it.
	screenReader *bool
	// hold keeps the terminal window that an icon opened, so that the learner
	// can read an error in it.
	hold bool
}

// speaks reports whether the trainer writes for a screen reader: as the flag
// says, else because the environment variable ACCESSIBLE is set, else as saved.
func (c trainConfig) speaks(saved bool) bool {
	if c.screenReader != nil {
		return *c.screenReader
	}
	return accessible() || saved
}

func accessible() bool { return os.Getenv("ACCESSIBLE") != "" }

func parseTrain(args []string, stderr io.Writer) (trainConfig, error) {
	var cfg trainConfig
	fs := flag.NewFlagSet("train", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintf(stderr, "usage: morse [train] [flags]\n\n%s\n\nflags:\n", settingsUsage)
		fs.PrintDefaults()
	}
	sf := addSettingFlags(fs, true)
	latency := addLatencyFlag(fs)
	dataPath := addDataFlag(fs)
	fs.StringVar(&cfg.logPath, "log", "", "append a diagnostic log to `file`, to attach to a bug report")
	fs.BoolVar(&cfg.hold, "hold", false, "wait for Enter after an error, for a window that closes with morse")
	screenReader := fs.Bool("screen-reader", false,
		"write lines for a screen reader in place of the screens, as the environment variable ACCESSIBLE does")
	if err := parseFlags(fs, args); err != nil {
		return cfg, err
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "screen-reader" {
			cfg.screenReader = screenReader
		}
	})
	cfg.latency = *latency
	if fs.NArg() > 0 {
		return cfg, usageError{fmt.Errorf("unexpected argument %q", fs.Arg(0)), fs.Usage}
	}
	cfg.flags = sf
	var err error
	cfg.dataPath, err = dataPath()
	return cfg, err
}

func train(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseTrain(args, stderr)
	var code int
	if err != nil {
		code = argFailure(stderr, "morse", err)
	} else {
		code = trainParsed(cfg, stdout, stderr)
	}
	if cfg.hold && code != 0 {
		_, _ = fmt.Fprint(stderr, "Press Enter to close.")
		_, _ = bufio.NewReader(stdin).ReadString('\n')
	}
	return code
}

func trainParsed(cfg trainConfig, stdout, stderr io.Writer) int {
	log, err := openLog(cfg.logPath)
	if err != nil {
		return failure(stderr, "morse", err, 1)
	}
	defer func() { _ = log.Close() }()
	log.Record("start", "began", time.Now().Format(time.RFC3339), "version", resolveVersion(version, debug.ReadBuildInfo),
		"os", runtime.GOOS, "arch", runtime.GOARCH, "go", runtime.Version(), "flags", cfg.flags.given())
	return trainLogged(cfg, log, stdout, stderr)
}

// openLog opens the diagnostic log at path, or returns nil, which records
// nothing, for no path.
func openLog(path string) (*diag.Log, error) {
	if path == "" {
		return nil, nil
	}
	return diag.Open(path, time.Now)
}

// trainLogged runs the trainer and records in log what it starts with and what
// stops it.
func trainLogged(cfg trainConfig, log *diag.Log, stdout, stderr io.Writer) int {
	stopped := func(err error) error {
		log.Record("error", "in", "start", "err", err)
		return err
	}
	opening := time.Now()
	// notices holds the warnings the menu shows at start, or stderr when the
	// trainer stops before it.
	var notices []string
	menu := false
	defer func() {
		if !menu {
			for _, n := range notices {
				_, _ = fmt.Fprintln(stderr, "morse:", n)
			}
		}
	}()
	unlock, warning, err := lock(cfg.dataPath)
	if err != nil {
		return failure(stderr, "morse", stopped(err), 1)
	}
	defer unlock()
	if warning != "" {
		log.Record("error", "in", "lock", "err", warning)
		notices = append(notices, warning)
	}
	db, err := store.Open(cfg.dataPath)
	if err != nil {
		return openFailure(stderr, "morse", cfg.dataPath, stopped(err))
	}
	defer func() { _ = db.Close() }()
	saved, warning, err := savedSettings(db)
	if err != nil {
		return openFailure(stderr, "morse", cfg.dataPath, stopped(err))
	}
	if warning != "" {
		// The warning can quote a callsign.
		log.Record("error", "in", "settings", "err", store.ErrSettings)
		notices = append(notices, warning)
	}
	settings, err := cfg.flags.over(saved)
	if err != nil {
		noted := err
		if _, ok := errors.AsType[*store.BindingError](err); ok {
			noted = errBinding // err quotes the key.
		}
		_ = stopped(noted)
		return argFailure(stderr, "morse", err)
	}
	progress, err := db.Load()
	if err != nil {
		return openFailure(stderr, "morse", cfg.dataPath, stopped(err))
	}
	log.Record("data", "took", time.Since(opening), "courses", len(progress.Courses))
	tone := audio.Tone{Frequency: settings.Tone, Volume: settings.Volume, Ramp: audio.DefaultRamp}
	synth, err := audio.NewSynth(sampleRate, tone)
	if err != nil {
		return failure(stderr, "morse", stopped(err), 2)
	}

	c := tui.Config{
		Settings: settings,
		Saved:    saved,
		Progress: progress,
		Store:    db,
		Notice:   strings.Join(notices, "\n"),
		Log:      log,
	}
	c.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) // #nosec G404 -- drill order needs no cryptographic randomness.
	c.Now = time.Now
	if cfg.speaks(saved.ScreenReader) {
		// Orca speaks a line that starts with its line break and leaves the cursor
		// at its end, and misses one that ends with the break.
		c.SayAlways = accessible()
		c.Say = func(line string) { _, _ = fmt.Fprint(stdout, "\r\n"+line) }
	}
	checker := update.Checker{
		Version: resolveVersion(version, debug.ReadBuildInfo), URL: latestURL, Now: time.Now,
		Load: db.UpdateCheck, Save: db.SaveUpdateCheck,
		Failed: func(err error) { log.Record("error", "in", "update check", "err", err) },
	}
	c.NewerRelease, c.ReleasePage = checker.Newer, update.PageURL

	render := synth.Render
	if log != nil {
		c.Meter = diag.NewMeter(synth.Render, time.Now)
		render = c.Meter.Render
	}
	sound := reopener{render: render, latency: cfg.latency, meter: c.Meter}
	defer sound.close()
	c.OpenSound = func() (tui.Sounder, tui.Output, error) {
		stream, err := sound.open()
		return synth, stream, err
	}
	if s, o, err := c.OpenSound(); err != nil {
		c.SoundError = err
		log.Record("error", "in", "sound", "err", err)
	} else {
		log.Record("sound", "requested", cfg.latency, "rate", sampleRate)
		c.Sound, c.Output = s, o
	}

	menu = true
	err = runProgram(&c)
	if c.Say != nil {
		_, _ = fmt.Fprint(stdout, "\r\n")
	}
	if err != nil {
		log.Record("error", "in", "program", "err", err)
		return failure(stderr, "morse", err, 1)
	}
	log.Record("quit")
	return 0
}
