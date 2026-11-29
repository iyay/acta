package plugincheck

import (
	"strings"
	"testing"

	"github.com/iyay/acta/internal/config"
)

func TestSkillReview(t *testing.T) {
	CheckSkill(t, SkillRule{
		Name:     "review",
		MaxLines: 482,
		Must: []string{
			"Spec axis", "Standards axis", "BLOCKER", "NOTE", "three questions",
			"deep lens", "never a round 4", "code-reviewer.md", "CLEAN or BLOCKED",
			"## Receiving findings", "Fix round", "acta:land",
			"## Where findings go", "acta:bug", "already on the parent branch",
			"## Review tiers",
			"Light review: the orchestrator reads the full diff",
			"A fix round never takes the light review.",
			"Reading the diff yourself never replaces the reviewers its depth names, however small the diff.",
			"review_depth", "depth.md", "fact-check.md", "/acta:review quick|standard|deep",
			"A fix round never takes the light review.",
			"In doubt: full.",
			"Work the `dispatch` executor wrote is always full tier, at least standard.",
			"acta debt new",
			"drop the bucket tag",
			"the priority tag comes after the bucket tag",
			"A `[debt]` NOTE must start with `(medium) ` or `(high) `",
			"A NOTE that would be `(low)` or has no priority tag is a `[note]`.",
			"never the full suite",
			"[fix]", "[debt]", "[note]",
			"## Review notes",
			"moves those items to `[debt]`",
			"Land anyway: that round's `[fix]` NOTEs move to `[debt]`",
			"The `[fix]` NOTEs join that fix task.",
			// The whole CLEAN-round flow, in the one section that owns it.
			"\n## After a CLEAN round\n",
			"The polish commit counts as no round.",
			"Sort every NOTE into `[fix]`, `[debt]` or `[note]` with the bucket rules in `## Where findings go`.",
			"one polish commit holding all of them",
			"The orchestrator runs the narrow tests of the code the polish touched and the formatter check, with the output shown, never the full suite; the full suite waits for `acta:land`. Then the polish range gets the review its tier picks (`## Review tiers`).",
			"When the polish or the tests fail, revert that commit, and that moves those items to `[debt]`.",
			"A BLOCKER in the polish review reverts the polish commit and moves those items to `[debt]`. It starts no fix round.",
			"The polish-review NOTEs sort into `[debt]` or `[note]` only, so no second polish follows.",
			"acta debt new <plan id>",
			"The `[note]` NOTEs are not written one by one.",
			"one summary line under `## Review notes`",
			// Plan sections go in through acta, so no agent reads the whole
			// plan to add one.
			"`acta plan add <plan id> fix-round --title <title> --verify <line>`",
			"`acta plan add <plan id> polish`",
			"`acta plan add <plan id> review-notes`",
			"Then `acta:land`.",
			"A polish sent to another agent goes out with `acta dispatch send --round polish`, the `[fix]` NOTE list on `--note-file -`; when `/acta:review` arrives with round polish, run the narrow tests of the code the polish touched and the formatter check, with the output shown, then the review its tier picks (`## Review tiers`) over the polish range, then step 3 onward.",
			// Every other place names that section instead of restating it.
			"A CLEAN round runs the polish flow in `## After a CLEAN round`.",
			"run `## After a CLEAN round`, which ends in `acta:land`.",
			"CLEAN: run `## After a CLEAN round`. BLOCKER: one more fix task.",
			"CLEAN: run `## After a CLEAN round`. BLOCKER: stop and ask the user",
			"A complete round with no BLOCKER starts no further round; it runs `## After a CLEAN round`.",
			"No: no commit, one NOTE; the `[fix]` NOTEs are handled in `## After a CLEAN round`.",
			"and over a polish commit",
			// The Standards reviewer is the cheaper job, so it gets a cheaper tier.
			"The Spec-axis reviewer runs on your own model. The Standards-axis reviewer runs on a cheaper, faster model tier than yours, for example sonnet in Claude Code. If the harness has no cheaper tier, use its default.",
		},
		MustNot: []string{"Name no model", "Small means one file", "A NOTE may start with `(high) `, `(medium) ` or `(low) `", "one line each, and that section", "Every polish commit gets the two reviewers", "A polish commit is never a small change", "explicit instruction-file violation", "Acknowledge strengths", "Production readiness", "superpowers:", "Critical", "Important (Should Fix)", "Minor", "GitHub Thread Replies", "A change you judge small", "kept in memory", "one line in memory", "never a task",
			"land now with",
			`Before every commit after the deliverable is green, ask: "Without this, does a real user see a wrong result today?" No: no commit, one NOTE.`,
			"CLEAN: land.",
			"The agent reviews it itself",
			"no review round follows it",
			"start no reviewers",
			// The polish rule used to live as exceptions over many
			// sentences. It is one section now; these copies are gone.
			"except a `[fix]` NOTE, which rides the fix task or lands as the polish commit",
			"The `[fix]` NOTEs ride with it.",
			"(the polish commit when there are `[fix]` NOTEs)",
			"The polish commit is not a fix round",
			"on reply-back the two reviewers review the polish range; it is not a fix round",
			"Rounds count only fix rounds",
			"A polish sent to another agent is dispatched with --round polish.",
			"send one `/goal`",
			"the file is already in the diff, the fix adds no new logic, and the path is not security, auth, money, migration or delete; `[debt]` when leaving it costs something later that you can name; `[note]` otherwise.",
			"the `[fix]` NOTEs join that round's one fix task, so the next round reviews them",
			// The hand-written forms the commands replaced.
			"appended to the same plan as a `## Fix round <n>` section",
			"first append a `## Polish` task to the plan",
			"<one box per [fix] NOTE>",
			"note the move there",
			"that section is committed with the plan",
		},
	})

	// One section, not one sentence per pointer: every other place in the
	// plugin names this heading, so the heading itself must appear once.
	if n := strings.Count(readSkill(t, "skills/review/SKILL.md"), "\n## After a CLEAN round\n"); n != 1 {
		t.Errorf("review/SKILL.md has %d \"## After a CLEAN round\" headings; the CLEAN-round flow lives in one section", n)
	}

	// A polish reply-back runs the narrow checks and the tier's review before
	// step 3; "step 3 onward" on its own skips both.
	for _, line := range strings.Split(readSkill(t, "skills/review/SKILL.md"), "\n") {
		if strings.Contains(line, "step 3 onward") &&
			(!strings.Contains(line, "narrow tests") || !strings.Contains(line, "formatter") || !strings.Contains(line, "Review tiers")) {
			t.Errorf("review/SKILL.md sends a polish reply-back to step 3 onward without the narrow tests, the formatter and the tier review: %q", line)
		}
	}
	// The full suite runs only in acta:land. Land runs it right after the
	// polish, so a full run on the polish too would test the same code twice.
	for _, line := range strings.Split(readSkill(t, "skills/review/SKILL.md"), "\n") {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "polish") &&
			(strings.Contains(lower, "full test suite") || strings.Contains(lower, "run the full suite") || strings.Contains(lower, "runs the full suite")) {
			t.Errorf("review/SKILL.md asks for the full suite on a polish; land owns it: %q", line)
		}
	}
	// The fix-task rule is stated once, in budget step 2.
	if n := strings.Count(readSkill(t, "skills/review/SKILL.md"), "NOTEs join that fix task"); n != 1 {
		t.Errorf("review/SKILL.md says \"NOTEs join that fix task\" %d times; budget step 2 owns it", n)
	}
}

