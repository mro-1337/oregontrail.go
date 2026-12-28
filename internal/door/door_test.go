package door

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDropFiles(t *testing.T) {
	doorsys := make([]string, 52)
	doorsys[3], doorsys[9], doorsys[14], doorsys[18], doorsys[35] = "3", "Zeke Smith", "50", "42", "Zeke"
	for name, c := range map[string]struct {
		body string
		want Caller
	}{
		"DOOR32.SYS":   {"2\n7\n38400\nTestBBS\n1\nZeke Smith\nZeke\n50\n42\n1\n3\n", Caller{"Zeke", 50, 42, 3, 2, 7, true}},
		"door.sys":     {strings.Join(doorsys, "\r\n"), Caller{"Zeke", 50, 42, 3, 0, 0, false}},
		"DORINFO1.DEF": {"BBS\nSys\nOp\nCOM1\n38400 BAUD,N,8,1\n0\nZEKE\nSMITH\nOregon\n1\n50\n42\n-1\n", Caller{"ZEKE SMITH", 50, 42, 1, 0, 0, false}},
		"chain.txt":    {"1\nZeke\nZeke Smith\n\n30\nM\n0\n1/1/48\n80\n25\n50\n0\n0\n1\n1\n2520.00\n", Caller{"Zeke", 50, 42, 1, 0, 0, false}},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(c.body), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := ReadDrop(dir)
		if err != nil || *got != c.want {
			t.Errorf("%s: %+v, %v; want %+v", name, got, err, c.want)
		}
	}
}

func TestTelnet(t *testing.T) {
	in := []byte{255, 253, 1, 'a', 255, 250, 24, 0, 'x', 255, 240, 'b', 255, 255, 255, 241, 'c'}
	for size := 1; size < 20; size++ {
		var out []byte
		r, b := &Telnet{R: bytes.NewReader(in)}, make([]byte, size)
		for {
			n, err := r.Read(b)
			out = append(out, b[:n]...)
			if err == io.EOF {
				break
			}
		}
		if !bytes.Equal(out, []byte{'a', 'b', 255, 'c'}) {
			t.Fatalf("size %d: %v", size, out)
		}
	}
}
