package tui

// This file is the phase's proof rather than its feature. ROBUST-02 is the one
// requirement in this phase about the tool's behaviour over time rather than its
// behaviour at a moment, and it cannot be satisfied by reading code: every
// mechanism this phase added has a lifetime that must end — the watcher keeps a
// descriptor open per watched directory, the batch content reader holds a child
// process and two pipes, the run holds a process group, and each measured
// refresh creates a command whose result may arrive after nobody is listening.
// TestSoakLeakFree drives the four things that could leak — commits, checkouts,
// view switches and command runs — and asserts that the process returns to where
// it started and is still working when it gets there.
//
// The stressors run in SEQUENCE, and that is deliberate rather than incidental
// (A-05-16). A concurrent soak's failure is ambiguous — a leak would be
// attributable to a race rather than to a lifecycle — while the leaks this phase
// can actually cause are lifecycle leaks, which sequencing reproduces. Do not
// "improve" this into a race.
//
// The soak is in-process and drives the model through its own update function,
// with a real follower, a real watcher and a real planning source: a soak over a
// double would prove the double is clean and say nothing about the tool.

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/electroheadfx/efx-next/internal/follow"
	"github.com/electroheadfx/efx-next/internal/render"
	"github.com/electroheadfx/efx-next/internal/watch"
)

// soakIterations is how many times each stressor repeats. A single iteration of
// anything does not leak detectably; an accumulation is what moves a count.
const soakIterations = 8

// The ref names the churn stressor creates and deletes. Naming them once keeps
// the stressor's teardown honest: each of these branches must be gone before the
// settle runs, or the count is measuring live refs rather than a leak.
const (
	soakMainBranch   = "main"
	soakSideBranch   = "soak-side"
	soakLinkedBranch = "soak-linked"
)

// soakGoroutineSlack is the tolerance the goroutine comparison allows. The
// runtime keeps workers of its own that come and go for reasons this test did
// not cause, so the assertion is a return to the settled baseline within a
// couple of goroutines — never an absolute number, which would encode this
// machine's runtime configuration.
const soakGoroutineSlack = 2

// soakDescriptorSlack is the tolerance the descriptor comparison allows, and it
// is zero on purpose: a descriptor that is still open after the stressor that
// opened it is a descriptor that leaked. There is no runtime worker holding a
// file open on the tool's behalf.
const soakDescriptorSlack = 0

// soakArrivalTimeout is how long one expected watcher emission may take. The
// follower debounces a filesystem burst before it extracts, so the bound covers
// the debounce with room for a slow filesystem; it is a deadline that fails the
// test, never a synchronization step.
const soakArrivalTimeout = 20 * time.Second

// soakSettleBackoff and soakSettleAttempts bound the settle retry: descriptor
// and goroutine teardown is asynchronous — a closed pipe's descriptor is
// released after the reader notices, a cancelled command's goroutine exits after
// its context is observed — so an immediate comparison is flaky and a fixed
// sleep is either too short or too slow.
const (
	soakSettleAttempts = 40
	soakSettleBackoff  = 250 * time.Millisecond
)

// soakCount is one sample of the quantities the soak is about. names is the
// best-effort attribution of what is open: "five more descriptors" says nothing
// about which lifecycle leaked them, while the paths themselves name it.
//
// It is filled at the baseline and on the failure path only, never by
// soakCounts. Sampling names costs a fork of the platform's own descriptor
// reporter, and the settle loop samples dozens of times; the count is what
// retries, the names are what explain a retry that failed.
type soakCount struct {
	goroutines  int
	descriptors int
	names       map[string]int
}

// soakDescriptorDir is the platform's own descriptor directory: /dev/fd here and
// the proc filesystem's equivalent on Linux.
func soakDescriptorDir() string {
	if runtime.GOOS == "linux" {
		return "/proc/self/fd"
	}
	return "/dev/fd"
}

