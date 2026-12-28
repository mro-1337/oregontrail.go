// Package door gets the caller from the BBS: the drop file, and the line.
package door

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Caller is what the drop file says.
type Caller struct {
	Name     string
	Security int
	Minutes  int // left on the BBS; 0 if unknown
	Node     int
	CommType int // DOOR32.SYS: 0 local, 1 serial, 2 telnet
	Handle   int // DOOR32.SYS: the inherited socket
	Socket   bool
}

var known = []string{"door32.sys", "door.sys", "dorinfo1.def", "dorinfo.def", "chain.txt"}

// ReadDrop reads a drop file. path may be the file or the directory it is in.
func ReadDrop(path string) (*Caller, error) {
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		ents, err := os.ReadDir(path)
		if err != nil {
			return nil, err
		}
		found := ""
		for _, k := range known {
			for _, e := range ents {
				if strings.EqualFold(e.Name(), k) && found == "" {
					found = filepath.Join(path, e.Name())
				}
			}
		}
		if found == "" {
			return nil, fmt.Errorf("no drop file in %s (looked for %s)", path, strings.Join(known, ", "))
		}
		path = found
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var l []string
	for s := bufio.NewScanner(f); s.Scan(); {
		l = append(l, strings.TrimSpace(s.Text()))
	}
	at := func(n int) string { // 1-based, as the formats are documented
		if n <= len(l) {
			return l[n-1]
		}
		return ""
	}
	num := func(n int) int {
		s := at(n)
		if i := strings.IndexByte(s, '.'); i >= 0 {
			s = s[:i]
		}
		v, _ := strconv.Atoi(s)
		return v
	}
	c := &Caller{Node: 1}
	switch name := strings.ToLower(filepath.Base(path)); {
	case name == "door32.sys":
		c.CommType, c.Handle = num(1), num(2)
		c.Socket = c.CommType == 2
		c.Name = at(7)
		if c.Name == "" {
			c.Name = at(6)
		}
		c.Security, c.Minutes, c.Node = num(8), num(9), num(11)
	case name == "door.sys":
		c.Node, c.Name, c.Security, c.Minutes = num(4), at(10), num(15), num(19)
		if alias := at(36); alias != "" {
			c.Name = alias
		}
	case strings.HasPrefix(name, "dorinfo"):
		c.Name = strings.TrimSpace(at(7) + " " + at(8))
		c.Security, c.Minutes = num(11), num(12)
	case name == "chain.txt":
		c.Name, c.Security = at(2), num(11)
		c.Minutes = num(16) / 60
	default:
		return nil, errors.New("unknown drop file " + path)
	}
	if len(l) < 9 {
		return nil, fmt.Errorf("%s is cut short", path)
	}
	return c, nil
}

// Telnet removes the telnet protocol from what the caller sends.
type Telnet struct {
	R     io.Reader
	state int
}

func (t *Telnet) Read(b []byte) (int, error) {
	for {
		n, err := t.R.Read(b)
		k := 0
		for _, c := range b[:n] {
			switch t.state {
			case 0:
				if c == 255 {
					t.state = 1
					continue
				}
				b[k] = c
				k++
			case 1: // after IAC
				switch {
				case c == 255:
					b[k] = c
					k++
					t.state = 0
				case c == 250:
					t.state = 3
				case c >= 251:
					t.state = 2
				default:
					t.state = 0
				}
			case 2: // the option
				t.state = 0
			case 3: // in a subnegotiation
				if c == 255 {
					t.state = 4
				}
			case 4:
				t.state = 3
				if c == 240 {
					t.state = 0
				}
			}
		}
		if k > 0 || err != nil {
			return k, err
		}
	}
}

// Greeting is what a telnet server says first: it echoes, sends characters as
// they are typed, and both ways are 8-bit clean.
var Greeting = []byte{255, 251, 1, 255, 251, 3, 255, 253, 3, 255, 251, 0, 255, 253, 0}

// Clock counts the caller's time down.
type Clock struct {
	End  time.Time // zero: no limit
	Idle time.Duration
	Last time.Time // the last key
}

// Left is how much time is left, and whether there is a limit.
func (c *Clock) Left() (time.Duration, bool) {
	if c.End.IsZero() {
		return 0, false
	}
	return time.Until(c.End), true
}