// Receiving findings load only when there is feedback, so the rules live in
// their own file and the body keeps one pointer that names every trigger.
func TestReviewReceivingFile(t *testing.T) {
	body := readSkill(t, "skills/review/SKILL.md")
	if strings.Contains(body, "### Prove a BLOCKER first") {
		t.Errorf("review/SKILL.md still holds the receiving rules; they live in receiving.md")
	}
	for _, want := range []string{
		"[receiving.md](receiving.md)",
		"any reviewer returns a finding",
		"the user or an outside reviewer gives review feedback",
		"a light inline review finds something",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("review/SKILL.md pointer missing %q", want)
		}
	}
	txt := readSkill(t, "skills/review/receiving.md")
	for _, want := range []string{
		"## Receiving findings",
		"Verify each finding against the code before acting.",
		// A BLOCKER is proven before it costs a fix round.
		"### Prove a BLOCKER first",
		"Before a BLOCKER becomes a line of the fix task, run its repro yourself and keep the output.",
		"runs only in a temp clone",
		"with `HOME` and `TMPDIR` set to new temp folders",
		"its verdict is `rejected: <reason>`, with the output. It opens no fix task.",
		"never drop it and never fix it blind",
		// Every way a finding can arrive passes a check.
		"### Every source passes the same check",
		"| A reviewer subagent |", "| The fact-check |", "| The user |", "| An outside reviewer |", "| Your own light inline review |", "| A `### Pre-existing` item |",
		// The rules that stay from before.
		"### Unclear feedback", "change nothing yet and ask about the unclear items",
		"### When to push back", "goes against a design decision the user made",
		"Cannot verify an item: say what you could not check and ask for direction",
	} {
		if !strings.Contains(txt, want) {
			t.Errorf("receiving.md missing %q", want)
		}
	}
	// Lines about which words to say taught nothing about checking a finding.
	for _, gone := range []string{"ANY gratitude expression", "You're absolutely right", "your human partner", "### Forbidden Responses", "thanks"} {
		if strings.Contains(txt, gone) {
			t.Errorf("receiving.md still holds %q", gone)
		}
	}
}

