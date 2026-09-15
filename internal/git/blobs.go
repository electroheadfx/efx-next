package git

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
)

// ErrObjectMissing reports that git does not have the requested object. A
// caller may legitimately ask for one — a path that has just been deleted, a
// tree entry whose object has not been written yet — and that has to stay
// distinguishable from a broken pipe, because a missing object leaves the
// batch usable and a framing failure does not.
var ErrObjectMissing = errors.New("object not found")

// errBatchClosed is what Read reports once Close has run. It is deliberately
// unexported: the useful response to a closed batch is to stop reading from it.
var errBatchClosed = errors.New("blob batch is closed")

// BlobBatch reads object contents over one long-lived `git cat-file --batch`:
// the per-object cost is a line out and a length-delimited read back, instead
// of a process spawn per file.
//
// Read and Close take an internal lock, so they may be called from any
// goroutine; two reads must not interleave, because the replies are only
// attributable to their requests in order.
type BlobBatch struct {
	stream *gitStream
	rd     *bufio.Reader
	mu     sync.Mutex
	closed bool
	reaped bool
	err    error
}

// NewBlobBatch starts the batch process. The batch owns it until Close, which
// must be called to reap it: an unclosed batch leaks the process and its pipes.
func NewBlobBatch(ctx context.Context, dir string) (*BlobBatch, error) {
	s, err := startGitIn(ctx, dir, "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	return &BlobBatch{stream: s, rd: bufio.NewReader(s.stdout)}, nil
}

// Read returns the contents of the object named by oid.
//
// Each request is one line; each reply is a header naming the object, its type
// and its size, then exactly that many bytes, then one newline. An object git
// does not have is answered with a header that carries no body and no
// delimiter at all — that asymmetry is the trap. A reader that always consumed
// a trailing byte after a header would eat the first byte of the next reply,
// and every reply after it would be attributed to the wrong request. It is why
// the body is read as an exact length rather than line by line, and why the
// missing case returns without consuming anything further.
//
// A missing object is an answer, not a failure: ErrObjectMissing comes back and
// the batch stays usable. Every other error is terminal — once a reply cannot
// be read to its end the framing is desynchronized — so the process is reaped
// and every later read returns the same error.
func (b *BlobBatch) Read(oid string) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.err != nil {
		return nil, b.err
	}
	if b.closed {
		return nil, fmt.Errorf("%s: %w", b.stream.describe(), errBatchClosed)
	}
	if oid == "" || strings.ContainsAny(oid, "\r\n") {
		// Refusing beats framing it: requests are line-delimited, so an
		// embedded newline would send a second request the caller never made.
		return nil, fmt.Errorf("git blob batch: invalid object name %q", oid)
	}
	if _, err := io.WriteString(b.stream.stdin, oid+"\n"); err != nil {
		return nil, b.fail("writing request", err)
	}
	header, err := b.rd.ReadString('\n')
	if err != nil {
		return nil, b.fail("reading reply header", err)
	}
	fields := strings.Fields(header)
	if len(fields) == 2 && fields[1] == "missing" {
		return nil, fmt.Errorf("%s: %s: %w", b.stream.describe(), oid, ErrObjectMissing)
	}
	if len(fields) != 3 {
		return nil, b.fail("reading reply header", fmt.Errorf("unexpected header %q", strings.TrimRight(header, "\n")))
	}
	size, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil {
		return nil, b.fail("reading reply header", fmt.Errorf("unreadable size %q: %w", fields[2], err))
	}
	if size < 0 {
		return nil, b.fail("reading reply header", fmt.Errorf("negative size %d", size))
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(b.rd, body); err != nil {
		return nil, b.fail("reading reply body", err)
	}
	delim, err := b.rd.ReadByte()
	if err != nil {
		return nil, b.fail("reading body delimiter", err)
	}
	if delim != '\n' {
		return nil, b.fail("reading body delimiter", fmt.Errorf("expected a newline, got %q", delim))
	}
	return body, nil
}

// Close ends the batch and reaps its process. Calling it more than once is
// fine: a second Close returns nil rather than complaining about pipes that are
// already shut, because the common shape is a defer beside an error path that
// also closes.
//
// Closing stdin is what ends it: cat-file answers whatever is outstanding and
// exits at EOF. Its output is drained first so it cannot die of a broken pipe
// on the way out, and only then is it reaped.
func (b *BlobBatch) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil
	}
	b.closed = true
	if b.reaped {
		return b.err
	}
	b.reaped = true
	_ = b.stream.stdin.Close()
	_, _ = io.Copy(io.Discard, b.stream.stdout)
	_ = b.stream.stdout.Close()
	return b.stream.wait()
}

// fail retires the batch after a framing error: the process is reaped first,
// because git's stderr only becomes safe to read once Wait has returned, and
// the error that comes back carries it.
func (b *BlobBatch) fail(op string, err error) error {
	root := fmt.Errorf("%s: %w", op, err)
	if !b.reaped {
		b.reaped = true
		_ = b.stream.stdin.Close()
		_ = b.stream.stdout.Close()
		_ = b.stream.wait()
	}
	b.err = b.stream.wrap(root)
	return b.err
}
