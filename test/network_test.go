package test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// networkAllowlist is the complete set of `net`-prefixed packages the binary's
// import closure is allowed to contain, as measured from the real module graph.
// Both are pure computation: net/netip is an IP address type and net/url a URL
// parser, and neither imports net, so neither can dial.
//
// Measurement (2026-09-15, local toolchain): the closure is 177 packages; of
// them exactly these two begin with `net`, and crypto/tls is absent. They
// arrive transitively through the Charm stack's terminal and colour handling.
//
// The 176 -> 177 step is Phase 05-01's new internal/measured package, not a
// module addition: 05-02 put github.com/hhatto/gocloc into go.mod as a direct
// require, and a requirement no package imports contributes nothing to the
// closure. gocloc's own six non-stdlib packages (and the ~64 stdlib packages
// behind them) enter only when the LOC walk imports them — which is when this
// number must be re-measured again.
var networkAllowlist = map[string]bool{
	"net/netip": true,
	"net/url":   true,
}

// TestBinaryHasNoNetworkDeps proves RECAP-01's no-network clause against the
// real module graph rather than against a promise: the closure is listed by the
// toolchain itself under GOPROXY=off, and every net-prefixed member must be one
// of the two recorded packages. crypto/tls is checked separately, because an
// HTTP client arrives through it — a future dependency that adds one fails this
// test instead of shipping.
//
// The shell-out shape is the precedent test/static_binary_test.go sets (an
// explicitly built cmd.Env rather than an inherited one, a toolchain failure
// treated as a failure rather than as empty output), and the package count is
// self-checked so a run that printed nothing cannot pass the allowlist
// vacuously.
func TestBinaryHasNoNetworkDeps(t *testing.T) {
	cmd := exec.Command("go", "list", "-deps", filepath.Join("..", "cmd", "efx-next"))
	// The last occurrence of a duplicated key wins (os/exec semantics), so the
	// offline claim is explicit whatever the ambient environment says.
	cmd.Env = append(os.Environ(), "GOPROXY=off")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("GOPROXY=off go list -deps ../cmd/efx-next: %v\n%s", err, stderr.String())
	}

	var pkgs []string
	for _, line := range strings.Split(stdout.String(), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			pkgs = append(pkgs, line)
		}
	}
	if len(pkgs) < 50 {
		t.Fatalf("go list -deps returned only %d packages; the allowlist check would be vacuous", len(pkgs))
	}

	allowed := make([]string, 0, len(networkAllowlist))
	for p := range networkAllowlist {
		allowed = append(allowed, p)
	}
	sort.Strings(allowed)

	var netPkgs []string
	for _, p := range pkgs {
		if strings.HasPrefix(p, "net") {
			netPkgs = append(netPkgs, p)
		}
	}
	for _, p := range netPkgs {
		if !networkAllowlist[p] {
			t.Errorf("the binary's import closure carries %q, which is not in the recorded allowlist %v: "+
				"a network capability entered the artifact", p, allowed)
		}
	}
	if len(netPkgs) == 0 {
		// Not a network failure but a rotted record: the allowlist is only
		// meaningful while something matches it. If the closure legitimately
		// dropped both packages, update the record and this check with it.
		t.Errorf("no net-prefixed package is in the closure at all, so the allowlist %v was never exercised", allowed)
	}
	for _, p := range pkgs {
		if p == "crypto/tls" {
			t.Error("crypto/tls is in the binary's import closure: an HTTP client can now be dialled from the artifact")
		}
	}
	t.Logf("import closure: %d packages; net-prefixed: %v", len(pkgs), netPkgs)
}
