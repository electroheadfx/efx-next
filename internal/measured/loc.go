package measured

import (
	"bytes"
	"context"
	"errors"
	"io"
	"time"

	"github.com/hhatto/gocloc"

	"github.com/electroheadfx/efx-next/internal/git"
)

// Exclusion is one file the chain kept out of the measurement, and the rule
// that kept it out.
type Exclusion struct {
	// Path is the file's repository-relative path in the measured commit.
	Path string

	// Rule is the rule that excluded it, drawn from the chain's closed
	// vocabulary: an element of DefaultExcludeDirs or DefaultExcludeSuffixes,
	// one of the RuleGenerated* constants, or the configured entry as the user
	// wrote it.
	Rule string
}

// The reasons a file can appear in LOCResult.Failed.
//
// They are a small closed set of sentences rather than a wrapped error, because
// the result is a value a renderer holds and a test compares: an error value
// cannot be rendered, and two errors that describe the same failure are not
// equal to each other.
const (
	// ReasonObjectMissing is a path the commit's tree lists whose contents the
	// repository no longer holds — a shallow or partly fetched clone, or an
	// object pruned after the tree was written.
	ReasonObjectMissing = "missing from the object database"

	// ReasonUnreadable is a blob the batch could not deliver: a failed
	// invocation, a reply stream that lost its framing, or a cancelled
	// measurement. The count is one file short and names which file.
	ReasonUnreadable = "unreadable"
)

// Failure is one file the measurement could not read at all, and why.
//
// Such a file is in none of the totals, not even as a zero: a file that was not
// counted is a different fact from a file with nothing in it.
type Failure struct {
	// Path is the file's repository-relative path in the measured commit.
	Path string

	// Reason is one of the Reason* constants.
	Reason string
}

// LOCResult is one commit's line count: the three figures D-15 asks for, the
// four ways a file can be missing from them, and the provenance that makes the
// figure cacheable.
//
// Code, Comment and Blank are three numbers rather than one because a single
// total conflates a large commented file with a large code file — a distinction
// a maintainer reads this figure to make.
//
// The four lists are the transparency requirement made structural (KPI-02,
// T-05-24). A renderer handed this value holds the material to qualify the
// figure whether or not it chooses to show it; a total that travelled without
// them could be presented as complete by a caller that never knew better.
//
// All four lists are non-nil even when empty — the shape this project's
// published models use — so a renderer ranges over them without a nil guard and
// two results with nothing to report compare equal.
//
// Files counts the files that were counted, and so excludes every file named in
// the four lists. An incomplete measurement is never presented as a complete
// one: a file the counter could not read in full is reported rather than folded
// into a total as a short count.
type LOCResult struct {
	// Code, Comment and Blank are the three figures, summed over counted files.
	Code    int
	Comment int
	Blank   int

	// Files is how many files those figures came from.
	Files int

	// Excluded names every file the chain kept out, with the rule that kept it
	// out. It is not a failure: these files were left out on purpose.
	Excluded []Exclusion

	// Unresolved names every file whose language could not be determined, and
	// which is therefore counted nowhere. It is kept apart from Failed because
	// the file was read perfectly well — there is simply no rule that says how
	// to count it.
	Unresolved []string

	// Failed names every file the measurement could not read, with the reason.
	Failed []Failure

	// Partial names every file the counter could not read in full. Nothing of
	// such a file is in the totals: a truncated count is not a smaller count,
	// it is a wrong one.
	Partial []string

	// Commit is the commit the blobs were taken from. It is what makes the
	// figure cacheable rather than merely cached: a caller holding this result
	// and a new HEAD can tell whether the figure still describes HEAD.
	Commit string

	// MeasuredAt is the instant the walk returned.
	MeasuredAt time.Time
}

// scannerCap is the largest line the counting library's internal scanner can
// hand to its own classifier: it sets a one-megabyte ceiling on the buffer a
// line has to fit in, and a line that does not fit makes the scan stop there.
//
// The number is the library's, restated here because the library discards the
// scanner's error and returns a count as though the file had ended. If a future
// version raises it, this detector reports a file as partial that the counter
// in fact counted in full — a false positive that costs a file its place in the
// totals and is visible in the result, where the opposite mistake is a silent
// short count.
const scannerCap = 1024 * 1024

