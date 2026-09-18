package tui

// This file proves the planning source against a real filesystem: every leg
// below builds a temporary `.planning/` tree, starts the real watcher on it and
// writes to it the way an agent would. No part of the filesystem is mocked —
// the debounce, the kernel notifications and the serialized parse are the
// production ones — and the source's own messages, never an assertion on its
// internals, are what the legs read.

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/electroheadfx/efx-next/internal/gsd"
)

// parseProbe is the parse seam the tests drive: it counts every call and the
// deepest concurrency it ever saw, signals each start, and can hold every parse
// open so a write can land while one is in flight.
type parseProbe struct {
	mu      sync.Mutex
	calls   int
	live    int
	maxLive int
	gate    chan struct{}

	// started is signalled once per parse. It is buffered and never blocking,
	// so a parse can be signalled even when the test is not listening.
	started chan struct{}
}

func newParseProbe() *parseProbe {
	return &parseProbe{started: make(chan struct{}, 16)}
}

func (p *parseProbe) parse() (gsd.Model, error) {
	p.mu.Lock()
	p.calls++
	p.live++
	if p.live > p.maxLive {
		p.maxLive = p.live
	}
	gate := p.gate
	p.mu.Unlock()

	select {
	case p.started <- struct{}{}:
	default:
	}
	if gate != nil {
		<-gate
	}

	p.mu.Lock()
	p.live--
	p.mu.Unlock()
	return gsd.Model{}, nil
}

// block makes every parse wait until release is called: it is how a leg holds
// one parse open and writes while it is in flight. It first drains the start
// signals earlier parses left behind, so the awaitStart that follows waits for
// the parse this gate will hold rather than for one that has already finished.
func (p *parseProbe) block() {
	p.mu.Lock()
	defer p.mu.Unlock()
drain:
	for {
		select {
		case <-p.started:
		default:
			break drain
		}
	}
	p.gate = make(chan struct{})
}

// blockOff lets the held parses finish.
func (p *parseProbe) blockOff() {
	p.mu.Lock()
	gate := p.gate
	p.gate = nil
	p.mu.Unlock()
	if gate != nil {
		close(gate)
	}
}

func (p *parseProbe) counts() (calls, maxLive int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls, p.maxLive
}

// awaitStart waits for one parse to signal that it has begun.
func (p *parseProbe) awaitStart(t *testing.T, d time.Duration) {
	t.Helper()
	select {
	case <-p.started:
	case <-time.After(d):
		t.Fatal("no parse started within the wait window")
	}
}

// planningTree builds the smallest real tree the recap is about: a `.planning/`
// directory with one artifact in it.
func planningTree(t *testing.T) (root, planning string) {
	t.Helper()
	root = t.TempDir()
	planning = filepath.Join(root, ".planning")
	if err := os.MkdirAll(planning, 0o755); err != nil {
		t.Fatalf("create %s: %v", planning, err)
	}
	writePlanningFile(t, filepath.Join(planning, "ROADMAP.md"), "# Roadmap\n")
	return root, planning
}

// writePlanningFile writes one artifact the way an agent's tool would: the file
// is the thing written, the directory being watched sees the event.
func writePlanningFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// testPlanningSource builds one production source over root and starts it, with
// every message it emits landing on the returned channel. The source is closed
// when the test ends, so a leg cannot leak a watcher into the next one.
func testPlanningSource(t *testing.T, root string, probe *parseProbe) (planningSource, chan tea.Msg) {
	t.Helper()
	msgs := make(chan tea.Msg, 32)
	src, err := newPlanningSource(root, probe.parse, 7, func(msg tea.Msg) { msgs <- msg })
	if err != nil {
		t.Fatalf("newPlanningSource(%q): %v", root, err)
	}
	t.Cleanup(func() { _ = src.Close() })
	go src.Run()
	return src, msgs
}

// awaitParse drains messages until one parse result lands, returning everything
// it passed: the busy announcement rides ahead of the parse it accompanies, so
// a leg asserts on the sequence rather than assuming the first message is the
// parse.
func awaitParse(t *testing.T, msgs <-chan tea.Msg, d time.Duration) ([]tea.Msg, planningMsg) {
	t.Helper()
	deadline := time.After(d)
	var seen []tea.Msg
	for {
		select {
		case msg := <-msgs:
			seen = append(seen, msg)
			if pm, ok := msg.(planningMsg); ok {
				return seen, pm
			}
		case <-deadline:
			t.Fatalf("no parsing result within %s (saw %d messages)", d, len(seen))
		}
	}
}

// assertSilent fails the leg if any message at all arrives within d: over a
// quiet tree the source has nothing to say, and the timer that never fires is
// the zero-polling contract itself.
func assertSilent(t *testing.T, msgs <-chan tea.Msg, d time.Duration) {
	t.Helper()
	select {
	case msg := <-msgs:
		t.Fatalf("the source emitted %T while nothing was written", msg)
	case <-time.After(d):
	}
}