// soakOpenDescriptors counts this process's open descriptors.
//
// It fails loudly when it cannot read the directory at all. A descriptor helper
// that silently returned zero on the wrong platform would make every descriptor
// assertion in this file vacuous, which is worse than having no helper.
func soakOpenDescriptors(t *testing.T) int {
	t.Helper()
	dir := soakDescriptorDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %q: %v — the descriptor instrument cannot be silently inert", dir, err)
	}
	return len(entries)
}

// soakCounts samples both quantities. It is deliberately the cheap sample.
func soakCounts(t *testing.T) soakCount {
	t.Helper()
	return soakCount{goroutines: runtime.NumGoroutine(), descriptors: soakOpenDescriptors(t)}
}

// soakNamedDescriptors reports what each open descriptor points at, as a
// multiset, through the platform's own reporter.
//
// Darwin's fdescfs refuses readlink on /dev/fd/N — every entry there fails with
// EINVAL — so the portable spelling of this is the reporter rather than the
// directory. The name is best-effort by construction: kqueue descriptors are
// anonymous, and the reporter is not guaranteed to exist. A missing reporter
// returns nil and costs only the detail, never the assertion.
func soakNamedDescriptors(t *testing.T) map[string]int {
	t.Helper()
	lsof, err := exec.LookPath("lsof")
	if err != nil {
		return nil
	}
	out, err := exec.Command(lsof, "-p", strconv.Itoa(os.Getpid()), "-Fn").Output()
	if err != nil {
		return nil
	}
	names := map[string]int{}
	for _, line := range strings.Split(string(out), "\n") {
		if name, ok := strings.CutPrefix(line, "n"); ok {
			names[name]++
		}
	}
	if len(names) == 0 {
		return nil
	}
	return names
}

// soakGrew reports the names open in got that were not open in base, as a
// sorted slice carrying one entry per extra occurrence. Nil means nothing
// appeared; an empty slice means the detail was unavailable.
func soakGrew(base, got map[string]int) []string {
	if base == nil || got == nil {
		return nil
	}
	remaining := map[string]int{}
	for name, count := range base {
		remaining[name] += count
	}
	var grew []string
	for name, count := range got {
		if extra := count - remaining[name]; extra > 0 {
			grew = append(grew, fmt.Sprintf("%s (+%d)", name, extra))
		}
	}
	sort.Strings(grew)
	return grew
}

// soakSettle retries with a backoff until both counts have come back within
// tolerance of base, and fails with both counts printed and the stressor named
// when the bound is exhausted.
//
// Never let exhaustion be a silent pass: the whole value of this test is that it
// fails when something leaks. The failure names the descriptors that appeared,
// so the leak is attributed to a lifecycle rather than merely counted.
func soakSettle(t *testing.T, base soakCount, stage string) {
	t.Helper()
	var got soakCount
	delay := time.Millisecond
	for attempt := 0; attempt < soakSettleAttempts; attempt++ {
		got = soakCounts(t)
		if got.goroutines <= base.goroutines+soakGoroutineSlack &&
			got.descriptors <= base.descriptors+soakDescriptorSlack {
			return
		}
		<-time.After(delay)
		if delay < soakSettleBackoff {
			delay *= 2
		}
	}
	grew := soakGrew(base.names, soakNamedDescriptors(t))
	detail := "the descriptors that appeared could not be named on this platform"
	if len(grew) > 0 {
		detail = "descriptors open now that were not open at the baseline:\n  " + strings.Join(grew, "\n  ")
	} else if base.names != nil {
		detail = "no descriptor was individually new, so the surplus is one the reporter does not name (kqueue descriptors are anonymous)"
	}
	t.Fatalf("counts did not return to the baseline after %s: baseline %d goroutines / %d descriptors, now %d goroutines / %d descriptors\n"+
		"%s\n"+
		"the settle bound was exhausted with the counts still above the tolerance, which is an accumulation rather than a slow teardown",
		stage, base.goroutines, base.descriptors, got.goroutines, got.descriptors, detail)
}

