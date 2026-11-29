package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/iyay/acta/internal/board"
	"github.com/iyay/acta/internal/config"
	"github.com/iyay/acta/internal/doctor"
	"github.com/iyay/acta/internal/gitc"
	"github.com/iyay/acta/internal/hook"
	"github.com/iyay/acta/internal/theme"
	"github.com/iyay/acta/internal/wiki"
	"github.com/iyay/acta/internal/worktrees"
	"github.com/iyay/acta/plugin"
)

var doctorUsage = usageLine("doctor")

// The clashes list names plugins that overlap acta and pull an agent two ways.
// It lives in the plugin folder, which an installed binary does not carry,
// so --known names it.

func cmdDoctor(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fix := fs.Bool("fix", false, "fix repo problems (.acta folder, .gitignore, wiki check record)")
	known := fs.String("known", "", "file listing plugins that overlap acta")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		fmt.Fprintln(stderr, doctorUsage)
		return exitBadInput
	}
	e := doctorEnv(*known, true)
	if *fix {
		// A file that was dirty before --fix touched it holds lines that are
		// the user's own, and those are not ours to commit. A status git
		// cannot read means dirty cannot be told from clean, so the err
		// travels with it into skipReason instead of being dropped.
		dirty, dirtyErr := false, error(nil)
		for _, f := range []string{
			filepath.Join(e.ActaRoot, ".gitignore"),
			filepath.Join(e.RepoRoot, ".gitattributes"),
			filepath.Join(e.ActaRoot, "wiki", wiki.CheckedFile),
		} {
			d, err := gitc.IsDirty(e.RepoRoot, f)
			dirty, dirtyErr = dirty || d, errors.Join(dirtyErr, err)
		}
		paths, err := doctor.Fix(e)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return exitOther
		}
		if len(paths) > 0 {
			// A commit that does not happen is worth saying, but the report
			// below is the answer the user asked for.
			if reason := skipReason(e, dirty, dirtyErr); reason != "" {
				fmt.Fprintln(stderr, "fixed, not committed:", reason)
			} else if r := gitc.CommitPaths(e.RepoRoot, paths, "chore: doctor fix"); !r.Committed {
				fmt.Fprintln(stderr, "fixed, not committed:", r.Reason)
			}
			fmt.Fprintf(stdout, "fixed repo: %s\n", strings.Join(paths, ", "))
		}
	}
	rs := doctor.Run(e)
	fmt.Fprint(stdout, doctor.Format(rs))
	if doctor.Failed(rs) {
		return 1
	}
	return exitOK
}

// setupDoctorEnv is the Env acta setup checks with. It skips the stray
// check, which runs git status in every idle worktree.
func setupDoctorEnv() doctor.Env { return doctorEnv("", false) }

// doctorEnv reads everything the checks need. A repo that cannot be read
// leaves RepoRoot empty, which makes the repo check skip instead of guess.
// A config that does not parse is carried as ConfigErr, so the repo check
// can report it instead of hiding it behind a skip.
func doctorEnv(known string, strays bool) doctor.Env {
	e := doctor.Env{Home: homeDir(), ClaudeDir: hook.ClaudeDir(), KnownFile: known, AutoCommit: true, SkipStrays: !strays}
	e.CodexDir = codexDir(e.Home)
	if e.KnownFile == "" {
		e.KnownFile = linkedKnownFile(e.Home)
	}
	if cwd, err := os.Getwd(); err == nil {
		cfg, err := config.Load(cwd, "")
		switch {
		case err != nil:
			e.ConfigErr = err
		case cfg.IsGit:
			e.RepoRoot, e.ActaRoot, e.AutoCommit = cfg.RepoRoot, cfg.Root, cfg.AutoCommit
			e.SchemaProblems = schemaProblems(cfg)
			// The common dir, so a run from a worktree finds the main repo's lock.
			e.GitDir, _ = gitc.CommonDir(cfg.RepoRoot)
			// The stray check runs git status in every idle worktree, so only
			// acta doctor pays for it; acta setup skips it.
			if strays {
				e.CleanStrays, e.DirtyStrays = strayWorktrees(cfg)
			}
		}
	}
	if p, err := os.Executable(); err == nil {
		e.Binary, e.Version = p, buildVersion()
	}
	e.Build = "full"
	if Variant == "cli" {
		e.Build = "cli (no TUI)"
	}
	v, exists, _ := config.ResolveUser()
	e.Voice, e.VoiceExists = v, exists
	// Load the theme the voice file names, so the check reports the same
	// error the TUI will hit.
	_, e.ThemeErr = theme.Load(e.Voice.Theme)
	return e
}