// Slice keeps its own models line; only review gave the Standards reviewer a tier.
func TestSliceKeepsNoModelLine(t *testing.T) {
	const line = "**Subagent models.** Name no model for any subagent; the harness default picks it."
	if !strings.Contains(readSkill(t, "skills/slice/SKILL.md"), line) {
		t.Errorf("slice/SKILL.md lost its line %q", line)
	}
}

// TestCodeReviewerTemplateBucketTags pins the reviewer template: every NOTE
// it prints carries a bucket tag, so the orchestrator can sort without asking.
func TestCodeReviewerTemplateBucketTags(t *testing.T) {
	txt := readSkill(t, "skills/review/code-reviewer.md")
	for _, want := range []string{"bucket tag", "[fix]", "[debt]", "[note]"} {
		if !strings.Contains(txt, want) {
			t.Errorf("code-reviewer.md missing %q", want)
		}
	}
	// The order is the contract: bucket tag, then the optional priority tag,
	// then the note. The orchestrator drops the bucket tag before
	// `acta debt new`, so a wrong order loses the priority too.
	bucket, priority, note := strings.Index(txt, "bucket tag"), strings.Index(txt, "priority tag"), strings.Index(txt, "then the note")
	if bucket < 0 || priority < 0 || note < 0 || !(bucket < priority && priority < note) {
		t.Errorf("code-reviewer.md must say bucket tag, then the priority tag, then the note; got indexes %d, %d, %d", bucket, priority, note)
	}
}

