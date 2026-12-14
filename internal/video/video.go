// Package video turns the board's 256x256 frame into the pictures the player
// sees: the original upright (portrait) screen or the widescreen layout.
package video

import (
	"image"
	"image/color"
)

// Upright picture: the visible 256x240 of the board, turned 90 degrees
// (MAME ROT270), so 240 wide and 256 tall.
const (
	ScreenW = 240
	ScreenH = 256
)

// Upright converts a board frame (colour indices) into the upright picture.
func Upright(dst *image.RGBA, frame []byte, pal *[256]color.RGBA) {
	for oy := 0; oy < ScreenH; oy++ {
		x := 255 - oy
		do := oy * dst.Stride
		for ox := 0; ox < ScreenW; ox++ {
			c := pal[frame[(ox+8)*256+x]]
			dst.Pix[do], dst.Pix[do+1], dst.Pix[do+2], dst.Pix[do+3] = c.R, c.G, c.B, 255
			do += 4
		}
	}
}

// Widescreen layout: the whole 240x256 upright picture sits in the middle
// of a 456x256 (16:9) canvas, without the read-outs the cabinet lays over
// the road; those move into the two 108 pixel side bars.
const (
	LandW    = 456
	LandH    = 256
	SideW    = 108
	FieldTop = 0
	FieldH   = 256
	FieldY   = 0
	RightX   = SideW + ScreenW

	LeftStatsY  = 112 // where the stats panels start
	RightStatsY = 34
)

type Rect struct{ X, Y, W, H int }

// HUD pieces of the upright picture (8x8 cells: see HUDCell).
var (
	HudP1      = Rect{24, 8, 64, 16}   // 1UP and the score
	HudHi      = Rect{88, 8, 88, 16}   // HI SCORE
	HudSpeed   = Rect{0, 24, 80, 48}   // the speed read-out
	HudLives   = Rect{16, 216, 56, 8}  // cars in reserve
	HudPattern = Rect{16, 224, 56, 16} // PATTERN n
)

// HUDCell reports whether an 8x8 cell of the upright picture belongs to a
// read-out that the widescreen layout moves to a side bar.
func HUDCell(cx, cy int) bool {
	switch {
	case cy == 1 || cy == 2:
		return true
	case cy >= 3 && cy <= 8:
		return cx <= 9
	case cy >= 27 && cy <= 29:
		return cx <= 9
	}
	return false
}

// Blit copies src rectangle r to (dx, dy) in dst.
func Blit(dst, src *image.RGBA, r Rect, dx, dy int) {
	for y := 0; y < r.H; y++ {
		so := src.PixOffset(r.X, r.Y+y)
		do := dst.PixOffset(dx, dy+y)
		copy(dst.Pix[do:do+r.W*4], src.Pix[so:so+r.W*4])
	}
}

// Fill paints a rectangle.
func Fill(dst *image.RGBA, r Rect, c color.RGBA) {
	for y := r.Y; y < r.Y+r.H; y++ {
		o := dst.PixOffset(r.X, y)
		for x := 0; x < r.W; x++ {
			dst.Pix[o+4*x], dst.Pix[o+4*x+1], dst.Pix[o+4*x+2], dst.Pix[o+4*x+3] = c.R, c.G, c.B, c.A
		}
	}
}

var (
	black   = color.RGBA{0, 0, 0, 255}
	divider = color.RGBA{40, 60, 40, 255}
)

// clipBlit copies src rectangle r to (dx, dy), keeping it inside x0 .. x1-1.
func clipBlit(dst, src *image.RGBA, r Rect, dx, dy, x0, x1 int) {
	if dx < x0 {
		r.X += x0 - dx
		r.W -= x0 - dx
		dx = x0
	}
	if dx+r.W > x1 {
		r.W = x1 - dx
	}
	if r.W > 0 {
		Blit(dst, src, r, dx, dy)
	}
}

// Landscape builds the widescreen picture from the upright one. hud is the
// upright picture of the character layer alone, where the read-outs are
// taken from.
func Landscape(dst, up, hud *image.RGBA) {
	Fill(dst, Rect{0, 0, LandW, LandH}, black)
	Blit(dst, up, Rect{0, FieldTop, ScreenW, FieldH}, SideW, FieldY)
	l := func(r Rect, x, y int) { clipBlit(dst, hud, r, x, y, 0, SideW-2) }
	rr := func(r Rect, x, y int) { clipBlit(dst, hud, r, RightX+x, y, RightX+2, LandW) }
	l(HudP1, 22, 6)
	l(HudSpeed, 14, 28)
	l(HudLives, 26, 80)
	l(HudPattern, 26, 90)
	rr(HudHi, 10, 6)
	for y := 0; y < LandH; y++ {
		dst.SetRGBA(SideW-1, y, divider)
		dst.SetRGBA(RightX, y, divider)
	}
}