// countingReader counts how many bytes a reader has handed out.
//
// It exists to answer the one question the counter does not: did it read the
// blob to the end? A scanner that gave up on an over-long line reports neither
// the failure nor how far it got.
type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// hasOverlongLine reports whether any line of content is at least cap bytes
// long — the condition under which the library's scanner cannot produce a
// token for it, whatever it does with the rest of the file.
//
// It is checked as well as the byte count because the two catch different
// things. The byte count catches every way the counter can stop early, which is
// what actually makes a count wrong. This catches the one case the byte count
// cannot see: a blob of exactly the cap's size with no line break anywhere in
// it, which the scanner consumes in full and then refuses to tokenize, so the
// counter reports nothing at all while looking like a complete read.
//
// What the pair cannot detect: a counter that read every byte, produced a token
// for every line, and still counted one of them wrongly. That is the library's
// arithmetic, and no wrapper around it can check it from outside.
func hasOverlongLine(content []byte, cap int) bool {
	for len(content) > 0 {
		i := bytes.IndexByte(content, '\n')
		if i < 0 {
			return len(content) >= cap
		}
		if i >= cap {
			return true
		}
		content = content[i+1:]
	}
	return false
}

// counted is one file's figures and whether they can be trusted.
type counted struct {
	code    int
	comment int
	blank   int

	// complete is false when the counter did not see the whole file, in which
	// case none of the figures above is safe to add to a total.
	complete bool
}

// countBlob runs the counter over one blob and reports whether the count is
// whole.
func countBlob(name string, content []byte, lang *gocloc.Language, opts *gocloc.ClocOptions) counted {
	c := &countingReader{r: bytes.NewReader(content)}
	cf := gocloc.AnalyzeReader(name, lang, c, opts)
	return counted{
		code:     int(cf.Code),
		comment:  int(cf.Comments),
		blank:    int(cf.Blanks),
		complete: c.n == int64(len(content)) && !hasOverlongLine(content, scannerCap),
	}
}

// Loc counts the lines of a commit's blobs.
//
// It takes the commit rather than reading the working tree because D-14 makes
// the figure a function of the commit alone: an unsaved edit cannot move it,
// and the same commit yields the same result on any machine, which is what
// makes the caller's cache correct rather than merely fast.
//
// For each path the commit's tree lists, the chain's path stage runs first and
// only a path it admitted costs a blob read — the ordering is the performance
// contract, and it is visible in the shape of this function rather than left to
// the reader to infer. An admitted blob is then put to the chain's content
// stage and to the language resolver before anything is counted.
//
// Every way a file can fall out of the totals is recorded in the result: kept
// out by a rule, of no resolvable language, unreadable, or readable only in
// part. Only a file that survives all of it is counted, and only counted files
// are in Files.
//
// The error return is for a walk that could not be completed at all — a
// repository that cannot be read, a commit that does not exist, a cancelled
// context. It is deliberately not used for a file that could not be counted,
// because those are results the caller has to be able to show.
func Loc(ctx context.Context, root, commit string, cfg Config) (LOCResult, error) {
	batch, err := git.NewBlobBatch(ctx, root)
	if err != nil {
		return LOCResult{}, err
	}
	// Close releases the child process behind the batch. Its error is dropped
	// rather than woven into the result: by the time it runs the figures are
	// already computed, and failing to reap a process the walk has finished
	// with cannot change what was counted.
	defer func() { _ = batch.Close() }()

	excluder := NewExcluder(cfg)

	// One options value for the whole walk, and never nil. The counter
	// dereferences it on its first statement, so a nil would be a panic — and a
	// panic raised inside a tea.Cmd takes the whole program down on a key press
	// (T-05-19). NewClocOptions is the library's own constructor for it; the
	// zero value of the struct is not a substitute, because the counter reads
	// the maps it initialises. It is built once here rather than per file
	// because nothing in it varies from one file to the next.
	opts := gocloc.NewClocOptions()

	res := LOCResult{
		Excluded:   []Exclusion{},
		Unresolved: []string{},
		Failed:     []Failure{},
		Partial:    []string{},
		Commit:     commit,
		MeasuredAt: time.Now(),
	}

	err = git.HeadTree(ctx, root, commit, func(blob git.TrackedBlob) error {
		if d := excluder.Path(blob.Path); d.Excluded {
			res.Excluded = append(res.Excluded, Exclusion{Path: blob.Path, Rule: d.Rule})
			return nil
		}

		content, err := batch.Read(blob.OID)
		if err != nil {
			reason := ReasonUnreadable
			if errors.Is(err, git.ErrObjectMissing) {
				reason = ReasonObjectMissing
			}
			res.Failed = append(res.Failed, Failure{Path: blob.Path, Reason: reason})
			return nil
		}

		if d := excluder.Content(content); d.Excluded {
			res.Excluded = append(res.Excluded, Exclusion{Path: blob.Path, Rule: d.Rule})
			return nil
		}

		lang, ok := LanguageFor(blob.Path)
		if !ok {
			res.Unresolved = append(res.Unresolved, blob.Path)
			return nil
		}

		c := countBlob(blob.Path, content, lang, opts)
		if !c.complete {
			res.Partial = append(res.Partial, blob.Path)
			return nil
		}

		res.Code += c.code
		res.Comment += c.comment
		res.Blank += c.blank
		res.Files++
		return nil
	})
	if err != nil {
		return LOCResult{}, err
	}
	return res, nil
}
