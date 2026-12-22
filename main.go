// Command n88basic is an N88-BASIC style interpreter for Windows and Linux.
package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/rimsky-yamatov/n88basic/basic"
	"math"
)

const sampleRate = 44100

type app struct {
	m     *basic.Machine
	img   *ebiten.Image
	pix   []byte
	quit  chan struct{}
	audio *audio.Context
	play  *audio.Player
	frame int
}

// Quit implements basic.Host.
func (a *app) Quit() { close(a.quit) }

// square renders notes as 16 bit stereo square waves.
func square(notes []basic.Note) []byte {
	var out []byte
	for _, n := range notes {
		count := int(n.Dur * sampleRate)
		for i := 0; i < count; i++ {
			v := int16(0)
			if n.Freq > 0 && i < count*7/8 {
				v = 3000
				if math.Mod(float64(i)*n.Freq/sampleRate, 1) >= 0.5 {
					v = -3000
				}
			}
			out = append(out, byte(v), byte(v>>8), byte(v), byte(v>>8))
		}
	}
	return out
}

// Play implements basic.Host.
func (a *app) Play(notes []basic.Note) {
	a.play = a.audio.NewPlayerFromBytes(square(notes))
	a.play.Play()
}

func main() {}