// soakBaseline samples until two consecutive readings agree, and returns the
// settled pair.
//
// The baseline is taken after the model has settled and never at construction:
// construction starts the follower and the watcher, and those goroutines are the
// thing being measured rather than noise to be excluded. A baseline taken too
// early measures the startup instead of the steady state and turns every
// comparison into one between two different states.
func soakBaseline(t *testing.T) soakCount {
	t.Helper()
	prev := soakCounts(t)
	delay := time.Millisecond
	for attempt := 0; attempt < soakSettleAttempts; attempt++ {
		<-time.After(delay)
		if delay < soakSettleBackoff {
			delay *= 2
		}
		next := soakCounts(t)
		if next.goroutines == prev.goroutines && next.descriptors == prev.descriptors {
			// The names are captured once, after the count has stopped moving,
			// so the failure path has something to compare against without
			// paying for a reporter fork on every sample.
			next.names = soakNamedDescriptors(t)
			return next
		}
		prev = next
	}
	t.Fatalf("the counts never settled after %d samples: last reading %d goroutines / %d descriptors",
		soakSettleAttempts, prev.goroutines, prev.descriptors)
	return prev
}

// soakGit runs one git command in dir and fails the test on a non-zero exit.
// The soak needs a real repository and real git operations: the watcher, the
// follower and the measured traversals all sit on the git binary this project
// deliberately shells out to, and mocking it would only test the mock.
func soakGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v: %s", args, dir, err, out)
	}
	return string(out)
}

// soakHelperArgs reads the helper mode out of a re-executed test binary's argv.
// It is empty in the ordinary test process, where nothing follows the
// terminator.
func soakHelperArgs() string {
	for i, arg := range os.Args {
		if arg == "--" && i+1 < len(os.Args) {
			return os.Args[i+1]
		}
	}
	return ""
}

// TestSoakHelperProcess is not a test of anything: it is the program the soak's
// configured command runs. The runner has no shell, so the command it is given
// is an argv — and this test binary re-running itself is the one program that is
// guaranteed present, predictable and free of side effects.
//
// In the ordinary test process it skips, which is how the same function can be a
// test to the toolchain and a command to the runner.
func TestSoakHelperProcess(t *testing.T) {
	mode := soakHelperArgs()
	if mode == "" {
		t.Skip("helper process: this test only runs as a command under test")
	}
	switch mode {
	case "quiet":
		// A command whose only effect is its output, and whose output is
		// nothing: the soak is about lifetimes, so the run must not write into
		// the repository it watches.
		os.Exit(0)
	}
	fmt.Fprintf(os.Stderr, "soak helper: unknown mode %q\n", mode)
	os.Exit(4)
}

// soakCommandArgv is the argv the fixture's configuration declares: this test
// binary, re-running its own helper. It is built as separate elements and never
// as an interpolated string, because the runner hands these to exec directly and
// a shell would never see them.
func soakCommandArgv(t *testing.T) []string {
	t.Helper()
	self, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatalf("resolve the test binary: %v", err)
	}
	return []string{self, "-test.run=TestSoakHelperProcess", "--", "quiet"}
}

