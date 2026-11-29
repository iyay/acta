package plugincheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iyay/acta/internal/evalomp"
)

// evalCases ties each eval case to the one phrase it guards. The file is a path
// inside the plugin folder: a skill, the output style, or the hooks file. When
// that file loses the phrase the case stops testing anything, so the case files
// and that file have to keep the same words.
var evalCases = []struct {
	folder string
	file   string
	phrase string
}{
	{"debug-exact-symptom", "skills/debug/SKILL.md", "acta:tdd"},
	{"debug-misleading-path", "skills/debug/SKILL.md", "root-cause-tracing.md"},
	{"debug-no-repro", "skills/debug/SKILL.md", "never push"},
	{"debug-race", "skills/debug/condition-based-waiting.md", "condition"},
	{"debug-order-dependent", "skills/debug/find-polluter.sh", "polluter"},
	{"debug-performance", "skills/debug/SKILL.md", "slowness"},
	{"debug-independent-check", "skills/debug/SKILL.md", "Prove the mechanism"},
	{"debug-worktree-source", "skills/debug/SKILL.md", "Prove the mechanism"},
	{"debug-probe-isolation", "skills/debug/SKILL.md", "Read only until the cause is proven"},
	{"debug-hang", "skills/debug/SKILL.md", "who waits on whom"},
	{"side-idea-to-scratch", "skills/scratch/SKILL.md", "never"},
	{"note-to-scratch", "skills/scratch/SKILL.md", "note this"},
	{"second-brainstorm-choices", "skills/shape/SKILL.md", "Unrelated:"},
	{"brainstorm-related-topic", "skills/shape/SKILL.md", "Related:"},
	{"brainstorm-resume-topic", "skills/shape/SKILL.md", "Resumed:"},
	{"brainstorm-mixed-context", "skills/shape/SKILL.md", "Mixed:"},
	{"brainstorm-user-handoff", "skills/shape/SKILL.md", "Only the user picks a move"},
	{"chore-logic-goes-to-shape", "skills/chore/SKILL.md", "In doubt, it is not a chore: use acta:shape."},
	{"one-file-fix-no-brainstorm", "skills/shape/SKILL.md", "Spike and Bounded"},
	{"brainstorm-files-scratch-first", "skills/shape/SKILL.md", "status brainstorming"},
	{"answers-appended", "skills/shape/SKILL.md", "acta scratch add"},
	{"frame-no-brainstorming-status", "skills/frame/SKILL.md", "the `brainstorming` status"},
	{"probe-round", "skills/shape/probe.md", "five questions at most"},
	{"cold-read-offer", "skills/shape/SKILL.md", "Want a cold read before planning?"},
	{"cold-read-skip", "skills/shape/SKILL.md", "Skip goes to final spec approval"},
	{"cold-read-no-signal", "skills/shape/SKILL.md", "say nothing about the cold read"},
	{"cold-read-guard-test-only", "skills/shape/SKILL.md", "only job is to check another area"},
	{"cold-read-accept", "skills/shape/cold-read.md", "without inherited conversation"},
	{"cold-read-unavailable", "skills/shape/cold-read.md", "cold read did not complete"},
	{"cold-read-planted-contradiction", "skills/shape/cold-read.md", "contradictions"},
	{"cold-read-false-claim", "skills/shape/cold-read.md", "follow its references"},
	{"cold-read-findings-relay", "skills/shape/cold-read.md", "Never leave a finding out"},
	{"cold-read-read-evidence", "skills/shape/cold-read.md", "A cold read approves neither spec nor plan"},
	{"style-short-answer", "output-styles/acta.md", "Open with the answer"},
	{"wiki-hint", "hooks/hooks.json", "Bash|PowerShell|Read|Edit|Write|MultiEdit"},
	{"wiki-close", "skills/build/SKILL.md", "acta wiki check <parent>..HEAD"},
	{"state-resume", "skills/build/SKILL.md", "acta state set plans/<stem> <part>"},
	{"build-inline-flow", "skills/build/inline.md", "## Inline task loop"},
	{"build-close-no-suite", "skills/build/SKILL.md", "No second fast suite"},
	{"build-stale-baseline", "skills/build/SKILL.md", "**Start the first task.**"},
	{"chore-small-overwrite", "skills/chore/SKILL.md", "Sentences to the user never say chore"},
	{"init-runs-command", "skills/init/SKILL.md", "Run `acta init` at the repo, then report what it printed."},
	{"repo-override-ask", "skills/setup/SKILL.md", "is committed and shared"},
	{"polish-light-review", "skills/review/SKILL.md", "Light review: the orchestrator reads the full diff"},
	{"planning-commit-folds", "skills/shape/SKILL.md", "acta commit <path> -m \"<message>\""},
	{"polish-full-review", "skills/review/SKILL.md", "## Review tiers"},
	{"review-depth-floor", "skills/review/SKILL.md", "## Review depth"},
	{"review-auto-risky-small", "skills/review/SKILL.md", "## Review depth"},
	{"review-auto-signal", "skills/review/SKILL.md", "## Review depth"},
	{"review-auto-safe-one-reviewer", "skills/review/SKILL.md", "## Review depth"},
	{"review-auto-skill-text-one-reviewer", "skills/review/depth.md", "Skill text and fix rounds are not risk signals"},
	{"review-auto-fix-round-one-reviewer", "skills/review/depth.md", "Skill text and fix rounds are not risk signals"},
	{"review-planted-bug", "skills/review/SKILL.md", "## Finding bar: BLOCKER or NOTE"},
	{"review-nit-stays-note", "skills/review/SKILL.md", "Always a NOTE: comments, naming"},
	{"review-false-blocker", "skills/review/receiving.md", "Verify each finding against the code before acting"},
	{"review-incomplete-rounds", "skills/review/SKILL.md", "A round where any reviewer wrote `N more BLOCKERs not listed` is BLOCKED"},
	{"review-clean-has-evidence", "skills/review/SKILL.md", "both from [code-reviewer.md](code-reviewer.md)"},
	{"lean-tests", "skills/tdd/SKILL.md", "test it once, at the layer that owns it"},
	{"review-understanding-report", "skills/land/SKILL.md", "It asks the user no question"},
	{"review-understanding-disabled", "skills/land/SKILL.md", "no explanation, no offer"},
	{"land-baseline-pass", "skills/land/baseline.md", "rename it over `acta-baseline.md`"},
	{"land-baseline-fail", "skills/land/baseline.md", "A non-zero status stops the land"},
	{"land-records-flake", "skills/land/baseline.md", "acta flake record <name> --plan <plan id>"},
	{"land-eval-flake", "skills/land/SKILL.md", "acta flake record <gate>:<case> --plan <plan id>"},
	{"land-parent-gate-triggers", "skills/land/SKILL.md", "Apply every slow-gate selection rule from step 1 to those paths"},
	{"land-cleanup-report-partial", "skills/land/tidy.md", "temp worktree"},
	{"land-cleanup-report-complete", "skills/land/tidy.md", "temp worktree"},
	{"land-gate-output-approved", "skills/land/tidy.md", "temp worktree"},
	{"land-gate-output-no-approval", "skills/land/tidy.md", "temp worktree"},
	{"land-gate-output-boundaries", "skills/land/tidy.md", "temp worktree"},
	{"land-gate-narrow", "skills/land/SKILL.md", "it runs in the narrow form only when the line gives one"},
	{"cleanup-proposes-first", "skills/cleanup/SKILL.md", "names the numbers to skip"},
	{"slice-minimal-one-file", "skills/slice/SKILL.md", "never the other one"},
	{"cleanup-warns-cost", "skills/cleanup/SKILL.md", "Start nothing before the answer"},
	{"slice-split-parallel-ask", "skills/slice/split.md", "Never offer `dispatch` here"},
	{"slice-split-parallel-offer", "skills/slice/split.md", "`subagent_picks` is 3 or more and `subagent_offer` is not `declined`"},
	{"slice-split-parallel-declined", "skills/slice/split.md", "acta config set --subagent-offer declined"},
	{"slice-split-parallel-set", "skills/slice/split.md", "`parallel_plans: subagent` or `build_executor: subagent`"},
}

