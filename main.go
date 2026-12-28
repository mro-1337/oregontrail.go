// Oregon: The Oregon Trail (MECC, Apple II, 1985) as a BBS door game, with
// sixel, JPEG XL and ANSI graphics.
//
// The game itself is a Go port of OpenTrail, Copyright (c) 2026 Dan Heskett
// (https://github.com/dannyheskett/opentrail), with thanks. See NOTICE.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"oregontrail/internal/door"
	"oregontrail/internal/term"
)

const version = "1.0.2"

type config struct {
	drop, data, gfx, charset, music string
	stdio, local                    bool
	node, minutes, sysopLevel       int
	idle                            time.Duration
	listen                          string
	nodes                           int
}

func main() {
	var c config
	exe, _ := os.Executable()
	flag.StringVar(&c.drop, "D", "", "drop file, or the directory it is in (DOOR32.SYS, DOOR.SYS, DORINFO1.DEF, CHAIN.TXT)")
	flag.StringVar(&c.data, "data", filepath.Join(filepath.Dir(exe), "data"), "directory for the Top Ten and the tombstones")
	flag.StringVar(&c.gfx, "gfx", "ask", "graphics: ask, auto, jxl, sixel, ansi, ansi24")
	flag.StringVar(&c.charset, "charset", "auto", "ANSI characters: auto, cp437, utf8")
	flag.StringVar(&c.music, "music", "auto", "the tunes as ANSI music: auto (SyncTERM), on, off")
	flag.BoolVar(&c.stdio, "stdio", false, "talk on standard input and output even if the drop file names a socket")
	flag.BoolVar(&c.local, "local", false, "play in this terminal, without a BBS")
	flag.IntVar(&c.node, "node", 0, "node number, if there is no drop file")
	flag.IntVar(&c.minutes, "minutes", 0, "time limit; 0 takes the drop file's")
	flag.IntVar(&c.sysopLevel, "sysop-level", 0, "security level that may use the Management Options (Ctrl-A at the main menu); 0: nobody")
	flag.DurationVar(&c.idle, "idle", 10*time.Minute, "hang up after this long without a key; 0: never")
	flag.StringVar(&c.listen, "listen", "", "run a telnet server on this address (for example 127.0.0.1:2323) instead of a door")
	flag.IntVar(&c.nodes, "nodes", 10, "most callers at once with -listen")
	ver := flag.Bool("version", false, "print the version")
	flag.Parse()
	log.SetFlags(0)
	log.SetPrefix("oregon: ")
	if *ver {
		fmt.Printf("Oregon Trail door %s (%s/%s)\nA port of OpenTrail by Dan Heskett, https://github.com/dannyheskett/opentrail\n", version, runtime.GOOS, runtime.GOARCH)
		return
	}
	switch c.gfx {
	case "ask", "auto", "jxl", "sixel", "ansi", "ansi24":
	default:
		log.Fatalf("-gfx %s: use ask, auto, jxl, sixel, ansi or ansi24", c.gfx)
	}
	if c.listen != "" {
		log.Fatal(serve(c))
	}
	if err := runDoor(c); err != nil {
		// The BBS may show this to nobody: leave it for the sysop too.
		_ = os.MkdirAll(c.data, 0o755)
		if f, e := os.OpenFile(filepath.Join(c.data, "oregon.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); e == nil {
			fmt.Fprintf(f, "%s %v (arguments: %q)\n", time.Now().Format("2006-01-02 15:04:05"), err, os.Args[1:])
			f.Close()
		}
		log.Fatal(err)
	}
}

func runDoor(c config) error {
	who := &door.Caller{Node: max(c.node, 1), Minutes: c.minutes}
	if c.drop != "" {
		var err error
		if who, err = door.ReadDrop(c.drop); err != nil {
			return err
		}
		if c.minutes > 0 {
			who.Minutes = c.minutes
		}
	} else if !c.local && !c.stdio {
		flag.Usage()
		return fmt.Errorf("give -D (drop file), -local or -listen")
	}
	var r io.Reader = os.Stdin
	var w io.Writer = os.Stdout
	if who.Socket && !c.stdio && !c.local {
		s, err := door.Socket(who.Handle)
		switch {
		case err == nil:
			r, w = &door.Telnet{R: s}, s
		case runtime.GOOS == "windows":
			return fmt.Errorf("socket %d: %w", who.Handle, err)
		default: // a BBS that writes a socket number but runs doors on stdio
			defer door.RawConsole()()
		}
	} else {
		defer door.RawConsole()()
	}
	play(term.New(r, w), who, c)
	return nil
}

// serve answers telnet calls, and runs one copy of this program for each.
func serve(c config) error {
	l, err := net.Listen("tcp", c.listen)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	log.Printf("telnet server on %s, data in %s", l.Addr(), c.data)
	free := make(chan int, max(c.nodes, 1))
	for i := 1; i <= cap(free); i++ {
		free <- i
	}
	for {
		conn, err := l.Accept()
		if err != nil {
			return err
		}
		select {
		case node := <-free:
			go func() {
				defer func() { conn.Close(); free <- node }()
				_, _ = conn.Write(door.Greeting)
				cmd := exec.Command(exe, "-stdio", "-node", strconv.Itoa(node), "-data", c.data, "-gfx", c.gfx,
					"-charset", c.charset, "-music", c.music, "-minutes", strconv.Itoa(c.minutes), "-idle", c.idle.String())
				in, err := cmd.StdinPipe()
				if err != nil {
					return
				}
				cmd.Stdout, cmd.Stderr = conn, os.Stderr
				if err := cmd.Start(); err != nil {
					log.Print(err)
					return
				}
				log.Printf("node %d: %s", node, conn.RemoteAddr())
				go func() { _, _ = io.Copy(in, &door.Telnet{R: conn}); in.Close() }()
				_ = cmd.Wait()
				log.Printf("node %d: done", node)
			}()
		default:
			_, _ = conn.Write([]byte("All wagons are out. Please call again.\r\n"))
			conn.Close()
		}
	}
}
