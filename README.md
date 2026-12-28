# The Oregon Trail: a BBS door

*The Oregon Trail* (MECC, Apple II, 1985) as a door game in Go, with JPEG XL,
sixel and ANSI graphics. It is one program with no other files, and no cgo.

**With thanks to Dan Heskett**, author of
[OpenTrail](https://github.com/dannyheskett/opentrail), whose rebuilding of the
original this is a port of. See [NOTICE](NOTICE).

Version 1.0.2

## Install it as a door

Step-by-step guides: **SYNCHRONET.txt** and **MYSTIC.txt** (in `docs/` in the
source). For any other BBS:

    oregon -D <drop file, or its directory>

It reads `DOOR32.SYS`, `DOOR.SYS`, `DORINFO1.DEF` and `CHAIN.TXT`.

| Your BBS runs doors by | Do this |
|---|---|
| handing over a socket (telnet, `DOOR32.SYS`) | nothing more: the socket number is in the drop file |
| standard input and output | add `-stdio` if the drop file is `DOOR32.SYS` |

If it cannot start it says why in `oregon.log` in the data directory.

DOS-style FOSSIL and serial ports are not supported. The line must be 8-bit
clean, and the BBS must not translate character sets.

| Option | |
|---|---|
| `-data DIR` | where the Top Ten and tombstones are kept (default: `data` beside the program). All nodes must share it |
| `-gfx` | `ask` (default), `auto`, `jxl`, `sixel`, `ansi24`, `ansi` |
| `-charset` | for ANSI: `auto`, `cp437`, `utf8` |
| `-music` | the original's tunes as ANSI music: `auto` (SyncTERM and GoTerm), `on`, `off` |
| `-minutes N` | a time limit instead of the drop file's |
| `-idle 10m` | hang up after this long without a key |
| `-sysop-level N` | security level that may use the original's Management Options |

## Graphics

The door asks the terminal what it can do and offers the best first.

| | Terminals | A full screen, on average |
|---|---|---|
| JPEG XL | SyncTERM built with libjxl, GoTerm | 2.4 KB |
| Sixel | SyncTERM, GoTerm, xterm, Windows Terminal and others | 12 KB |
| ANSI, 24-bit | modern terminals | half blocks, 80 x 48 |
| ANSI, 16 colours | anything with 80 x 24 | half blocks, 80 x 48 |

JPEG XL and sixel show the Apple II's screen exactly, dot for dot. Only what
changed is sent, and never faster than the terminal answers, so slow lines drop
frames rather than fall behind. In ANSI the pictures are reduced to half blocks
and the game's text is real text.

## Keys

The game's own: digits then Return, Y or N then Return, the space bar.

| Key | |
|---|---|
| Return on the trail | size up the situation |
| Hunt | arrows aim, Return walks or stops, Space fires |
| Raft | left and right arrows |
| Ctrl-S | sound on or off |
| Esc | quit? Y leaves; Esc again goes back to the main menu |
| Ctrl-L | draw the screen again |

## What differs from the original

- Loading is instant, as in OpenTrail.
- The tombstones and the Top Ten are shared by all callers. Two nodes finishing
  together both keep their scores.
- The Management Options (Ctrl-A at the main menu), which erase them, are for
  the sysop only: set `-sysop-level`.
- There are no saved games. The original had none.
- The speaker's hunting sounds are not sent, only the tunes.

## Trying it without a BBS

This is only for testing. A BBS does not need it, and as a door the program
opens no port.

    oregon -listen 127.0.0.1:2323      then call it with GoTerm or SyncTERM
    oregon -local                      in this terminal

Use an address other than 127.0.0.1 to let others call. The telnet server has
no accounts and no encryption.

## Building

    go build .
    ./release.sh       every archive, into dist/
    go test ./...

`internal/trail` was converted from the C and is tested against it:
`tools/cdiff.c` drives OpenTrail's own code with the same keys, and the test
compares every fifth frame, the clock and the saved files over 40 long games.

| Path | |
|---|---|
| `internal/trail` | the game: rules, emulated Apple II, screens |
| `internal/video` | the JPEG XL and sixel encoders, the ANSI renderer |
| `internal/term` | terminal detection, keys, pacing |
| `internal/door` | drop files, sockets, telnet, consoles |
