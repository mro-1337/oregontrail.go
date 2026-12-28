//go:build windows

package door

import (
	"bytes"
	"io"
	"net"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Both ways of using a handed-over socket, whether or not the BBS left it in
// non-blocking mode.
func TestSocketHandle(t *testing.T) {
	for _, nonblock := range []uint32{0, 1} {
		for _, asFile := range []bool{false, true} {
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			var d syscall.WSAData
			_ = syscall.WSAStartup(0x202, &d)
			h, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
			if err != nil {
				t.Fatal(err)
			}
			a := &syscall.SockaddrInet4{Port: l.Addr().(*net.TCPAddr).Port, Addr: [4]byte{127, 0, 0, 1}}
			if err := syscall.Connect(h, a); err != nil {
				t.Fatal(err)
			}
			c, err := l.Accept()
			if err != nil {
				t.Fatal(err)
			}
			syscall.NewLazyDLL("ws2_32.dll").NewProc("ioctlsocket").Call(uintptr(h), 0x8004667E, uintptr(unsafe.Pointer(&nonblock)))
			var s io.ReadWriteCloser
			if s, err = Socket(int(h)); err != nil {
				t.Fatal(err)
			}
			if _, ok := s.(*socket); !ok {
				t.Fatalf("a good socket is used as %T", s)
			}
			if asFile {
				s = &fileSocket{h}
			}
			go func() { time.Sleep(150 * time.Millisecond); _, _ = c.Write([]byte("late")) }()
			b := make([]byte, 10)
			if n, err := s.Read(b); err != nil || string(b[:n]) != "late" {
				t.Fatalf("nonblock %d file %v: read %q %v", nonblock, asFile, b[:n], err)
			}
			big := bytes.Repeat([]byte("0123456789abcdef"), 200000)
			got := make(chan []byte)
			go func() {
				time.Sleep(100 * time.Millisecond)
				r := make([]byte, len(big))
				_, _ = io.ReadFull(c, r)
				got <- r
			}()
			if n, err := s.Write(big); err != nil || n != len(big) {
				t.Fatalf("nonblock %d file %v: wrote %d %v", nonblock, asFile, n, err)
			}
			if !bytes.Equal(<-got, big) {
				t.Fatalf("nonblock %d file %v: data damaged", nonblock, asFile)
			}
			c.Close()
			if _, err := s.Read(b); err == nil {
				t.Fatal("a hang-up went unnoticed")
			}
			l.Close()
		}
	}
}
