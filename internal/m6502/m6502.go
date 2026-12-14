// Package m6502 is an NMOS 6502 interpreter: every documented instruction,
// decimal mode as the NMOS part does it, the usual cycle counts (page-cross
// and branch penalties included) and the common undocumented NOPs. IRQ is a
// level the board holds; NMI is an edge.
package m6502

// Bus is the CPU's view of memory.
type Bus interface {
	Read(a uint16) byte
	Write(a uint16, v byte)
}

// Status flags.
const (
	FlagC = 0x01
	FlagZ = 0x02
	FlagI = 0x04
	FlagD = 0x08
	FlagB = 0x10
	FlagU = 0x20
	FlagV = 0x40
	FlagN = 0x80
)

// CPU is the processor state.
type CPU struct {
	A, X, Y, S, P byte
	PC            uint16
	Cycles        uint64
	IRQ           bool // level, held by the board
	nmi           bool
	Bus           Bus
	// OpDecrypt, if set, transforms opcode fetches (Data East's encrypted
	// CPU modules scramble the opcode byte only).
	OpDecrypt func(op byte) byte
}

// NMI requests a non-maskable interrupt (taken before the next instruction).
func (c *CPU) NMI() { c.nmi = true }

func (c *CPU) rd(a uint16) byte     { return c.Bus.Read(a) }
func (c *CPU) wr(a uint16, v byte)  { c.Bus.Write(a, v) }
func (c *CPU) rd16(a uint16) uint16 { return uint16(c.rd(a)) | uint16(c.rd(a+1))<<8 }

// rd16zp reads a pointer with the 6502's page wrap (JMP ($xxFF), zero page).
func (c *CPU) rd16wrap(a uint16) uint16 {
	hi := a&0xff00 | (a+1)&0x00ff
	return uint16(c.rd(a)) | uint16(c.rd(hi))<<8
}

// Reset loads the reset vector.
func (c *CPU) Reset() {
	c.S = 0xfd
	c.P = FlagI | FlagU
	c.PC = c.rd16(0xfffc)
	c.Cycles += 7
	c.nmi = false
}

func (c *CPU) push(v byte) { c.wr(0x100|uint16(c.S), v); c.S-- }
func (c *CPU) pull() byte  { c.S++; return c.rd(0x100 | uint16(c.S)) }

func (c *CPU) setZN(v byte) {
	c.P &^= FlagZ | FlagN
	if v == 0 {
		c.P |= FlagZ
	}
	c.P |= v & FlagN
}

func (c *CPU) interrupt(vec uint16, brk bool) {
	c.push(byte(c.PC >> 8))
	c.push(byte(c.PC))
	p := c.P | FlagU
	if brk {
		p |= FlagB
	} else {
		p &^= FlagB
	}
	c.push(p)
	c.P |= FlagI
	c.PC = c.rd16(vec)
	c.Cycles += 7
}

// Step runs one instruction (or takes a pending interrupt) and returns the
// cycles used.
func (c *CPU) Step() int {
	start := c.Cycles
	if c.nmi {
		c.nmi = false
		c.interrupt(0xfffa, false)
		return int(c.Cycles - start)
	}
	if c.IRQ && c.P&FlagI == 0 {
		c.interrupt(0xfffe, false)
		return int(c.Cycles - start)
	}
	op := c.rd(c.PC)
	if c.OpDecrypt != nil {
		op = c.OpDecrypt(op)
	}
	c.PC++
	c.exec(op)
	return int(c.Cycles - start)
}

// addressing helpers; each returns the effective address and whether a page
// was crossed (for the +1 cycle on reads)
func (c *CPU) imm() uint16 { a := c.PC; c.PC++; return a }
func (c *CPU) zp() uint16  { a := uint16(c.rd(c.PC)); c.PC++; return a }
func (c *CPU) zpx() uint16 { a := uint16(c.rd(c.PC)+c.X) & 0xff; c.PC++; return a }
func (c *CPU) zpy() uint16 { a := uint16(c.rd(c.PC)+c.Y) & 0xff; c.PC++; return a }
func (c *CPU) abs() uint16 { a := c.rd16(c.PC); c.PC += 2; return a }
func (c *CPU) absx() (uint16, bool) {
	b := c.rd16(c.PC)
	c.PC += 2
	a := b + uint16(c.X)
	return a, a&0xff00 != b&0xff00
}
func (c *CPU) absy() (uint16, bool) {
	b := c.rd16(c.PC)
	c.PC += 2
	a := b + uint16(c.Y)
	return a, a&0xff00 != b&0xff00
}
func (c *CPU) indx() uint16 {
	z := uint16(c.rd(c.PC)+c.X) & 0xff
	c.PC++
	return c.rd16wrap(z)
}
func (c *CPU) indy() (uint16, bool) {
	z := uint16(c.rd(c.PC))
	c.PC++
	b := c.rd16wrap(z)
	a := b + uint16(c.Y)
	return a, a&0xff00 != b&0xff00
}

