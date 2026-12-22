// Command n88basic is an N88-BASIC style interpreter for Windows and Linux.
package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/rimsky-yamatov/n88basic/basic"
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

func main() {}
