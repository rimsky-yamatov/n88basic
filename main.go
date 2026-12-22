// Command n88basic is an N88-BASIC style interpreter for Windows and Linux.
package main

import (
	"flag"
	"log"
	"math"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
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

// mix renders voices as square waves into 16 bit stereo.
func mix(voices [][]basic.Note) []byte {
	var sum []int
	for _, notes := range voices {
		at := 0
		for _, n := range notes {
			count := int(n.Dur * sampleRate)
			for len(sum) < at+count {
				sum = append(sum, 0)
			}
			for i := 0; n.Freq > 0 && i < count*7/8; i++ {
				v := 3000
				if math.Mod(float64(i)*n.Freq/sampleRate, 1) >= 0.5 {
					v = -v
				}
				sum[at+i] += v
			}
			at += count
		}
	}
	out := make([]byte, 0, len(sum)*4)
	for _, v := range sum {
		out = append(out, byte(v), byte(v>>8), byte(v), byte(v>>8))
	}
	return out
}

// Play implements basic.Host.
func (a *app) Play(voices [][]basic.Note) {
	a.play = a.audio.NewPlayerFromBytes(mix(voices))
	a.play.Play()
}

var specialKeys = map[ebiten.Key]int{
	ebiten.KeyEnter: basic.KeyEnter, ebiten.KeyNumpadEnter: basic.KeyEnter,
	ebiten.KeyBackspace: basic.KeyBackspace, ebiten.KeyDelete: basic.KeyDelete,
	ebiten.KeyInsert: basic.KeyInsert, ebiten.KeyArrowLeft: basic.KeyLeft,
	ebiten.KeyArrowRight: basic.KeyRight, ebiten.KeyArrowUp: basic.KeyUp,
	ebiten.KeyArrowDown: basic.KeyDown, ebiten.KeyHome: basic.KeyHome,
	ebiten.KeyEnd: basic.KeyEnd, ebiten.KeyTab: basic.KeyTab, ebiten.KeyF11: basic.KeyKana,
	ebiten.KeyF1: basic.KeyF1, ebiten.KeyF2: basic.KeyF1 + 1, ebiten.KeyF3: basic.KeyF1 + 2,
	ebiten.KeyF4: basic.KeyF1 + 3, ebiten.KeyF5: basic.KeyF1 + 4, ebiten.KeyF6: basic.KeyF1 + 5,
	ebiten.KeyF7: basic.KeyF1 + 6, ebiten.KeyF8: basic.KeyF1 + 7, ebiten.KeyF9: basic.KeyF1 + 8,
	ebiten.KeyF10: basic.KeyF1 + 9,
}

// repeating reports a key press, including auto repeat.
func repeating(k ebiten.Key) bool {
	d := inpututil.KeyPressDuration(k)
	return d == 1 || d > 30 && d%3 == 0
}

func (a *app) send(k basic.Key) { a.m.Press(k) }

// Update implements ebiten.Game.
func (a *app) Update() error {
	select {
	case <-a.quit:
		return ebiten.Termination
	default:
	}
	a.frame++
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl)
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyPause) ||
		ctrl && inpututil.IsKeyJustPressed(ebiten.KeyC) {
		a.m.Break()
		return nil
	}
	if !ctrl {
		for _, r := range ebiten.AppendInputChars(nil) {
			a.send(basic.Key{R: r})
		}
	}
	for k, code := range specialKeys {
		if !repeating(k) {
			continue
		}
		if code == basic.KeyHome && ebiten.IsKeyPressed(ebiten.KeyShift) {
			code = basic.KeyClear
		}
		a.send(basic.Key{Code: code})
	}
	return nil
}

// Draw implements ebiten.Game.
func (a *app) Draw(dst *ebiten.Image) {
	a.m.Screen.Render(a.pix, a.frame/20%2 == 0)
	a.img.WritePixels(a.pix)
	dst.DrawImage(a.img, nil)
}

// Layout implements ebiten.Game.
func (a *app) Layout(int, int) (int, int) { return basic.ScreenW, basic.ScreenH }

func main() {
	scale := flag.Float64("scale", 2, "window scale")
	run := flag.Bool("run", false, "run the given program at start")
	flag.Parse()
	a := &app{
		img:   ebiten.NewImage(basic.ScreenW, basic.ScreenH),
		pix:   make([]byte, basic.ScreenW*basic.ScreenH*4),
		quit:  make(chan struct{}),
		audio: audio.NewContext(sampleRate),
	}
	a.m = basic.NewMachine(a)
	a.m.Banner()
	name := flag.Arg(0)
	go func() {
		if name != "" {
			if err := a.m.Load(name); err != nil {
				a.m.Screen.Print(err.Error() + "\n")
			} else if *run {
				a.m.Enter("RUN")
			}
		}
		a.m.Loop()
	}()
	ebiten.SetWindowTitle("N88-BASIC")
	ebiten.SetWindowSize(int(basic.ScreenW**scale), int(basic.ScreenH**scale))
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(a); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