func (c *CPU) adc(v byte) {
	carry := uint16(c.P & FlagC)
	a := uint16(c.A)
	if c.P&FlagD != 0 {
		// NMOS decimal: Z from the binary result, N and V from the
		// intermediate, C from the decimal result
		bin := a + uint16(v) + carry
		lo := (a & 0x0f) + (uint16(v) & 0x0f) + carry
		if lo > 9 {
			lo += 6
		}
		hi := (a >> 4) + (uint16(v) >> 4)
		if lo > 0x0f {
			hi++
		}
		c.P &^= FlagZ | FlagN | FlagV | FlagC
		if byte(bin) == 0 {
			c.P |= FlagZ
		}
		if hi&0x08 != 0 {
			c.P |= FlagN
		}
		if (^(a ^ uint16(v)))&(a^(hi<<4))&0x80 != 0 {
			c.P |= FlagV
		}
		if hi > 9 {
			hi += 6
		}
		if hi > 0x0f {
			c.P |= FlagC
		}
		c.A = byte(hi<<4 | lo&0x0f)
		return
	}
	r := a + uint16(v) + carry
	c.P &^= FlagV | FlagC
	if (^(a ^ uint16(v)))&(a^r)&0x80 != 0 {
		c.P |= FlagV
	}
	if r > 0xff {
		c.P |= FlagC
	}
	c.A = byte(r)
	c.setZN(c.A)
}

func (c *CPU) sbc(v byte) {
	borrow := uint16(1 - c.P&FlagC)
	a := uint16(c.A)
	r := a - uint16(v) - borrow
	c.P &^= FlagV | FlagC
	if (a^uint16(v))&(a^r)&0x80 != 0 {
		c.P |= FlagV
	}
	if r < 0x100 {
		c.P |= FlagC
	}
	if c.P&FlagD != 0 {
		// NMOS decimal: flags are the binary ones
		lo := int(a&0x0f) - int(v&0x0f) - int(borrow)
		hi := int(a>>4) - int(v>>4)
		if lo < 0 {
			lo -= 6
			hi--
		}
		if hi < 0 {
			hi -= 6
		}
		c.setZN(byte(r))
		c.A = byte(hi<<4) | byte(lo&0x0f)
		return
	}
	c.A = byte(r)
	c.setZN(c.A)
}

func (c *CPU) cmp(r, v byte) {
	t := uint16(r) - uint16(v)
	c.P &^= FlagC
	if r >= v {
		c.P |= FlagC
	}
	c.setZN(byte(t))
}

func (c *CPU) branch(cond bool) {
	off := int8(c.rd(c.PC))
	c.PC++
	c.Cycles += 2
	if cond {
		c.Cycles++
		n := uint16(int(c.PC) + int(off))
		if n&0xff00 != c.PC&0xff00 {
			c.Cycles++
		}
		c.PC = n
	}
}

// read-modify-write helpers
func (c *CPU) asl(v byte) byte {
	c.P = c.P&^FlagC | v>>7
	v <<= 1
	c.setZN(v)
	return v
}
func (c *CPU) lsr(v byte) byte {
	c.P = c.P&^FlagC | v&1
	v >>= 1
	c.setZN(v)
	return v
}
func (c *CPU) rol(v byte) byte {
	cin := c.P & FlagC
	c.P = c.P&^FlagC | v>>7
	v = v<<1 | cin
	c.setZN(v)
	return v
}
func (c *CPU) ror(v byte) byte {
	cin := c.P & FlagC
	c.P = c.P&^FlagC | v&1
	v = v>>1 | cin<<7
	c.setZN(v)
	return v
}

