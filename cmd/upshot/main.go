// Command upshot runs Burnin' Rubber headless and saves the widescreen picture
// (coin at 300, start at 400, a wandering stick after that).
//
//	upshot <roms> <outprefix> frame ...
package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/assets"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/board"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/stats"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/video"
)

func main() {
	roms, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	b := board.New(roms)
	b.HideHUD = video.HUDCell
	tr := stats.New()
	tr.Attach(b)
	hud := image.NewRGBA(image.Rect(0, 0, video.ScreenW, video.ScreenH))
	land := image.NewRGBA(image.Rect(0, 0, video.LandW, video.LandH))
	want := map[int]bool{}
	last := 0
	for _, a := range os.Args[3:] {
		n, _ := strconv.Atoi(a)
		want[n] = true
		last = max(last, n)
	}
	up := image.NewRGBA(image.Rect(0, 0, video.ScreenW, video.ScreenH))
	dirs := []byte{board.JoyLeft, board.JoyUp, board.JoyRight, board.JoyDown}
	for f := 0; f <= last; f++ {
		b.P1, b.System = 0xff, 0xff
		if f >= 300 && f < 305 {
			b.System &^= board.Coin1
		}
		if f >= 400 && f < 405 {
			b.System &^= board.Start1
		}
		if f > 500 {
			b.P1 &^= dirs[(f/60+f/23)%4]
			if f%40 < 3 {
				b.P1 &^= board.JoyFire
			}
		}
		b.RunFrame()
		b.DrainSamples()
		tr.Frame()
		if want[f] {
			video.Upright(up, b.Frame[:], b.Palette())
			video.Upright(hud, b.Tiles[:], b.Palette())
			video.Landscape(land, up, hud)
			stats.DrawPanels(land, tr)
			o, _ := os.Create(fmt.Sprintf("%s%05d.png", os.Args[2], f))
			png.Encode(o, land)
			o.Close()
		}
	}
}