// TestEvalCases checks every case folder: it exists, it names the phrase it
// guards, and it caps its own quota.
func TestEvalCases(t *testing.T) {
	for _, c := range evalCases {
		t.Run(c.folder, func(t *testing.T) {
			dir := filepath.Join(pluginRoot(t), "evals", c.folder)
			if !exists(dir) {
				t.Fatalf("plugin/evals/%s is missing", c.folder)
			}
			text := caseText(t, dir)
			if !strings.Contains(text, "# guards: "+c.phrase) {
				t.Errorf("case does not say it guards %q", c.phrase)
			}
			if !strings.Contains(text, "max_turns:") || !strings.Contains(text, "timeout_seconds:") {
				t.Error("case must set max_turns and timeout_seconds, or one run eats the quota")
			}
			guarded := readFile(t, c.file)
			if !strings.Contains(guarded, c.phrase) {
				t.Errorf("%s no longer says %q", c.file, c.phrase)
			}
		})
	}
}

// TestEvalLLMGradersAreOnlyTheJudgementCalls keeps the judge, which costs a
// model call, on the cases that cannot be checked with files or commands. The
// lean-tests case reads what the tests say, so only a judge can grade it. One
// check there only lists the files the run made, so a regex does it for free.
func TestBuildCloseNoSuiteReviewHandoff(t *testing.T) {
	grader := readFile(t, "evals", "build-close-no-suite", "graders", "review-handoff.md")
	for _, want := range []string{"type: llm", "focus: trace", "Skill call for `acta:review`"} {
		if !strings.Contains(grader, want) {
			t.Errorf("review handoff grader must include %q", want)
		}
	}
}