// soakRepo builds the throwaway repository the soak watches: one commit, a
// minimal .planning/ tree, and a configuration that declares one command.
//
// It is this package's own builder rather than test/harness_test.go's: that file
// lives in the integration package and cannot be imported here. The convention
// is the same — a real repository, built outside the tree under test.
func soakRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	soakGit(t, dir, "init", "-q", "-b", "main")
	soakGit(t, dir, "config", "user.email", "soak@example.com")
	soakGit(t, dir, "config", "user.name", "Soak")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("soak fixture\n"), 0o644); err != nil {
		t.Fatalf("write README.md: %v", err)
	}
	soakGit(t, dir, "add", "README.md")
	soakGit(t, dir, "commit", "-q", "-m", "initial commit")

	// A tree the recap can parse, so entering the recap starts a real planning
	// source over real directories rather than failing its registration.
	planning := filepath.Join(dir, ".planning")
	if err := os.MkdirAll(planning, 0o755); err != nil {
		t.Fatalf("create .planning: %v", err)
	}
	roadmap := "# Roadmap\n\n- [ ] **Phase 1: Alpha**\n"
	if err := os.WriteFile(filepath.Join(planning, "ROADMAP.md"), []byte(roadmap), 0o644); err != nil {
		t.Fatalf("write ROADMAP.md: %v", err)
	}

	// The command the run stressor presses for. Quoted YAML scalars, so a temp
	// path or an argument carrying punctuation cannot change the document.
	var b strings.Builder
	b.WriteString("build:\n")
	for _, arg := range soakCommandArgv(t) {
		fmt.Fprintf(&b, "  - %q\n", arg)
	}
	b.WriteString("timeout: 60s\n")
	if err := os.WriteFile(filepath.Join(dir, ".efx-next.yaml"), []byte(b.String()), 0o644); err != nil {
		t.Fatalf("write .efx-next.yaml: %v", err)
	}
	return dir
}

// soakRoots resolves the two-root watch set the follower is built on, exactly as
// the CLI resolves it.
func soakRoots(t *testing.T, repo string) watch.Roots {
	t.Helper()
	gitDir := strings.TrimSpace(soakGit(t, repo, "rev-parse", "--absolute-git-dir"))
	common := strings.TrimSpace(soakGit(t, repo, "rev-parse", "--git-common-dir"))
	if !filepath.IsAbs(common) {
		common = filepath.Join(repo, common)
	}
	return watch.Roots{GitDir: gitDir, CommonDir: common}
}

// soakModel builds the model the stressor run drives: a real follower over a
// real repository, a real planning source, the fixed clock and a send seam that
// collects messages for the test to deliver.
//
// The follower is started the way Init starts it — on its own goroutine — but
// Init's two timers are not evaluated here: the spinner's tick and the 60-second
// label tick each sleep, and this test drives every label boundary it needs
// explicitly.
func soakModel(t *testing.T, repo string) (*model, chan tea.Msg) {
	t.Helper()
	inbox := make(chan tea.Msg, 4096)
	m := newModel(context.Background(), soakRoots(t, repo), follow.Options{Limit: 50},
		Options{Profile: render.Profile{}, ProjectRoot: repo})
	m.width, m.height = 80, 24
	m.now = func() time.Time { return fixedNow }
	m.send = func(msg tea.Msg) { inbox <- msg }
	go m.startFollower()
	t.Cleanup(m.Close)
	return m, inbox
}

// soakDeliver hands one message to the model and evaluates everything the model
// asked for in return, the way the event loop does.
func soakDeliver(t *testing.T, m *model, msg tea.Msg) {
	t.Helper()
	_, cmd := m.Update(msg)
	runCmdTree(t, m, cmd)
}

// soakNextArrival drains the model's inbox, delivering every message in order,
// until a follower window carrying the head the caller expects lands on the
// model.
//
// Waiting on the message rather than on a duration is what makes the soak
// race-free: the arrival is the proof that the watcher noticed, the follower
// extracted and the model applied — a deadline that fails the test, never a
// synchronization step.
//
// A window describing an earlier change is drained, not fatal: the inbox is a
// queue that holds everything the follower emitted since the last check, and a
// window that arrived before this stage began says nothing about whether this
// stage's change was noticed. The head is what must match before the deadline,
// and the last window seen is what the deadline reports — so a watcher that
// went silent names the stale head it is stuck on instead of timing out mute.
func soakNextArrival(t *testing.T, m *model, inbox chan tea.Msg, wantHead, stage string) {
	t.Helper()
	deadline := time.NewTimer(soakArrivalTimeout)
	defer deadline.Stop()
	last := "<none>"
	for {
		select {
		case msg := <-inbox:
			soakDeliver(t, m, msg)
			if _, ok := msg.(windowMsg); !ok {
				continue
			}
			if m.win.Head == nil {
				last = "<none>"
				continue
			}
			last = *m.win.Head
			if last == wantHead {
				return
			}
		case <-deadline.C:
			t.Fatalf("%s: no window carried head %s within %v — the last one to reach the model carried %s, which is an emission that does not describe the change the stage made",
				stage, wantHead, soakArrivalTimeout, last)
		}
	}
}