func (c *CPU) rmw(a uint16, f func(byte) byte) {
	v := c.rd(a)
	c.wr(a, v) // the NMOS dummy write
	c.wr(a, f(v))
}

// operand fetch for the read group: mode index as in the opcode's bits 2-4
func (c *CPU) readOp(mode byte) byte {
	switch mode {
	case 0: // (zp,X)
		c.Cycles += 6
		return c.rd(c.indx())
	case 1: // zp
		c.Cycles += 3
		return c.rd(c.zp())
	case 2: // #
		c.Cycles += 2
		return c.rd(c.imm())
	case 3: // abs
		c.Cycles += 4
		return c.rd(c.abs())
	case 4: // (zp),Y
		a, x := c.indy()
		c.Cycles += 5
		if x {
			c.Cycles++
		}
		return c.rd(a)
	case 5: // zp,X
		c.Cycles += 4
		return c.rd(c.zpx())
	case 6: // abs,Y
		a, x := c.absy()
		c.Cycles += 4
		if x {
			c.Cycles++
		}
		return c.rd(a)
	default: // abs,X
		a, x := c.absx()
		c.Cycles += 4
		if x {
			c.Cycles++
		}
		return c.rd(a)
	}
}

// store address for STA's modes
func (c *CPU) staAddr(mode byte) uint16 {
	switch mode {
	case 0:
		c.Cycles += 6
		return c.indx()
	case 1:
		c.Cycles += 3
		return c.zp()
	case 3:
		c.Cycles += 4
		return c.abs()
	case 4:
		a, _ := c.indy()
		c.Cycles += 6
		return a
	case 5:
		c.Cycles += 4
		return c.zpx()
	case 6:
		a, _ := c.absy()
		c.Cycles += 5
		return a
	default:
		a, _ := c.absx()
		c.Cycles += 5
		return a
	}
}

// rmwAddr for the shift/inc/dec group (modes zp, abs, zp,X, abs,X)
func (c *CPU) rmwAddr(mode byte) uint16 {
	switch mode {
	case 1:
		c.Cycles += 5
		return c.zp()
	case 3:
		c.Cycles += 6
		return c.abs()
	case 5:
		c.Cycles += 6
		return c.zpx()
	default:
		a, _ := c.absx()
		c.Cycles += 7
		return a
	}
}