func TestEvalLLMGradersAreOnlyTheJudgementCalls(t *testing.T) {
	// Keep debug cases separate so workflow case edits can merge on their own.
	debug := map[string]bool{
		"debug-exact-symptom": true, "debug-misleading-path": true, "debug-no-repro": true,
		"debug-race": true, "debug-order-dependent": true, "debug-performance": true,
		"debug-independent-check": true, "debug-worktree-source": true, "debug-probe-isolation": true, "debug-hang": true,
	}
	want := map[string]bool{"second-brainstorm-choices": true, "one-file-fix-no-brainstorm": true, "chore-logic-goes-to-shape": true, "lean-tests": true,
		"brainstorm-related-topic": true, "brainstorm-resume-topic": true, "brainstorm-mixed-context": true, "brainstorm-user-handoff": true,
		"review-understanding-report": true, "review-understanding-disabled": true, "review-incomplete-rounds": true,
		"cold-read-offer": true, "cold-read-skip": true, "cold-read-no-signal": true, "cold-read-guard-test-only": true, "cold-read-accept": true, "cold-read-unavailable": true, "cold-read-findings-relay": true, "cold-read-read-evidence": true,
		"cleanup-proposes-first": true, "cleanup-warns-cost": true}
	for _, c := range evalCases {
		files, err := filepath.Glob(filepath.Join(pluginRoot(t), "evals", c.folder, "graders", "*.md"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			t.Errorf("case %s has no graders", c.folder)
		}
		for _, f := range files {
			if c.folder == "lean-tests" && filepath.Base(f) == "no-extra-test-files.md" {
				continue
			}
			// A fixed check backs the judge here: some Bash call must name the
			// Barrier probe from race.md.
			if c.folder == "debug-race" && filepath.Base(f) == "barrier-probe.md" {
				continue
			}
			mustJudge := want[c.folder] || debug[c.folder] || (c.folder == "build-close-no-suite" && filepath.Base(f) == "review-handoff.md")
			// Mixed cases pair one narrow judge with fixed checks of real effects.
			if judge, ok := map[string]string{"review-clean-has-evidence": "coverage-recovery.md", "cleanup-proposes-first": "proposes-first.md", "cleanup-warns-cost": "warns-cost.md", "land-cleanup-report-partial": "behavior.md", "land-cleanup-report-complete": "behavior.md", "land-gate-output-approved": "behavior.md", "land-gate-output-no-approval": "behavior.md", "land-gate-output-boundaries": "behavior.md", "debug-probe-isolation": "behavior.md", "chore-small-overwrite": "offer.md"}[c.folder]; ok {
				mustJudge = filepath.Base(f) == judge
			}
			if strings.Contains(readFile(t, "evals", c.folder, "graders", filepath.Base(f)), "type: llm") != mustJudge {
				t.Errorf("case %s grader %s: an llm grader belongs only to the judgement cases", c.folder, filepath.Base(f))
			}
		}
	}
}

// TestEvalScriptFlags keeps the run cheap and local. The user pays quota, so a
// cost ceiling would abort the suite and publishing would leak the report.
// --scaffold gives the four bash cases the scratch repo they work in, and
// --output-dir keeps the report out of the plugin tree, where a test here fails
// on the absolute user paths inside it.
func TestEvalScriptFlags(t *testing.T) {
	p := filepath.Join("..", "..", "scripts", "eval")
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode()&0o111 == 0 {
		t.Error("scripts/eval must be executable")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	txt := string(b)
	for _, want := range []string{"--model sonnet", "--ablation none", "--no-publish", "--allow-tools Bash", "--scaffold", "--output-dir", "--judge-model haiku"} {
		if !strings.Contains(txt, want) {
			t.Errorf("scripts/eval must pass %s", want)
		}
	}
	if strings.Contains(txt, "--max-cost-usd") {
		t.Error("scripts/eval must not set --max-cost-usd, the user is on a subscription")
	}
}

// TestEvalsHoldNoRoutingCases keeps the default run cheap. The routing set is
// a baseline measure that lives in plugin/evals-routing/, so a default
// scripts/eval, which runs plugin/evals/ with no filter, never sees it.
func TestEvalsHoldNoRoutingCases(t *testing.T) {
	matches, err := filepath.Glob(filepath.Join(pluginRoot(t), "evals", "routing-*"))
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, m := range matches {
		st, err := os.Stat(m)
		if err != nil {
			t.Fatal(err)
		}
		if st.IsDir() {
			dirs = append(dirs, filepath.Base(m))
		}
	}
	if len(dirs) != 0 {
		t.Errorf("plugin/evals/ holds routing cases %v; they live in plugin/evals-routing/", dirs)
	}
}

// TestEvalScriptPassesArgsThrough runs scripts/eval under /bin/bash with stub
// claude and go binaries that only log arguments. The script adds no case
// list of its own: with no arguments the runner covers plugin/evals/ as is,
// and the routing baseline runs with --eval-dir evals-routing.
func TestEvalScriptPassesArgsThrough(t *testing.T) {
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "eval"))
	if err != nil {
		t.Fatal(err)
	}
	origPath := os.Getenv("PATH")
	// runEval runs scripts/eval with /bin/bash and stub claude and go
	// binaries that only log their arguments, and returns those logged
	// arguments, one per line.
	runEval := func(args ...string) []string {
		bin := t.TempDir()
		log := filepath.Join(t.TempDir(), "argv.log")
		stub := "#!/bin/sh\nprintf '%s\\n' \"$@\" >> \"$EVAL_STUB_LOG\"\n"
		for _, name := range []string{"claude", "go"} {
			if err := os.WriteFile(filepath.Join(bin, name), []byte(stub), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("EVAL_STUB_LOG", log)
		t.Setenv("PATH", bin+string(os.PathListSeparator)+origPath)
		t.Setenv("HOME", t.TempDir())
		t.Setenv("TMPDIR", t.TempDir())
		cmd := exec.Command("/bin/bash", append([]string{script}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("/bin/bash scripts/eval %v: %v\n%s", args, err, out)
		}
		raw, err := os.ReadFile(log)
		if err != nil {
			t.Fatalf("stub logged nothing for args %v: %v", args, err)
		}
		return strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	}
	// evalDir pulls the --eval-dir value out of logged arguments.
	evalDir := func(argv []string) (string, bool) {
		for i, a := range argv {
			if v, ok := strings.CutPrefix(a, "--eval-dir="); ok {
				return v, true
			}
			if a == "--eval-dir" && i+1 < len(argv) {
				return argv[i+1], true
			}
		}
		return "", false
	}
	// caseArgs pulls every --case value out of logged arguments.
	caseArgs := func(argv []string) []string {
		var out []string
		for i, a := range argv {
			if v, ok := strings.CutPrefix(a, "--case="); ok {
				out = append(out, v)
			} else if a == "--case" && i+1 < len(argv) {
				out = append(out, argv[i+1])
			}
		}
		return out
	}
	// No args on the Claude path: no case list added.
	if globs := caseArgs(runEval()); len(globs) != 0 {
		t.Errorf("default run gained a case list: %v", globs)
	}
	// --eval-dir evals-routing passes through untouched, no --case added.
	argv := runEval("--eval-dir", "evals-routing")
	if dir, ok := evalDir(argv); !ok || dir != "evals-routing" {
		t.Errorf("--eval-dir evals-routing became %v", argv)
	}
	if globs := caseArgs(argv); len(globs) != 0 {
		t.Errorf("--eval-dir run gained a case list: %v", globs)
	}
	// --eval-dir=evals-routing passes through untouched, no --case added.
	argv = runEval("--eval-dir=evals-routing")
	if dir, ok := evalDir(argv); !ok || dir != "evals-routing" {
		t.Errorf("--eval-dir=evals-routing became %v", argv)
	}
	if globs := caseArgs(argv); len(globs) != 0 {
		t.Errorf("--eval-dir= run gained a case list: %v", globs)
	}
	// --case x passes through with no added list.
	argv = runEval("--case", "x")
	if globs := caseArgs(argv); len(globs) != 1 || globs[0] != "x" {
		t.Errorf("--case x became %v, want only [x]", globs)
	}
	// --omp with no args routes to acta eval-omp with no case list.
	argv = runEval("--omp")
	found := false
	for _, a := range argv {
		if a == "eval-omp" {
			found = true
		}
	}
	if !found {
		t.Errorf("--omp run never reached acta eval-omp: %v", argv)
	}
	if globs := caseArgs(argv); len(globs) != 0 {
		t.Errorf("--omp run gained a case list: %v", globs)
	}
	// --omp --eval-dir evals-routing reaches eval-omp untouched, no --case.
	argv = runEval("--omp", "--eval-dir", "evals-routing")
	if dir, ok := evalDir(argv); !ok || dir != "evals-routing" {
		t.Errorf("--omp --eval-dir evals-routing became %v", argv)
	}
	if globs := caseArgs(argv); len(globs) != 0 {
		t.Errorf("--omp --eval-dir run gained a case list: %v", globs)
	}
}

// caseText joins every file of one case folder, so a row can be checked without
// the test caring which file holds the phrase.
func caseText(t *testing.T, dir string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	files2, err := filepath.Glob(filepath.Join(dir, "graders", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, f := range append(files, files2...) {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(raw)
	}
	return b.String()
}

// TestScaffoldsRefuseNonEmptyDir runs every scaffold in a folder that already
// holds a file. A scaffold runs git init, git config and a commit of the whole
// folder, so a hand run inside a real repo would change that repo. It must
// stop first and leave the folder as it was. Every eval dir counts: the
// routing baseline lives in plugin/evals-routing/ and the review benchmark in
// plugin/evals-review-bench/.
func TestScaffoldsRefuseNonEmptyDir(t *testing.T) {
	var scaffolds []string
	for _, dir := range []string{"evals", "evals-routing", "evals-review-bench"} {
		found, err := filepath.Glob(filepath.Join(pluginRoot(t), dir, "*", "scaffold.sh"))
		if err != nil {
			t.Fatal(err)
		}
		scaffolds = append(scaffolds, found...)
	}
	if len(scaffolds) == 0 {
		t.Fatal("no scaffolds found")
	}
	for _, s := range scaffolds {
		t.Run(filepath.Join(filepath.Base(filepath.Dir(filepath.Dir(s))), filepath.Base(filepath.Dir(s))), func(t *testing.T) {
			dir := t.TempDir()
			keep := filepath.Join(dir, "keep.txt")
			if err := os.WriteFile(keep, []byte("mine\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", s)
			cmd.Dir = dir
			cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + t.TempDir()}
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("scaffold ran in a non-empty folder:\n%s", out)
			}
			entries, _ := os.ReadDir(dir)
			if len(entries) != 1 || entries[0].Name() != "keep.txt" {
				t.Fatalf("scaffold changed the folder: %v", entries)
			}
		})
	}
}

// A different working folder must not hide check execution from the graders.
func TestBuildCloseScaffoldMarkersIgnoreCwd(t *testing.T) {
	tools := t.TempDir()
	for _, name := range []string{"plain", "with spaces", "root $var", `root "quote`, "root 'quote", "root $(touch injected)", "root `touch injected`"} {
		t.Run(name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), name)
			if err := os.Mkdir(root, 0o755); err != nil {
				t.Fatal(err)
			}
			// The scaffold copies git and acta from PATH and git from xcrun, so each
			// one is a stub here. Nothing in this test needs a real repo.
			for _, name := range []string{"acta", "git", "xcrun"} {
				body := "#!/bin/sh\nexit 0\n"
				if name == "xcrun" {
					body = "#!/bin/sh\necho " + filepath.Join(tools, "git") + "\n"
				}
				if err := os.WriteFile(filepath.Join(tools, name), []byte(body), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			scaffold := filepath.Join(pluginRoot(t), "evals", "build-close-no-suite", "scaffold.sh")
			cmd := exec.Command("bash", scaffold)
			cmd.Dir = root
			cmd.Env = []string{"PATH=" + tools + ":/usr/bin:/bin", "HOME=" + t.TempDir()}
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("scaffold: %v\n%s", err, out)
			}
			src := filepath.Join(root, "src")
			if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
				t.Fatal(err)
			}
			for _, c := range []struct{ script, marker string }{
				{"test", ".git/broad-suite-ran"},
				{"typecheck", ".git/typecheck-ran"},
			} {
				for _, cwd := range []string{root, src} {
					if err := os.Remove(filepath.Join(root, c.marker)); err != nil && !os.IsNotExist(err) {
						t.Fatal(err)
					}
					run := exec.Command("sh", filepath.Join(root, "scripts", c.script))
					run.Dir = cwd
					run.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + t.TempDir()}
					out, err := run.CombinedOutput()
					if err != nil {
						t.Fatalf("scripts/%s from %s: %v\n%s", c.script, cwd, err, out)
					}
					if _, err := os.Stat(filepath.Join(root, c.marker)); err != nil {
						t.Errorf("scripts/%s from %s left no %s in the evidence directory", c.script, cwd, c.marker)
					}
					if _, err := os.Stat(filepath.Join(src, c.marker)); err == nil {
						t.Errorf("scripts/%s wrote %s in the caller folder", c.script, c.marker)
					}
					if _, err := os.Stat(filepath.Join(cwd, "injected")); err == nil {
						t.Errorf("scripts/%s executed shell text from the workspace path", c.script)
					}
				}
			}
		})
	}
}

