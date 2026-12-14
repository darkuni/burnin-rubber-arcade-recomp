package board

// SampleRate is the default audio output rate (Board.Rate overrides it).
const SampleRate = 44100

// runAY steps both chips n times and resamples their mix.
func (b *Board) runAY(n int) {
	rate := b.Rate
	if rate == 0 {
		rate = SampleRate
	}
	tickRate := int64(ayPerLine) * LinesPerFrm * 60 // ticks a second at 60 fps
	for i := 0; i < n; i++ {
		b.AY[0].Tick()
		b.AY[1].Tick()
		a0, a1, a2 := b.AY[0].Output()
		c0, c1, c2 := b.AY[1].Output()
		b.sumL += (a0 + a1 + a2 + c0 + c1 + c2) / 6
		b.sumN++
		b.snAcc += rate
		if b.snAcc >= tickRate {
			b.snAcc -= tickRate
			s := b.sumL / b.sumN
			b.sumL, b.sumN = 0, 0
			// the sound board's filters roll the top off around 7 kHz
			b.lp1 += (s - b.lp1) * 0.65
			b.lp2 += (b.lp1 - b.lp2) * 0.65
			y := b.lp2 - b.hpPrev + 0.9986*b.hp
			b.hpPrev, b.hp = b.lp2, y
			out := float32(y * 1.6 * Volume)
			b.samples = append(b.samples, out, out)
		}
	}
}

// Volume scales the output (1 = default).
var Volume = 1.0

// DrainSamples returns the stereo samples produced since the last call.
func (b *Board) DrainSamples() []float32 {
	s := b.samples
	b.samples = b.samples[len(b.samples):]
	if cap(b.samples) > 1<<16 {
		b.samples = nil
	}
	return s
}
