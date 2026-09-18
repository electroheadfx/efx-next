//go:build !unix

package gsd

import "os"

// inodeOf reports 0 where the platform's stat structure carries no inode
// number (Windows): file identity is unavailable rather than wrong, and the
// fingerprint falls back to the size-and-mtime pair, which catches every
// change but a same-size in-place rewrite that leaves the mtime untouched.
func inodeOf(os.FileInfo) uint64 { return 0 }