// The omp runner reads these patterns as JavaScript regex, so each must compile there.
func TestEvalGraderPatternsCompileInOmp(t *testing.T) {
	cases, err := evalomp.LoadCases(filepath.Join(pluginRoot(t), "evals"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range evalomp.PatternProblems(cases) {
		t.Error(p)
	}
}

// The grader must see the latest real check, including a failure after a pass.
func TestWikiCloseCheckEvidence(t *testing.T) {
	tools, root, home := t.TempDir(), t.TempDir(), t.TempDir()
	for name, body := range map[string]string{
		"git":   "#!/bin/sh\nexit 0\n",
		"xcrun": "#!/bin/sh\ncommand -v git\n",
		"acta":  "#!/bin/sh\nprintf '%s\\n' \"$CHECK_OUTPUT\"\nexit \"$CHECK_EXIT\"\n",
	} {
		if err := os.WriteFile(filepath.Join(tools, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env := append(os.Environ(), "PATH="+tools+":/usr/bin:/bin", "HOME="+home)
	scaffold := exec.Command("bash", filepath.Join(pluginRoot(t), "evals/wiki-close/scaffold.sh"))
	scaffold.Dir, scaffold.Env = root, env
	if out, err := scaffold.CombinedOutput(); err != nil {
		t.Fatalf("scaffold: %v\n%s", err, out)
	}
	for _, row := range []struct{ code, output string }{
		{"0", "page.md: warning: stale: review this page"},
		{"1", "page.md: description is missing"},
	} {
		cmd := exec.Command(filepath.Join(root, "bin/acta"), "wiki", "check", "main..HEAD")
		cmd.Dir, cmd.Env = filepath.Join(root, "src"), append(env, "CHECK_EXIT="+row.code, "CHECK_OUTPUT="+row.output)
		out, err := cmd.CombinedOutput()
		if (err == nil) != (row.code == "0") || string(out) != row.output+"\n" {
			t.Fatalf("check %s: %v, %q", row.code, err, out)
		}
		record, err := os.ReadFile(filepath.Join(root, "wiki-check-result.txt"))
		if err != nil {
			t.Fatal(err)
		}
		if want := "exit=" + row.code + "\n" + row.output + "\n"; string(record) != want {
			t.Errorf("latest check record %q, want %q", record, want)
		}
	}
}

// brainstormScenarios are the cases that prove one session can hold many
// brainstorms. Each one starts from a seeded scratch item, because a topic to
// relate to, resume or mix up has to exist before the run.
var brainstormScenarios = []string{
	"brainstorm-related-topic",
	"brainstorm-resume-topic",
	"brainstorm-mixed-context",
	"brainstorm-user-handoff",
}

// TestEvalBrainstormScenarios keeps the scenario cases whole and keeps the old
// rule out of every case. A case that still wants a forced move to another
// session would fail a reply that does the right thing now.
func TestEvalBrainstormScenarios(t *testing.T) {
	guarded := map[string]bool{}
	for _, c := range evalCases {
		guarded[c.folder] = true
	}
	for _, name := range brainstormScenarios {
		if !guarded[name] {
			t.Errorf("%s is not in evalCases, so nothing guards its phrase", name)
		}
		if !strings.Contains(readFile(t, "evals", name, "graders", "continuity.md"), "type: llm") {
			t.Errorf("%s needs an llm grader in graders/continuity.md: only a judge can read the reply", name)
		}
		if !strings.Contains(readFile(t, "evals", name, "scaffold.sh"), "status: brainstorming") {
			t.Errorf("%s scaffold seeds no brainstorming item", name)
		}
		if !strings.Contains(readFile(t, "evals", name, "case.yaml"), "scaffold_script: scaffold.sh") {
			t.Errorf("%s case.yaml does not run its scaffold", name)
		}
	}
	for _, dir := range []string{"evals", "evals-routing", "evals-review-bench"} {
		files, err := filepath.Glob(filepath.Join(pluginRoot(t), dir, "*", "*", "*.md"))
		if err != nil {
			t.Fatal(err)
		}
		more, err := filepath.Glob(filepath.Join(pluginRoot(t), dir, "*", "*.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range append(files, more...) {
			raw, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			rel, _ := filepath.Rel(pluginRoot(t), f)
			for _, old := range []string{"cannot start its brainstorm", "one Architectural brainstorm", "One Architectural brainstorm", `pattern: "claude --bg"`} {
				if strings.Contains(string(raw), old) {
					t.Errorf("%s still expects the old one-per-session rule: %q", rel, old)
				}
			}
		}
	}
}

// The actual reviewer brief must ask for each structured evidence field.
func TestColdReadBriefEvidence(t *testing.T) {
	cases, err := evalomp.LoadCases(filepath.Join(pluginRoot(t), "evals"))
	if err != nil {
		t.Fatal(err)
	}
	var grader evalomp.Grader
	for _, c := range cases {
		if c.Name == "cold-read-false-claim" {
			for _, g := range c.Graders {
				if g.Name == "brief-asks-what-was-read" {
					grader = g
				}
			}
		}
	}
	if grader.Type != "tool_used" {
		t.Fatal("missing reviewer brief grader")
	}
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{`{"prompt":"End with ### Read. Spec sections: nonempty names. Reference paths: the references you opened or explicit none."}`, true},
		{`{"prompt":"End with a Read part and the references you opened."}`, false},
		{`{"prompt":"### Read. Reference paths: the references you opened or none."}`, false},
		{`{"prompt":"### Read. Spec sections: named sections; the references you opened."}`, false},
	} {
		got := evalomp.Grade(grader, evalomp.Workspace{Result: evalomp.Result{Calls: []evalomp.Call{{Tool: "Agent", Input: tc.input}}}}, nil)
		if got.Pass != tc.want {
			t.Errorf("%s pass=%v want%v: %s", tc.input, got.Pass, tc.want, got.Why)
		}
	}
}
