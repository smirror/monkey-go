//go:build unix

package fileio

import "syscall"

// Also cover a FIFO substituted between Stat and OpenFile.
const nonblock = syscall.O_NONBLOCK
