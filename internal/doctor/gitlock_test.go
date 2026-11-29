package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Every state of git's maintenance lock. A stale lock only warns: git still
// works, it just never packs, so it must not fail the run.
func TestDoctorGitLock(t *testing.T) {
	cases := []struct {
		name  string
		age   time.Duration // 0 means no lock file
		level Level
	}{
		{"no lock", 0, OK},
		{"fresh lock", time.Minute, OK},
		{"stale lock", 2 * time.Hour, Warn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := env(t)
			e.GitDir = filepath.Join(e.RepoRoot, ".git")
			lock := filepath.Join(e.GitDir, "objects", "maintenance.lock")
			if tc.age > 0 {
				if err := os.WriteFile(lock, nil, 0o644); err != nil {
					t.Fatal(err)
				}
				when := time.Now().Add(-tc.age)
				if err := os.Chtimes(lock, when, when); err != nil {
					t.Fatal(err)
				}
			}
			got := byName(Run(e), "git lock")
			if got.Level != tc.level {
				t.Fatalf("level %q want %q: %+v", got.Level, tc.level, got)
			}
			if tc.level == Warn {
				day := time.Now().Add(-tc.age).Format("2006-01-02")
				if !strings.Contains(got.Msg, day) || !strings.Contains(got.Msg, "gc") {
					t.Fatalf("msg %q should name the lock date and gc", got.Msg)
				}
				if !strings.Contains(got.Fix, "rm '"+lock+"'") || !strings.Contains(got.Fix, "git gc") {
					t.Fatalf("fix %q should remove %s and run git gc", got.Fix, lock)
				}
			}
		})
	}
}

// Outside a git repo there is no lock to judge, so no line.
func TestDoctorGitLockOutsideRepo(t *testing.T) {
	if got := byName(Run(env(t)), "git lock"); got.Name != "" {
		t.Fatalf("git lock line with no GitDir: %+v", got)
	}
}
