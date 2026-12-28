// Ported from OpenTrail src/machine/mach.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// Core of the emulated screen machine: RAM, the keyboard latch, row addressing.

package trail

func machInit(m *Mach) {
	*m = Mach{}
	m.hpag = 0x40
	m.invflg = 0xFF
	m.page2 = 1
	m.sound = 1
}

// Hi-res rows are interleaved: y = 64a + 8b + c lives at $400c + $80b + $28a.
func hiresRow(y int) uint16 {
	return uint16(y&7*0x400 + y>>3&7*0x80 + y>>6*0x28)
}

func machKeyPush(m *Mach, key uint8) {
	next := (m.kqTail + 1) % 64
	if next == m.kqHead {
		return // full: drop, like a missed keypress
	}
	m.keyq[m.kqTail] = uint8(int(key) | 0x80)
	m.kqTail = next
}

// $C000: a queued key becomes the latch once the previous one was cleared.
func machKeyPeek(m *Mach) int {
	if int(m.kbd)&0x80 == 0 && m.kqHead != m.kqTail {
		m.kbd = m.keyq[m.kqHead]
		m.kqHead = (m.kqHead + 1) % 64
	}
	return int(m.kbd)
}

func machKeyClear(m *Mach) {
	m.kbd &= 0x7F
}

func machKeyWait(m *Mach) int {
	for machKeyPeek(m)&0x80 == 0 {
		if m.idle == nil {
			return 0 // no host: nothing will ever arrive
		}
		m.waiting = 1
		machAdvance(m, 17008) // waiting spends time too
	}
	m.waiting = 0
	k := int(m.kbd)
	machKeyClear(m)
	return k
}

func machAdvance(m *Mach, cycles uint64) {
	m.cycles += cycles
	for m.cycles-m.frameAt >= 17008 {
		m.frameAt += 17008
		if m.idle != nil {
			// Time spent with a host means a player waiting at a key prompt:
			// the monitor's key wait counts at $4E/$4F (RNDL/RNDH) about once
			// per 15 cycles, and the hunt seeds its generator from it.
			r := uint32(int(m.ram[0x4E])|int(m.ram[0x4F])<<8) + 1133
			m.ram[0x4E] = uint8(r)
			m.ram[0x4F] = uint8(r >> 8)
			m.idle(m.idleCtx)
		}
	}
}

func machClick(m *Mach) {
	m.clicks++
	next := (m.spkTail + 1) % 8192
	if next == m.spkHead {
		return // host fell behind: drop the click
	}
	m.spk[m.spkTail] = m.cycles
	m.spkTail = next
}