// soakPress drives one key through the model's own key path and evaluates what
// it asked for, so a stressor exercises the same dispatch a user's key does.
func soakPress(t *testing.T, m *model, msg tea.KeyPressMsg) {
	t.Helper()
	runCmdTree(t, m, pressKey(m, msg))
}

// soakCommit makes a real commit and returns the head it produced.
func soakCommit(t *testing.T, repo, name, message string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repo, name), []byte(message+"\n"), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	soakGit(t, repo, "add", name)
	soakGit(t, repo, "commit", "-q", "-m", message)
	return strings.TrimSpace(soakGit(t, repo, "rev-parse", "HEAD"))
}

// soakBranch creates a branch carrying one commit the main branch does not have,
// so a checkout between them moves HEAD and the follower has something to notice.
// It returns the branch's name and the head it points at.
//
// The branch is a fixture the caller is expected to delete again: the watch layer
// holds descriptors for every live ref, so a stressor that mints refs and leaves
// them behind measures the ref count rather than a leak.
func soakBranch(t *testing.T, repo, branch string) (string, string) {
	t.Helper()
	soakGit(t, repo, "checkout", "-q", "-b", branch)
	head := soakCommit(t, repo, "soak-side.txt", "a commit only the side branch carries")
	soakGit(t, repo, "checkout", "-q", soakMainBranch)
	return branch, head
}

