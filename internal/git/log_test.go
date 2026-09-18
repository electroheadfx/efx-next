package git_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/electroheadfx/efx-next/internal/git"
	"github.com/electroheadfx/efx-next/internal/log"
)

// testClock is the fixed seed time for the test repositories' commits
// (2026-01-01T00:00:00Z). Every helper invocation advances it by one second so
// log order is deterministic instead of resolving timestamp ties.
const testClock = 1767225600

// testHome is an empty HOME for the test repositories' git invocations: with
// no user or system config in scope, commit identity, dates and formats come
// only from the environment this file sets.
var testHome string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "efx-next-git-test-home")
	if err != nil {
		panic(err)
	}
	testHome = dir
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// repo is a scratch repository whose git invocations run with a fixed
// identity and a strictly increasing clock.
type repo struct {
	t     *testing.T
	dir   string
	clock int64
}

func newRepo(t *testing.T, commits int) *repo {
	t.Helper()
	r := &repo{t: t, dir: t.TempDir(), clock: testClock}
	r.git("init", "-q", "-b", "main")
	for i := 0; i < commits; i++ {
		r.commit(fmt.Sprintf("file-%03d.txt", i))
	}
	return r
}

// initBranchyRepo builds a repository with two merged side branches and 14
// reachable commits (verified below), so the graph renderer must draw real
// lanes instead of the single leading `* ` of a linear history.
func initBranchyRepo(t *testing.T) *repo {
	t.Helper()
	r := newRepo(t, 3) // main: file-000..002
	r.git("checkout", "-q", "-b", "topic")
	for i := 0; i < 3; i++ {
		r.commit(fmt.Sprintf("topic-%d.txt", i))
	}
	r.git("checkout", "-q", "main")
	r.commit("main-3.txt")
	r.git("merge", "-q", "--no-ff", "-m", "merge topic", "topic")
	r.commit("main-4.txt")
	r.git("checkout", "-q", "-b", "second", "main~1")
	r.commit("second-0.txt")
	r.git("checkout", "-q", "main")
	r.git("merge", "-q", "--no-ff", "-m", "merge second", "second")
	r.commit("main-5.txt")
	r.commit("main-6.txt")
	r.commit("main-7.txt")
	if got := strings.TrimSpace(r.git("rev-list", "--count", "--all")); got != "14" {
		t.Fatalf("branchy fixture has %s reachable commits, want 14", got)
	}
	return r
}

// git runs one git command in the scratch repository with a hermetic
// environment, and fails the test on a non-zero exit.
func (r *repo) git(args ...string) string {
	r.t.Helper()
	r.clock++
	date := time.Unix(r.clock, 0).UTC().Format(time.RFC3339)
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(),
		"HOME="+testHome,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test Author",
		"GIT_AUTHOR_EMAIL=author@example.com",
		"GIT_COMMITTER_NAME=Test Committer",
		"GIT_COMMITTER_EMAIL=committer@example.com",
		"GIT_AUTHOR_DATE="+date,
		"GIT_COMMITTER_DATE="+date,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %s in %s: %v\n%s", strings.Join(args, " "), r.dir, err, out)
	}
	return string(out)
}

// commit adds one uniquely named file and commits it.
func (r *repo) commit(name string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.dir, name), []byte(name+"\n"), 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.git("add", name)
	r.git("commit", "-q", "-m", "add "+name)
}

func (r *repo) gitDir() string {
	r.t.Helper()
	return strings.TrimSpace(r.git("rev-parse", "--absolute-git-dir"))
}

func newToken(t *testing.T) string {
	t.Helper()
	token, err := git.NewToken()
	if err != nil {
		t.Fatalf("NewToken: %v", err)
	}
	return token
}

// countTokenLines counts commit rows (lines carrying the sentinel), which is
// the unit --max-count bounds. Raccord lines are extra and are never counted.
func countTokenLines(lines []string, token string) int {
	n := 0
	for _, line := range lines {
		if strings.Contains(line, token) {
			n++
		}
	}
	return n
}

