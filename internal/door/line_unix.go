//go:build !windows

package door

import (
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// Socket opens a socket inherited from the BBS. Its blocking mode is shared
// with the BBS, so it is left as it is: os.NewFile copes with either.
func Socket(handle int) (io.ReadWriteCloser, error) {
	var st syscall.Stat_t
	if err := syscall.Fstat(handle, &st); err != nil {
		return nil, err
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFSOCK {
		return nil, syscall.ENOTSOCK
	}
	f := os.NewFile(uintptr(handle), "socket")
	if f == nil {
		return nil, os.ErrInvalid
	}
	return f, nil
}

// RawConsole puts standard input in raw mode if it is a terminal, and returns
// what undoes it.
func RawConsole() func() {
	st, err := os.Stdin.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return func() {}
	}
	stty := func(args ...string) (string, error) {
		c := exec.Command("stty", args...)
		c.Stdin = os.Stdin
		out, err := c.Output()
		return strings.TrimSpace(string(out)), err
	}
	old, err := stty("-g")
	if err != nil {
		return func() {}
	}
	_, _ = stty("raw", "-echo")
	return func() { _, _ = stty(old) }
}