// TestRecapSource is RECAP-03's foundation: the planning source coalesces a
// burst, parses after the debounce and not before it, never runs two parses at
// once, says nothing over a quiet tree, and stops dead when it is closed.
func TestRecapSource(t *testing.T) {
	t.Run("one write parses once, after the debounce and not before it", func(t *testing.T) {
		root, planning := planningTree(t)
		probe := newParseProbe()
		_, msgs := testPlanningSource(t, root, probe)

		// The opening parse: Run's first act, and the one view entry promises.
		seen, opening := awaitParse(t, msgs, 3*time.Second)
		if len(seen) != 1 {
			t.Fatalf("the opening parse posted %d messages, want exactly one: %+v", len(seen), seen)
		}
		if opening.gen != 7 {
			t.Fatalf("the opening parse carries epoch %d, want 7", opening.gen)
		}

		writePlanningFile(t, filepath.Join(planning, "ROADMAP.md"), "# Roadmap\n\n- phase one\n")

		// The busy announcement is immediate — that is what it is for — but the
		// parse it precedes may not run before the window closes.
		busy := <-msgs
		if _, ok := busy.(planningBusyMsg); !ok {
			t.Fatalf("the write posted %T first, want the busy announcement", busy)
		}
		select {
		case msg := <-msgs:
			t.Fatalf("a parse ran before the debounce window closed: %T", msg)
		case <-time.After(planningDebounceWindow / 4):
		}

		awaitParse(t, msgs, 3*time.Second)
		if calls, _ := probe.counts(); calls != 2 {
			t.Fatalf("one write produced %d parses, want 2 (the opening read and the write)", calls)
		}
		assertSilent(t, msgs, 3*planningDebounceWindow)
	})

	t.Run("a burst inside one window coalesces into one parse", func(t *testing.T) {
		root, planning := planningTree(t)
		probe := newParseProbe()
		_, msgs := testPlanningSource(t, root, probe)
		awaitParse(t, msgs, 3*time.Second)

		for i := range 5 {
			writePlanningFile(t, filepath.Join(planning, "PLAN-"+string(rune('a'+i))+".md"), "plan\n")
		}

		awaitParse(t, msgs, 3*time.Second)
		assertSilent(t, msgs, 3*planningDebounceWindow)
		if calls, _ := probe.counts(); calls != 2 {
			t.Fatalf("five writes inside one window produced %d parses, want exactly one beyond the opening read", calls)
		}
	})

	t.Run("a quiet tree parses nothing", func(t *testing.T) {
		root, _ := planningTree(t)
		probe := newParseProbe()
		_, msgs := testPlanningSource(t, root, probe)
		awaitParse(t, msgs, 3*time.Second)

		assertSilent(t, msgs, 4*planningDebounceWindow)
		if calls, _ := probe.counts(); calls != 1 {
			t.Fatalf("a quiet tree ran %d parses, want only the opening read", calls)
		}
	})

	t.Run("a write during a parse yields exactly one further parse, never two at once", func(t *testing.T) {
		root, planning := planningTree(t)
		probe := newParseProbe()
		_, msgs := testPlanningSource(t, root, probe)
		awaitParse(t, msgs, 3*time.Second)

		// Hold the next parse open, then write: the parse starts and stays in
		// flight while the second write lands.
		probe.block()
		writePlanningFile(t, filepath.Join(planning, "ROADMAP.md"), "first\n")
		probe.awaitStart(t, 3*time.Second)
		writePlanningFile(t, filepath.Join(planning, "STATE.md"), "second\n")
		probe.blockOff()

		// The in-flight parse posts its result, the write that landed during it
		// arms the debounce, and exactly one further parse follows.
		awaitParse(t, msgs, 3*time.Second)
		awaitParse(t, msgs, 3*time.Second)
		assertSilent(t, msgs, 3*planningDebounceWindow)

		calls, maxLive := probe.counts()
		if calls != 3 {
			t.Fatalf("the held write produced %d parses, want 3 (opening, held, and one further)", calls)
		}
		if maxLive != 1 {
			t.Fatalf("%d parses ran concurrently, want at most 1", maxLive)
		}
	})

	t.Run("Close stops the watcher and the timer and is idempotent", func(t *testing.T) {
		root, planning := planningTree(t)
		probe := newParseProbe()
		src, msgs := testPlanningSource(t, root, probe)
		awaitParse(t, msgs, 3*time.Second)

		if err := src.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if err := src.Close(); err != nil {
			t.Fatalf("second Close: %v", err)
		}

		writePlanningFile(t, filepath.Join(planning, "ROADMAP.md"), "after close\n")
		assertSilent(t, msgs, 3*planningDebounceWindow)
		if calls, _ := probe.counts(); calls != 1 {
			t.Fatalf("a closed source ran %d parses, want only the opening read", calls)
		}
	})

	t.Run("a root that cannot be watched fails typed, naming the path", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "not-a-repository")
		_, err := newPlanningSource(missing, newParseProbe().parse, 1, func(tea.Msg) {})
		if err == nil {
			t.Fatal("a root that cannot be watched registered anyway")
		}
		var typed *planningWatchError
		if !errors.As(err, &typed) {
			t.Fatalf("the failure is not the source's typed error: %T: %v", err, err)
		}
		if !strings.Contains(err.Error(), "not-a-repository") {
			t.Fatalf("the failure does not name the path it could not watch: %v", err)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("the failure does not unwrap to its cause: %v", err)
		}
	})
}