func TestLogArgs(t *testing.T) {
	const token = "0123456789abcdef"
	const skip, limit = 5, 20

	got := git.LogArgs(token, skip+limit)
	want := []string{
		"--no-pager",
		"log",
		"--no-show-signature",
		"--graph",
		"--all",
		"--abbrev=7",
		"--max-count=25",
		"--format=tformat:" + token +
			"%H\x1f%h\x1f%P\x1f%D\x1f%s\x1f%an\x1f%ae\x1f%aI\x1f%cI",
	}
	if len(got) != len(want) {
		t.Fatalf("LogArgs(token, %d) = %q, want %q", skip+limit, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("LogArgs argv[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	for _, arg := range got {
		if arg == "--skip" || strings.HasPrefix(arg, "--skip=") {
			t.Fatalf("argv contains %q: the offset must never be delegated to git (D-02)", arg)
		}
		if strings.Contains(arg, "%C(") {
			t.Fatalf("argv contains a colour placeholder: %q defeats ROBUST-03", arg)
		}
	}
}

func TestNewTokenIsFreshHex(t *testing.T) {
	first, err := git.NewToken()
	if err != nil {
		t.Fatalf("NewToken: %v", err)
	}
	if len(first) != 16 {
		t.Fatalf("NewToken = %q, want 16 hex characters", first)
	}
	second, err := git.NewToken()
	if err != nil {
		t.Fatalf("NewToken: %v", err)
	}
	if first == second {
		t.Fatalf("NewToken returned the same token twice: %q", first)
	}
}

func TestExtractIsBoundedByTheCommitBudget(t *testing.T) {
	gitDir := newRepo(t, 30).gitDir()
	ctx := context.Background()

	for _, budget := range []int{25, 10} {
		token := newToken(t)
		lines, err := git.Extract(ctx, gitDir, budget, token)
		if err != nil {
			t.Fatalf("Extract(budget=%d): %v", budget, err)
		}
		if got := countTokenLines(lines, token); got != budget {
			t.Fatalf("Extract(budget=%d) returned %d commit lines, want %d", budget, got, budget)
		}
		if len(lines) != budget {
			t.Fatalf("Extract(budget=%d) returned %d lines for %d commits; a linear history has no raccord lines",
				budget, len(lines), budget)
		}
		for i, line := range lines {
			if !strings.Contains(line, "add file-") {
				t.Fatalf("Extract(budget=%d) line %d does not come from the scratch repository: %q",
					budget, i, line)
			}
		}
	}
}

func TestOverlappingPagesKeepGraphPrefixes(t *testing.T) {
	r := initBranchyRepo(t)
	gitDir := r.gitDir()
	ctx := context.Background()

	extract := func(budget int) []log.Commit {
		t.Helper()
		token := newToken(t)
		lines, err := git.Extract(ctx, gitDir, budget, token)
		if err != nil {
			t.Fatalf("Extract(budget=%d): %v", budget, err)
		}
		return log.ParseWindow(lines, token).Commits
	}

	short := extract(8)
	long := extract(14)
	if len(long) != 14 {
		t.Fatalf("branchy repository yielded %d commits at depth 14, want 14", len(long))
	}
	if len(short) != 8 {
		t.Fatalf("depth 8 yielded %d commits, want 8", len(short))
	}

	// Every row must come from the scratch repository, or a gitDir regression
	// that walked the host repository would go unnoticed.
	for i, c := range long {
		if !strings.HasPrefix(c.Subject, "add ") && !strings.HasPrefix(c.Subject, "merge ") {
			t.Fatalf("commit %d does not come from the scratch repository: %q", i, c.Subject)
		}
	}

	// A shallower extraction is a strict prefix of a deeper one: --max-count
	// truncates the walk, it never restarts it.
	for i, c := range short {
		if c.Hash != long[i].Hash {
			t.Fatalf("commit %d differs between depths: %s != %s", i, c.Hash, long[i].Hash)
		}
		if c.GraphPrefix != long[i].GraphPrefix {
			t.Fatalf("commit %s: graph prefix %q at depth 8, %q at depth 14",
				c.Hash, c.GraphPrefix, long[i].GraphPrefix)
		}
	}

	// The CLI pages with skip+limit as the extraction budget and then slices:
	// page 2 of size 4 must present exactly the rows the deeper extraction
	// shows, lane columns included (D-02).
	page := log.Slice(short, 4, 4)
	if len(page) != 4 {
		t.Fatalf("Slice(short, 4, 4) returned %d commits, want 4", len(page))
	}
	for i, c := range page {
		if c.Hash != long[4+i].Hash || c.GraphPrefix != long[4+i].GraphPrefix {
			t.Fatalf("page boundary shifted lane columns at commit %s: %q != %q",
				c.Hash, c.GraphPrefix, long[4+i].GraphPrefix)
		}
	}
}
