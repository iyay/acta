package doctor

import (
	"os"
	"path/filepath"
	"time"
)

// staleLockAge is how old git's maintenance lock may get before doctor
// calls it stuck. A real maintenance run is done long before this.
const staleLockAge = time.Hour

// checkGitLock warns about a maintenance lock left behind by a git that
// was killed. While it is there, git skips its auto gc without a word and
// loose objects pile up. It only warns: git still works. It never removes
// the lock, since a git that is running right now may hold it.
func checkGitLock(e Env) Result {
	r := Result{Name: "git lock", Level: OK, Msg: "no stuck maintenance lock"}
	lock := filepath.Join(e.GitDir, "objects", "maintenance.lock")
	fi, err := os.Stat(lock)
	if err != nil || time.Since(fi.ModTime()) < staleLockAge {
		return r
	}
	r.Level = Warn
	r.Msg = "git maintenance lock stuck since " + fi.ModTime().Format("2006-01-02") + "; git skips auto gc while it is there"
	// Quotes keep the command whole when the repo path has a space.
	r.Fix = "when no other git command runs: rm '" + lock + "' && git gc"
	return r
}
