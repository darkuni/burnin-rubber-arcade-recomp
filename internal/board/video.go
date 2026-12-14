package board

// decode pre-decodes the characters, sprites and road tiles.
func (b *Board) decode() {
	g := b.roms.GFX1
	bit := func(buf []byte, off int) byte { return buf[off/8] >> (7 - off%8) & 1 }
	// characters: 8x8, 3 planes 0x2000 apart (plane 0, the high bit, last)
	for t := 0; t < 1024; t++ {
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				o := (t*8+y)*8 + x
				b.chars[t][y*8+x] = bit(g[0x4000:], o)<<2 | bit(g[0x2000:], o)<<1 | bit(g, o)
			}
		}
	}
	// sprites: 16x16, the right half first in each 32-byte block
	for s := 0; s < 256; s++ {
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				o := s*256 + y*8 + x - 8
				if x < 8 {
					o = s*256 + 128 + y*8 + x
				}
				b.spr[s][y*16+x] = bit(g[0x4000:], o)<<2 | bit(g[0x2000:], o)<<1 | bit(g, o)
			}
		}
	}
	// road tiles: 16x16, 3 planes as nibbles (MAME bnj_tile16layout)
	r := b.roms.GFX2
	for t := 0; t < 64; t++ {
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				col := 3 - x/4 // x 0..3 at column 3*16*8
				o := t*512 + col*128 + y*8 + x%4
				b.road[t][y*16+x] = bit(r[0x1000:], o+4)<<2 | bit(r, o)<<1 | bit(r, o+4)
			}
		}
	}
}

// render draws the frame (MAME screen_update_bnj).
func (b *Board) render() {
	f := &b.Frame
	t := &b.Tiles
	if b.Scroll[0] != 0 {
		// the road: a 512x256 picture of 16x16 tiles, scrolled sideways
		scroll := int(b.Scroll[0]&2)*128 + 511 - int(b.Scroll[1])
		scroll = 767 - scroll
		for y := 0; y < 256; y++ {
			for x := 0; x < 256; x++ {
				bx := (x - scroll) & 511
				f[y*256+x] = 8 + b.roadPixel(bx, y)
			}
		}
		b.chars8(f, true, 1, b.HideHUD)
		*t = [256 * 256]byte{}
		b.chars8(t, true, -1, nil)
		b.sprites(f)
		b.chars8(f, true, 0, b.HideHUD)
	} else {
		*f = [256 * 256]byte{}
		b.chars8(f, false, -1, nil)
		*t = *f
		b.sprites(f)
	}
}

// roadPixel is pixel (x, y) of the 512x256 road picture.
func (b *Board) roadPixel(x, y int) byte {
	// MAME: sx = 496 - 16*column; columns 0..15 from offsets < $100,
	// 16..31 from the rest; rows 0..7 or 8..15 by (offs & $80)
	col := (496 - (x &^ 15)) / 16
	row := y / 16
	offs := (col%16)*8 + row%8
	if row >= 8 {
		offs |= 0x80
	}
	if col >= 16 {
		offs |= 0x100
	}
	v := b.BGRAM[offs]
	tile := int(v>>4) + (offs&0x80)>>3 + 32
	return b.road[tile&63][(y&15)*16+x&15]
}

// chars8 draws the character layer: pri -1 all, 0 or 1 only those whose
// code has bit 7 clear / set. hide, if set, leaves out cells by their
// position in the upright picture (column, row of 8x8 cells).
func (b *Board) chars8(f *[256 * 256]byte, transparent bool, pri int, hide func(cx, cy int) bool) {
	for offs := 0; offs < 0x400; offs++ {
		x := 31 - offs/32
		y := offs % 32
		if hide != nil && hide(y-1, 31-x) {
			continue
		}
		code := int(b.VRAM[offs]) + 256*int(b.CRAM[offs]&3)
		if pri >= 0 && pri != code>>7&1 {
			continue
		}
		g := &b.chars[code]
		for py := 0; py < 8; py++ {
			row := (y*8 + py) * 256
			for px := 0; px < 8; px++ {
				v := g[py*8+px]
				if v == 0 && transparent {
					continue
				}
				f[row+x*8+px] = v
			}
		}
	}
}

// sprites: 8 of them, kept in video RAM every $80 bytes.
func (b *Board) sprites(f *[256 * 256]byte) {
	for i := 0; i < 8; i++ {
		offs := i * 0x80
		attr := b.VRAM[offs]
		if attr&1 == 0 {
			continue
		}
		x := 240 - int(b.VRAM[offs+0x60])
		y := 240 - int(b.VRAM[offs+0x40])
		fx, fy := attr&4 != 0, attr&2 != 0
		code := b.VRAM[offs+0x20]
		b.sprite(f, code, x, y, fx, fy)
		b.sprite(f, code, x, y+256, fx, fy)
	}
}

func (b *Board) sprite(f *[256 * 256]byte, code byte, sx, sy int, fx, fy bool) {
	g := &b.spr[code]
	for y := 0; y < 16; y++ {
		py := sy + y
		if py < 0 || py > 255 {
			continue
		}
		gy := y
		if fy {
			gy = 15 - y
		}
		for x := 0; x < 16; x++ {
			px := sx + x
			if px < 0 || px > 255 {
				continue
			}
			gx := x
			if fx {
				gx = 15 - x
			}
			if v := g[gy*16+gx]; v != 0 {
				f[py*256+px] = v
			}
		}
	}
}