// TestReviewOrchestratorFindingsPipeline pins the orchestrator side: the two
// reviewers' lists merge before anything acts on them, a bug the diff did not
// bring in goes to acta:bug on both the BLOCKED and the CLEAN path, and the
// verdicts live in the plan state so a later session still has them.
func TestReviewOrchestratorFindingsPipeline(t *testing.T) {
	body := readSkill(t, "skills/review/SKILL.md")
	for _, want := range []string{
		"Merge the BLOCKERs, NOTEs and Pre-existing items that name the same defect",
		"before the fact-check and before the fix task",
		"`### Pre-existing` items go through receiving.md, then `acta:bug` in the worktree, first thing in every BLOCKED round",
		"depth.md `## Rounds` keeps the verdicts.",
		"A comment, a name, a wording change, a missing test, a one-line guard.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("review/SKILL.md missing %q", want)
		}
	}
	// The CLEAN path has its own bug step, ahead of the NOTE sorting, so a
	// round with only Pre-existing items still files them.
	_, clean, _ := strings.Cut(body, "\n## After a CLEAN round\n")
	bug, sort := strings.Index(clean, "acta:bug"), strings.Index(clean, "1. Sort every NOTE")
	if bug < 0 || sort < 0 || bug > sort {
		t.Errorf("## After a CLEAN round must send Pre-existing items to acta:bug before step 1; got indexes %d, %d", bug, sort)
	}
	// The verdicts live in the plan, not in the State: a fix-round worker
	// rewrites its own State part, and a part holds only 10 lines.
	for _, rel := range []string{"skills/review/SKILL.md", "skills/review/depth.md"} {
		if strings.Contains(readSkill(t, rel), "acta state set") {
			t.Errorf("%s keeps review verdicts in the State, where a worker overwrites them", rel)
		}
	}
	depth := readSkill(t, "skills/review/depth.md")
	for _, want := range []string{
		"write every finding that is not a fix-task line, each with its verdict, with `acta plan add <plan id> review-notes`",
		"Rounds 2 and 3 read those lines back from the plan's `## Review notes` and pass them as `[EARLIER_FINDINGS]`, with the lines of every `## Fix round` marked `fixed`.",
		"into the summary line of the plan's `## Review notes`",
		"The review asks nothing about it.",
	} {
		if !strings.Contains(depth, want) {
			t.Errorf("review/depth.md missing %q", want)
		}
	}
}

// TestCodeReviewerFindingsPipeline pins what the reviewer brief adds so each
// finding finds one home: the repo's wiki rules, read from the base so a diff
// cannot weaken its own review, a slot for bugs the diff did not bring in, a
// cap on NOTEs, and earlier findings that carry what happened to them.
func TestCodeReviewerFindingsPipeline(t *testing.T) {
	txt := readSkill(t, "skills/review/code-reviewer.md")
	for _, want := range []string{
		"acta wiki match <file>",
		"changes or deletes is read at `BASE_SHA`",
		"its `paths:` at `BASE_SHA` cover a changed file",
		"A page the diff adds is not a rule yet.",
		"### Pre-existing",
		"never a BLOCKER",
		"At most 10 NOTEs, the one that costs most if left first",
		"The `BASE_SHA` copy wins over the HEAD copy.",
		"`[EARLIER_FINDINGS]` — the findings of the earlier rounds, each with its verdict",
		"N more NOTEs not listed",
		"`fixed`", "`rejected: <reason>`", "`moved to NOTE`", "`NOTE open`", "`sent to bug`",
		"Do not raise a rejected or moved finding again unless the diff gives new evidence.",
	} {
		if !strings.Contains(txt, want) {
			t.Errorf("code-reviewer.md missing %q", want)
		}
	}
}