// TestSoakLeakFree is ROBUST-02's in-process instrument: a baseline of the live
// goroutine count and the open descriptor count after the model has settled, the
// four stressors this phase introduced applied in sequence, an assertion that
// both counts return to that baseline after each of them, and a final proof that
// the watcher is still firing.
//
// The final step is not decoration. A process with a stable goroutine count and
// a dead watcher passes every count assertion and fails the product, and
// asserting liveness is what distinguishes the two.
func TestSoakLeakFree(t *testing.T) {
	repo := soakRepo(t)
	m, inbox := soakModel(t, repo)

	// Settle first: the opening emission is the evidence that the follower and
	// the watcher are up, which is the state the baseline is a baseline of.
	head := strings.TrimSpace(soakGit(t, repo, "rev-parse", "HEAD"))
	soakNextArrival(t, m, inbox, head, "the opening emission")
	base := soakBaseline(t)
	t.Logf("settled baseline: %d goroutines, %d descriptors", base.goroutines, base.descriptors)

	// Stressor one: commits. Each one is a real commit and the arrival that
	// follows it is the real follower's, so the extraction path is exercised
	// rather than simulated.
	for i := 0; i < soakIterations; i++ {
		want := soakCommit(t, repo, fmt.Sprintf("soak-commit-%d.txt", i), fmt.Sprintf("soak commit %d", i))
		soakNextArrival(t, m, inbox, want, "a commit")
	}
	soakSettle(t, base, "the commit stressor")

	// Stressor two: ref and worktree churn, run as a round trip. The two
	// branches must differ, or HEAD would not move and there would be nothing
	// to arrive; the linked worktree is created outside the repository under
	// test, because a fixture inside it would be litter the repository's own
	// digest would then be measuring.
	//
	// The stressor tears its own fixtures down and the settle runs afterwards,
	// which is the shape that can actually return to the baseline. The watch
	// layer holds one descriptor per live ref — fsnotify's kqueue backend
	// mirrors inotify by watching every file inside a watched directory — and
	// releases that descriptor when the ref goes away. A soak that left the
	// branches behind would be measuring the branch count, not a leak, and the
	// round trip is what distinguishes the two: the same refs created and
	// deleted must cost nothing, while anything the stressor allocates and does
	// not release shows up here.
	side, sideHead := soakBranch(t, repo, soakSideBranch)
	worktree := filepath.Join(t.TempDir(), "linked")
	// The linked worktree carries its own branch at the side branch's commit:
	// git refuses to check out a branch that is already checked out elsewhere,
	// and the point of the fixture is the second worktree's existence in the
	// shared git dir, not which name its HEAD has.
	soakGit(t, repo, "worktree", "add", "-q", "-b", soakLinkedBranch, worktree, side)
	soakGit(t, repo, "checkout", "-q", soakMainBranch)
	for i := 0; i < soakIterations; i++ {
		soakGit(t, repo, "checkout", "-q", side)
		soakNextArrival(t, m, inbox, sideHead, "a checkout onto the side branch")
		// The linked worktree moves too, so the follower sees a HEAD change in
		// a worktree the shared ref tree does not describe. It toggles between
		// its own branch and a detached head: git refuses to check the same
		// branch out twice, and the event being exercised is this worktree's
		// HEAD moving, not which name it lands on.
		soakGit(t, repo, "-C", worktree, "checkout", "-q", "--detach")
		soakGit(t, repo, "-C", worktree, "checkout", "-q", soakLinkedBranch)
		mainHead := strings.TrimSpace(soakGit(t, repo, "rev-parse", soakMainBranch))
		soakGit(t, repo, "checkout", "-q", soakMainBranch)
		soakNextArrival(t, m, inbox, mainHead, "a checkout back onto main")
	}
	soakGit(t, repo, "worktree", "remove", "--force", worktree)
	soakGit(t, repo, "worktree", "prune")
	soakGit(t, repo, "branch", "-D", soakLinkedBranch)
	soakGit(t, repo, "branch", "-D", side)
	soakSettle(t, base, "the ref and worktree churn stressor")

	// Stressor three: view switches. Each entry builds a real planning source —
	// a watcher and a parse — and each exit destroys it, which is the per-entry
	// lifetime D-14 gave the recap. The pair is the assertion, and the stressor
	// ends outside the view: a settle taken while the recap is on screen would
	// measure the descriptors a live plan legitimately sits on, not what the
	// exits released. The way out is the root's Esc now — Tab walks the recap's
	// block focus — and it is the same teardown either key used to reach.
	for i := 0; i < soakIterations; i++ {
		soakPress(t, m, tabMsg()) // into the recap: the entry builds the source
		soakPress(t, m, escMsg()) // and back out: the exit is what destroys it
	}
	soakSettle(t, base, "the view-switch stressor")

	// Stressor four: command runs, driven through the model rather than by
	// calling the runner directly, so the run's result message, its page state
	// and its generation bookkeeping are all exercised. A soak that bypassed the
	// model would prove the runner is clean and say nothing about the tool.
	soakPress(t, m, tabMsg())
	for i := 0; i < soakIterations; i++ {
		soakPress(t, m, keyMsg('B'))
		held := m.measuredRun(runBuild)
		if !held.held || held.err != nil || held.res.ExitCode != 0 {
			t.Fatalf("run %d: the configured command was not accepted by the model (held=%v err=%v exit=%d) — a stressor that never ran proves nothing about accumulation",
				i, held.held, held.err, held.res.ExitCode)
		}
	}
	soakPress(t, m, escMsg())
	soakSettle(t, base, "the command-run stressor")

	// The end: the system still works. A stable goroutine count with a dead
	// watcher passes every assertion above and fails the product, and this is
	// what distinguishes the two.
	want := soakCommit(t, repo, "soak-liveness.txt", "the commit that proves the watcher is alive")
	soakNextArrival(t, m, inbox, want, "the watcher-liveness commit")
}