func (c *CPU) exec(op byte) {
	mode := (op >> 2) & 7
	switch op {
	// ---- group 1 (cc = 01): ORA AND EOR ADC STA LDA CMP SBC
	case 0x01, 0x05, 0x09, 0x0d, 0x11, 0x15, 0x19, 0x1d:
		c.A |= c.readOp(mode)
		c.setZN(c.A)
	case 0x21, 0x25, 0x29, 0x2d, 0x31, 0x35, 0x39, 0x3d:
		c.A &= c.readOp(mode)
		c.setZN(c.A)
	case 0x41, 0x45, 0x49, 0x4d, 0x51, 0x55, 0x59, 0x5d:
		c.A ^= c.readOp(mode)
		c.setZN(c.A)
	case 0x61, 0x65, 0x69, 0x6d, 0x71, 0x75, 0x79, 0x7d:
		c.adc(c.readOp(mode))
	case 0x81, 0x85, 0x8d, 0x91, 0x95, 0x99, 0x9d:
		c.wr(c.staAddr(mode), c.A)
	case 0xa1, 0xa5, 0xa9, 0xad, 0xb1, 0xb5, 0xb9, 0xbd:
		c.A = c.readOp(mode)
		c.setZN(c.A)
	case 0xc1, 0xc5, 0xc9, 0xcd, 0xd1, 0xd5, 0xd9, 0xdd:
		c.cmp(c.A, c.readOp(mode))
	case 0xe1, 0xe5, 0xe9, 0xed, 0xf1, 0xf5, 0xf9, 0xfd, 0xeb:
		if op == 0xeb {
			mode = 2
		}
		c.sbc(c.readOp(mode))

	// ---- shifts, INC, DEC
	case 0x0a:
		c.A = c.asl(c.A)
		c.Cycles += 2
	case 0x4a:
		c.A = c.lsr(c.A)
		c.Cycles += 2
	case 0x2a:
		c.A = c.rol(c.A)
		c.Cycles += 2
	case 0x6a:
		c.A = c.ror(c.A)
		c.Cycles += 2
	case 0x06, 0x0e, 0x16, 0x1e:
		c.rmw(c.rmwAddr(mode), c.asl)
	case 0x46, 0x4e, 0x56, 0x5e:
		c.rmw(c.rmwAddr(mode), c.lsr)
	case 0x26, 0x2e, 0x36, 0x3e:
		c.rmw(c.rmwAddr(mode), c.rol)
	case 0x66, 0x6e, 0x76, 0x7e:
		c.rmw(c.rmwAddr(mode), c.ror)
	case 0xe6, 0xee, 0xf6, 0xfe:
		c.rmw(c.rmwAddr(mode), func(v byte) byte { v++; c.setZN(v); return v })
	case 0xc6, 0xce, 0xd6, 0xde:
		c.rmw(c.rmwAddr(mode), func(v byte) byte { v--; c.setZN(v); return v })

	// ---- loads / stores of X and Y
	case 0xa2:
		c.X = c.rd(c.imm())
		c.Cycles += 2
		c.setZN(c.X)
	case 0xa6:
		c.X = c.rd(c.zp())
		c.Cycles += 3
		c.setZN(c.X)
	case 0xb6:
		c.X = c.rd(c.zpy())
		c.Cycles += 4
		c.setZN(c.X)
	case 0xae:
		c.X = c.rd(c.abs())
		c.Cycles += 4
		c.setZN(c.X)
	case 0xbe:
		a, x := c.absy()
		c.X = c.rd(a)
		c.Cycles += 4
		if x {
			c.Cycles++
		}
		c.setZN(c.X)
	case 0xa0:
		c.Y = c.rd(c.imm())
		c.Cycles += 2
		c.setZN(c.Y)
	case 0xa4:
		c.Y = c.rd(c.zp())
		c.Cycles += 3
		c.setZN(c.Y)
	case 0xb4:
		c.Y = c.rd(c.zpx())
		c.Cycles += 4
		c.setZN(c.Y)
	case 0xac:
		c.Y = c.rd(c.abs())
		c.Cycles += 4
		c.setZN(c.Y)
	case 0xbc:
		a, x := c.absx()
		c.Y = c.rd(a)
		c.Cycles += 4
		if x {
			c.Cycles++
		}
		c.setZN(c.Y)
	case 0x86:
		c.wr(c.zp(), c.X)
		c.Cycles += 3
	case 0x96:
		c.wr(c.zpy(), c.X)
		c.Cycles += 4
	case 0x8e:
		c.wr(c.abs(), c.X)
		c.Cycles += 4
	case 0x84:
		c.wr(c.zp(), c.Y)
		c.Cycles += 3
	case 0x94:
		c.wr(c.zpx(), c.Y)
		c.Cycles += 4
	case 0x8c:
		c.wr(c.abs(), c.Y)
		c.Cycles += 4

	// ---- compares, BIT
	case 0xe0:
		c.cmp(c.X, c.rd(c.imm()))
		c.Cycles += 2
	case 0xe4:
		c.cmp(c.X, c.rd(c.zp()))
		c.Cycles += 3
	case 0xec:
		c.cmp(c.X, c.rd(c.abs()))
		c.Cycles += 4
	case 0xc0:
		c.cmp(c.Y, c.rd(c.imm()))
		c.Cycles += 2
	case 0xc4:
		c.cmp(c.Y, c.rd(c.zp()))
		c.Cycles += 3
	case 0xcc:
		c.cmp(c.Y, c.rd(c.abs()))
		c.Cycles += 4
	case 0x24, 0x2c:
		var v byte
		if op == 0x24 {
			v = c.rd(c.zp())
			c.Cycles += 3
		} else {
			v = c.rd(c.abs())
			c.Cycles += 4
		}
		c.P &^= FlagZ | FlagN | FlagV
		if c.A&v == 0 {
			c.P |= FlagZ
		}
		c.P |= v & (FlagN | FlagV)

	// ---- branches
	case 0x10:
		c.branch(c.P&FlagN == 0)
	case 0x30:
		c.branch(c.P&FlagN != 0)
	case 0x50:
		c.branch(c.P&FlagV == 0)
	case 0x70:
		c.branch(c.P&FlagV != 0)
	case 0x90:
		c.branch(c.P&FlagC == 0)
	case 0xb0:
		c.branch(c.P&FlagC != 0)
	case 0xd0:
		c.branch(c.P&FlagZ == 0)
	case 0xf0:
		c.branch(c.P&FlagZ != 0)

	// ---- jumps, calls
	case 0x4c:
		c.PC = c.rd16(c.PC)
		c.Cycles += 3
	case 0x6c:
		c.PC = c.rd16wrap(c.rd16(c.PC))
		c.Cycles += 5
	case 0x20:
		t := c.rd16(c.PC)
		ret := c.PC + 1
		c.push(byte(ret >> 8))
		c.push(byte(ret))
		c.PC = t
		c.Cycles += 6
	case 0x60:
		lo := uint16(c.pull())
		hi := uint16(c.pull())
		c.PC = (hi<<8 | lo) + 1
		c.Cycles += 6
	case 0x40:
		c.P = c.pull()&^FlagB | FlagU
		lo := uint16(c.pull())
		hi := uint16(c.pull())
		c.PC = hi<<8 | lo
		c.Cycles += 6
	case 0x00:
		c.PC++
		c.interrupt(0xfffe, true)

	// ---- stack, transfers, flags
	case 0x48:
		c.push(c.A)
		c.Cycles += 3
	case 0x08:
		c.push(c.P | FlagB | FlagU)
		c.Cycles += 3
	case 0x68:
		c.A = c.pull()
		c.setZN(c.A)
		c.Cycles += 4
	case 0x28:
		c.P = c.pull()&^FlagB | FlagU
		c.Cycles += 4
	case 0xaa:
		c.X = c.A
		c.setZN(c.X)
		c.Cycles += 2
	case 0x8a:
		c.A = c.X
		c.setZN(c.A)
		c.Cycles += 2
	case 0xa8:
		c.Y = c.A
		c.setZN(c.Y)
		c.Cycles += 2
	case 0x98:
		c.A = c.Y
		c.setZN(c.A)
		c.Cycles += 2
	case 0xba:
		c.X = c.S
		c.setZN(c.X)
		c.Cycles += 2
	case 0x9a:
		c.S = c.X
		c.Cycles += 2
	case 0xe8:
		c.X++
		c.setZN(c.X)
		c.Cycles += 2
	case 0xca:
		c.X--
		c.setZN(c.X)
		c.Cycles += 2
	case 0xc8:
		c.Y++
		c.setZN(c.Y)
		c.Cycles += 2
	case 0x88:
		c.Y--
		c.setZN(c.Y)
		c.Cycles += 2
	case 0x18:
		c.P &^= FlagC
		c.Cycles += 2
	case 0x38:
		c.P |= FlagC
		c.Cycles += 2
	case 0x58:
		c.P &^= FlagI
		c.Cycles += 2
	case 0x78:
		c.P |= FlagI
		c.Cycles += 2
	case 0xb8:
		c.P &^= FlagV
		c.Cycles += 2
	case 0xd8:
		c.P &^= FlagD
		c.Cycles += 2
	case 0xf8:
		c.P |= FlagD
		c.Cycles += 2
	case 0xea, 0x1a, 0x3a, 0x5a, 0x7a, 0xda, 0xfa:
		c.Cycles += 2

	// ---- undocumented NOPs with operands
	case 0x80, 0x82, 0x89, 0xc2, 0xe2:
		c.PC++
		c.Cycles += 2
	case 0x04, 0x44, 0x64:
		c.PC++
		c.Cycles += 3
	case 0x14, 0x34, 0x54, 0x74, 0xd4, 0xf4:
		c.PC++
		c.Cycles += 4
	case 0x0c:
		c.PC += 2
		c.Cycles += 4
	case 0x1c, 0x3c, 0x5c, 0x7c, 0xdc, 0xfc:
		_, x := c.absx()
		c.Cycles += 4
		if x {
			c.Cycles++
		}
	default:
		// the rest (KIL and the combined undocumented ops) are not used by
		// the games this core runs; treat as a 2-cycle NOP
		c.Cycles += 2
	}
}