// TestReviewDepthFiles pins the three files that carry the review levels. The
// floors and the fact-check limits are the safety part, so each phrase that
// keeps a review from running too light or a BLOCKER from being dropped is
// checked here.
func TestReviewDepthFiles(t *testing.T) {
	files := map[string][]string{
		"skills/review/depth.md": {
			"quick", "standard", "deep",
			"A fix round never takes the light review.",
			"never a round 4",
			"security, auth, data migration, money or delete path runs at least `standard` with the deep lens",
			"`dispatch` executor wrote runs at least `standard` in the full tier",
			"but not drop it below these",
			"`## Review notes`",
			"With no BLOCKER it does not run",
			"Rounds 2 and 3 hand the reviewers the earlier findings",
			"No level, from the argument or the setting, goes below them",
			"A light-tier diff keeps the inline light review",
			"The orchestrator numbers the BLOCKERs before the fact-check",
			"becomes a NOTE, sorted into a bucket like any other",
			"It counts for this run only and is never saved.",
			// The counts feed later stats, so every reader must count the
			// same way.
			"`BLOCKER n, NOTE n, pre-existing n`",
			"totals over rounds 1 to 3, after the merge",
			"A light inline review counts as round 1; the polish review does not count.",
			"A BLOCKER the fact-check moved counts as a NOTE.",
			"`NOTE n` includes NOTEs cut by the cap; cut NOTEs are dropped on purpose and only their number stays.",
		},
		"skills/review/fact-check.md": {
			"(A) the code it names is not in the diff under review",
			"(B) one line of the diff contradicts the claim",
			"In doubt, it stays a BLOCKER.",
			"security", "data loss", "concurrency", "behaviour change",
			"First line of your report: the model you ran on.",
		},
		"skills/review/code-reviewer.md": {
			"[EARLIER_FINDINGS]",
			"every changed file gets its own pass",
		},
	}
	for rel, wants := range files {
		txt := readSkill(t, rel)
		for _, want := range wants {
			if !strings.Contains(txt, want) {
				t.Errorf("%s missing %q", rel, want)
			}
		}
	}
}

// TestReviewUnderstanding keeps review_understanding apart from the review
// level. No level, argument, floor or the deep lens may turn it on, and the
// review hands the report part to acta:land instead of asking anything itself.
func TestReviewUnderstanding(t *testing.T) {
	files := map[string][]string{
		"skills/review/SKILL.md": {
			"`review_understanding` is a separate switch",
			"no level turns it on",
			"`acta:land` adds what it asks for",
		},
		"skills/review/depth.md": {
			"## Understanding",
			"`review_understanding` is its own switch, false when missing",
			"quick, standard, deep, the argument, a floor and the deep lens leave it as it is",
			"`acta:land` ends its report with a short explanation and asks no question",
			"When it is false, there is none",
		},
	}
	for rel, wants := range files {
		txt := readSkill(t, rel)
		for _, want := range wants {
			if !strings.Contains(txt, want) {
				t.Errorf("%s missing %q", rel, want)
			}
		}
	}
	// Nobody quizzes the user about the change, in review or after the land.
	for _, rel := range []string{"skills/review/SKILL.md", "skills/review/depth.md"} {
		txt := readSkill(t, rel)
		for _, banned := range []string{"predicts the outcome", "optional question"} {
			if strings.Contains(txt, banned) {
				t.Errorf("%s still quizzes the user: found %q", rel, banned)
			}
		}
	}
}

// A reviewer worktree left untracked files that only --force could remove, so
// every land left junk. Reviewers copy a revision with a temp clone instead,
// and the orchestrator reports any stray worktree after each round.
func TestReviewLeavesNoWorktrees(t *testing.T) {
	for _, file := range []string{"skills/review/SKILL.md", "skills/review/code-reviewer.md", "skills/review/depth.md", "skills/review/fact-check.md"} {
		if strings.Contains(readSkill(t, file), "git worktree add") {
			t.Errorf("%s still tells a reviewer to run git worktree add", file)
		}
	}
	if txt := readSkill(t, "skills/review/code-reviewer.md"); !strings.Contains(txt, "`git clone` this repo into a new temporary folder and check out the SHA there") {
		t.Error("code-reviewer.md must tell a reviewer to copy a revision with a temp clone")
	}
	if txt := readSkill(t, "skills/review/SKILL.md"); !strings.Contains(txt, "After each round, run `git worktree list` and tell the user the path of every worktree this build did not make") {
		t.Error("review SKILL.md must make the orchestrator report stray worktrees after each round")
	}
}

