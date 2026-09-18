//go:build unix

package gsd

import (
	"os"
	"syscall"
)

// inodeOf returns a file's inode number.
//
// The inode is what makes a same-size, same-mtime replacement visible to the
// fingerprint: rewriting a file in place keeps its size and can keep a coarse
// mtime, but never its identity. syscall.Stat_t is the structure every Unix
// this tool runs on carries.
func inodeOf(info os.FileInfo) uint64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Ino)
	}
	return 0
}
