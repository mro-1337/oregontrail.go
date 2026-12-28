//go:build windows

package door

import (
	"io"
	"os"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

type socket struct{ h syscall.Handle }

// wouldBlock is what a socket the BBS left in non-blocking mode says when it
// has nothing to read or no room to write: not an error, just wait.
const wouldBlock = syscall.Errno(10035)

func waiting(err error) bool {
	if err != wouldBlock {
		return false
	}
	time.Sleep(10 * time.Millisecond)
	return true
}

// Socket opens a Winsock socket inherited from the BBS.
func Socket(handle int) (io.ReadWriteCloser, error) {
	var d syscall.WSAData
	if err := syscall.WSAStartup(0x202, &d); err != nil {
		return nil, err
	}
	h := syscall.Handle(handle)
	var typ, n int32 = 0, 4
	const soType = 0x1008
	err := syscall.Getsockopt(h, syscall.SOL_SOCKET, soType, (*byte)(unsafe.Pointer(&typ)), &n)
	if err == nil {
		return &socket{h}, nil
	}
	// Some network add-ons, and Wine, do not know a socket that another
	// program opened. The handle itself still works, as a file.
	if t, e := syscall.GetFileType(h); e == nil && t == syscall.FILE_TYPE_PIPE {
		return &fileSocket{h}, nil
	}
	return nil, err
}

// fileSocket is a socket used through ReadFile and WriteFile.
type fileSocket struct{ h syscall.Handle }

var (
	createEvent = kernel32.NewProc("CreateEventW")
	overlapped  = kernel32.NewProc("GetOverlappedResult")
)

func (s *fileSocket) do(f func(*syscall.Overlapped) error) (int, error) {
	ev, _, err := createEvent.Call(0, 1, 0, 0)
	if ev == 0 {
		return 0, err
	}
	defer syscall.CloseHandle(syscall.Handle(ev))
	o := &syscall.Overlapped{HEvent: syscall.Handle(ev)}
	if err := f(o); err != nil && err != syscall.ERROR_IO_PENDING {
		return 0, err
	}
	n := new(uint32)
	if ok, _, err := overlapped.Call(uintptr(s.h), uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(n)), 1); ok == 0 {
		return 0, err
	}
	return int(*n), nil
}

func (s *fileSocket) Read(b []byte) (int, error) {
	n, err := s.do(func(o *syscall.Overlapped) error { return syscall.ReadFile(s.h, b, nil, o) })
	if n == 0 && err == nil {
		err = io.EOF
	}
	return n, err
}

func (s *fileSocket) Write(b []byte) (int, error) {
	done := 0
	for done < len(b) {
		n, err := s.do(func(o *syscall.Overlapped) error { return syscall.WriteFile(s.h, b[done:], nil, o) })
		if err != nil {
			return done, err
		}
		done += n
	}
	return done, nil
}

// Close leaves the socket open: it belongs to the BBS.
func (s *fileSocket) Close() error { return nil }

func (s *socket) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	buf := syscall.WSABuf{Len: uint32(len(b)), Buf: &b[0]}
	var n, flags uint32
	for {
		err := syscall.WSARecv(s.h, &buf, 1, &n, &flags, nil, nil)
		if err == nil {
			break
		}
		if !waiting(err) {
			return 0, err
		}
	}
	if n == 0 {
		return 0, io.EOF
	}
	return int(n), nil
}

func (s *socket) Write(b []byte) (int, error) {
	done := 0
	for done < len(b) {
		buf := syscall.WSABuf{Len: uint32(len(b) - done), Buf: &b[done]}
		var n uint32
		if err := syscall.WSASend(s.h, &buf, 1, &n, 0, nil, nil); err != nil {
			if waiting(err) {
				continue
			}
			return done, err
		}
		done += int(n)
	}
	return done, nil
}

// Close leaves the socket open: it belongs to the BBS.
func (s *socket) Close() error { return nil }

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	getMode  = kernel32.NewProc("GetConsoleMode")
	setMode  = kernel32.NewProc("SetConsoleMode")
	setOutCP = kernel32.NewProc("SetConsoleOutputCP")
)

// RawConsole puts a Windows console in virtual terminal mode, both ways.
func RawConsole() func() {
	var in, out uint32
	hi, ho := os.Stdin.Fd(), os.Stdout.Fd()
	a, _, _ := getMode.Call(hi, uintptr(unsafe.Pointer(&in)))
	b, _, _ := getMode.Call(ho, uintptr(unsafe.Pointer(&out)))
	if a == 0 || b == 0 {
		return func() {} // not a console: pipes from the BBS
	}
	setMode.Call(hi, uintptr(in&^7|0x200)) // no line input, echo or Ctrl-C; VT input
	setMode.Call(ho, uintptr(out|1|4|8))   // VT output, no automatic CR
	setOutCP.Call(65001)
	var once sync.Once
	return func() {
		once.Do(func() { setMode.Call(hi, uintptr(in)); setMode.Call(ho, uintptr(out)) })
	}
}