// TestCodeReviewerStandsAlone keeps the reviewer brief whole. The reviewer is a
// fresh subagent that has not read the review skill, so the brief must carry
// every rule it needs: the three questions, the finding bar and the bucket
// rules. A pointer to "the review skill" sends it to text it cannot see. The
// brief also asks for the evidence behind a verdict, so CLEAN can be checked.
func TestCodeReviewerStandsAlone(t *testing.T) {
	txt := readSkill(t, "skills/review/code-reviewer.md")
	for _, want := range []string{
		// The two axes, said in the brief itself.
		"Judge against that text, not against a better design you can imagine.",
		"did anything that was working break",
		// The three questions.
		"1. Does it match the approved spec and plan?",
		"2. Does it run: are the narrow tests and type checks green?",
		"3. Do the tests go red when the change is reverted?",
		// The revert check has an owner and a safe place to run.
		"The Standards-axis reviewer runs question 3, and so does a reviewer who takes both axes",
		"in a temp clone, with `HOME` and `TMPDIR` set to new temp folders",
		// The finding bar.
		"wrong output for a real user today on a path the plan covers",
		"No reproducible scenario means it is not a BLOCKER.",
		"Always a NOTE: comments, naming, wording, formatting",
		// The bucket rules.
		"`[fix]`: the file is already in the diff, the fix adds no new logic",
		"`[debt]`: leaving it costs something later that you can name",
		"`[note]`: taste, nits",
		// Evidence behind the verdict.
		"### Coverage",
		"each plan requirement, with the `file:line` that meets it and the test that checks it",
		"each changed file, marked as read",
		"each command you ran, with the output line that decides it",
		"A report with no Coverage section is not a verdict.",
		// No BLOCKER is cut in silence.
		"Ranked, five at most, then `N more BLOCKERs not listed` when you cut some.",
	} {
		if !strings.Contains(txt, want) {
			t.Errorf("code-reviewer.md missing %q", want)
		}
	}
	for _, want := range []string{
		"A Spec-axis reviewer writes `left to the Standards axis` for question 3.",
		"A NOTE that would be `(low)` is a `[note]`.",
	} {
		if !strings.Contains(txt, want) {
			t.Errorf("code-reviewer.md missing %q", want)
		}
	}
	for _, gone := range []string{"the review skill", "Senior Code Reviewer"} {
		if strings.Contains(txt, gone) {
			t.Errorf("code-reviewer.md still says %q; the reviewer has not read the skill and needs no persona", gone)
		}
	}
}

// TestReviewVerdictNeedsEvidence keeps three orchestrator rules. The base of
// the range is the merge base, so a parent that moved does not show up as
// deletions. A reviewer report with no Coverage section is no verdict: it goes
// back to the same reviewer once, and a second one without it blocks that axis.
// And a reviewer that cut BLOCKERs at its cap leaves the round BLOCKED, so the
// cut ones are looked for in the next round and never land unseen.
func TestReviewVerdictNeedsEvidence(t *testing.T) {
	skill := readSkill(t, "skills/review/SKILL.md")
	for _, want := range []string{
		"`BASE_SHA=$(git merge-base <parent> HEAD)`",
		"A report with no `### Coverage` section is not a verdict",
		"send it back to the same reviewer once",
		"never dispatch a new reviewer for it",
		"A second report without it makes that axis BLOCKED: tell the user.",
		"A round where any reviewer wrote `N more BLOCKERs not listed` is BLOCKED",
		"Round 1 reviews the range from the merge base to `HEAD`",
		"A round that is BLOCKED with no BLOCKER left to fix",
		"the next round reviews the same range again",
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("review/SKILL.md missing %q", want)
		}
	}
	for _, file := range []string{"skills/review/SKILL.md", "skills/review/code-reviewer.md", "skills/review/depth.md", "skills/review/fact-check.md", "skills/review/receiving.md"} {
		if strings.Contains(readSkill(t, file), "git rev-parse <parent>") {
			t.Errorf("%s takes the base from the parent tip; use the merge base", file)
		}
	}
	depth := readSkill(t, "skills/review/depth.md")
	const next = "When a reviewer cut BLOCKERs in the round before, the brief says so and tells the reviewers to look for them."
	if !strings.Contains(depth, next) {
		t.Errorf("review/depth.md missing %q", next)
	}
}