// schemaProblems names every board file that opted in to the body schema and
// lost a section. Doctor only prints the list, so the reading lives here. A
// board that cannot load adds nothing, because the repo check already covers
// a broken repo.
func schemaProblems(cfg config.Config) []string {
	b, err := board.Load(cfg)
	if err != nil {
		return nil
	}
	var out []string
	for _, it := range b.Items {
		switch it.Kind {
		case board.KindTask, board.KindDebtItem:
			continue // a task and a debt line have no sections of their own
		}
		if it.Legacy {
			continue
		}
		raw, err := os.ReadFile(it.Path)
		if err != nil {
			continue // an item read from a branch that is not checked out
		}
		d := board.Parse(raw)
		if !board.HasSchema(d.Front) {
			continue // an old file, left as it is
		}
		for _, p := range board.CheckBody(it.Kind, d.Body) {
			out = append(out, string(it.Kind)+" "+filepath.Base(it.Path)+": "+p)
		}
	}
	sort.Strings(out)
	return out
}

// skipReason says why --fix will not commit, or "" when it will. The rules
// are the ones the other write commands follow: auto_commit off means the
// user wants nothing committed, and a file that was already dirty holds
// their own changes, which are not ours to commit. A status git cannot read
// means dirty cannot be told from clean, so no commit either.
func skipReason(e doctor.Env, dirty bool, dirtyErr error) string {
	switch {
	case !e.AutoCommit:
		return "auto_commit is off"
	case dirtyErr != nil:
		return "cannot read git status: " + dirtyErr.Error()
	case dirty:
		return "file had other uncommitted changes"
	}
	return ""
}

// linkedKnownFile finds the list of plugins that overlap acta inside the plugin
// folder omp links, so the conflicts check works without a flag. A missing link
// gives "", and the check then skips.
func linkedKnownFile(home string) string {
	link := filepath.Join(home, ".omp", "plugins", "node_modules", "acta")
	dir := link
	if target, err := os.Readlink(link); err == nil {
		dir = target
	}
	p := filepath.Join(dir, "hooks", "workflow-plugins.txt")
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

// homeDir is the user home, or "" when the system cannot say. Every path
// under it is then simply missing, which the checks already handle.
// codexDir is the folder Codex keeps its config in, or "" when codex is not on
// PATH, so a user without Codex gets no check for it.
func codexDir(home string) string {
	if _, err := exec.LookPath("codex"); err != nil {
		return ""
	}
	if d := os.Getenv("CODEX_HOME"); d != "" {
		return d
	}
	return filepath.Join(home, ".codex")
}

func homeDir() string {
	home, _ := os.UserHomeDir()
	return home
}

// tuiVersionFor is the version text the TUI header shows: v plus a real
// version, or the bare fallback text when there is none to show.
func tuiVersionFor(version string) string {
	if version == "dev" {
		return "dev"
	}
	return "v" + version
}

// tuiVersion is the version text the TUI header shows, so the board footer
// never shows a Go pseudo-version.
func tuiVersion() string {
	return tuiVersionFor(plugin.Version())
}

// buildVersion is the plugin version, with the commit appended when the
// build stamped one, so a stale binary is easy to name.
func buildVersion() string {
	version := plugin.Version()
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return version
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" && s.Value != "" {
			version += " (" + s.Value + ")"
		}
	}
	return version
}

// strayWorktrees gives the paths of the strays in cfg's repo. Clean and
// missing ones come apart from dirty ones. A board or git that cannot be
// read gives none: doctor reports what it can see.
func strayWorktrees(cfg config.Config) (clean, dirty []string) {
	b, err := board.Load(cfg)
	if err != nil {
		return nil, nil
	}
	list, err := worktrees.List(cfg.RepoRoot, planList(b), time.Now())
	if err != nil {
		return nil, nil
	}
	for _, e := range list {
		switch e.State {
		case worktrees.StateClean, worktrees.StateMissing:
			clean = append(clean, e.Path)
		case worktrees.StateDirty:
			dirty = append(dirty, e.Path)
		}
	}
	return clean, dirty
}