// TestReviewDepthAuto keeps the auto level honest. It lets the review pick a
// lower level for a safe diff, which is leave to do less, so every guard has
// to stay in the text: risk signals are never judged, doubt means two
// reviewers, size is no reason, some reviewer always runs, and the pick is
// written down with its reason so the user can check it.
func TestReviewDepthAuto(t *testing.T) {
	depth := readSkill(t, "skills/review/depth.md")
	for _, want := range []string{
		"`/acta:review quick|standard|deep|auto`",
		"- **auto:** the review picks between two levels, for this diff",
		"Risk signals are never up for judgment",
		"a security, auth, money, data migration or delete path",
		"work the `dispatch` executor wrote",
		"Skill text and fix rounds are not risk signals",
		"It runs on your model.",
		"or you are in doubt whether one holds",
		"One reviewer, as in `quick`: no risk signal holds.",
		"Risk decides, never size: a small diff on a risk path still gets two reviewers.",
		"Outside the light tier, `auto` never reviews with no reviewer subagent.",
		"Under `auto` the line also names the level picked and the reason",
	} {
		if !strings.Contains(depth, want) {
			t.Errorf("review/depth.md missing %q", want)
		}
	}
	// The inline level failed its eval bar (3 of 10 against 7 of 10), so the
	// spec took it out. It must not come back without a new measure.
	// The review bench showed one reviewer finds what two find on skill text
	// and on fix rounds, so they left the two-reviewer list. They must not
	// come back without a new measure.
	for _, gone := range []string{"hook text); work the `dispatch` executor wrote; a fix round", "Fix rounds run at least `standard`"} {
		if strings.Contains(depth, gone) {
			t.Errorf("review/depth.md still holds %q; skill text and fix rounds take one reviewer under auto", gone)
		}
	}
	for _, gone := range []string{"Inline:", "Only when all three hold", "inline condition", "An `auto` inline review"} {
		if strings.Contains(depth, gone) {
			t.Errorf("review/depth.md still holds %q; auto has no inline level", gone)
		}
	}
	// The floors hold under auto too, so the old lines stay as they are.
	for _, want := range []string{
		"A diff touching a security, auth, data migration, money or delete path runs at least `standard` with the deep lens.",
		"A fix round never takes the light review.",
		"- **quick:**", "- **standard:**", "- **deep:**",
	} {
		if !strings.Contains(depth, want) {
			t.Errorf("review/depth.md lost %q", want)
		}
	}
	// The last step of the pick order is the default, and it is auto in the
	// skill text as it is in the config code.
	// The words come from the constant, so a new default in the code turns
	// this test red until the skill text follows.
	def := "`" + config.ReviewDepthDefault + "`"
	if !strings.Contains(depth, "3. "+def+".") {
		t.Errorf("review/depth.md must end the pick order with %s, the default", def)
	}
	skill := readSkill(t, "skills/review/SKILL.md")
	if !strings.Contains(skill, "then `review_depth`, then "+def+")") {
		t.Errorf("review/SKILL.md must name %s as the default depth", def)
	}
	if !strings.Contains(skill, "`/acta:review quick|standard|deep|auto`") {
		t.Error("review/SKILL.md must name auto where it lists the depths")
	}
}

// Range debt remains attached to a blocked round even when its fixes are done.
func TestReviewIncompleteRanges(t *testing.T) {
	body := readSkill(t, "skills/review/SKILL.md")
	for _, want := range []string{
		"keep every incomplete range until a complete review covers it",
		"fix range plus every incomplete range",
		"incomplete-only round repeats those ranges without a fix task",
		"Round 3 still incomplete: stop and ask",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("review must preserve incomplete ranges: missing %q", want)
		}
	}
}
