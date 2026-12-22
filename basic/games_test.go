package basic

import (
	"testing"
	"time"
)

// autoplay runs a game with its demo mode for a while.
func autoplay(t *testing.T, path string) *Machine {
	t.Helper()
	m := NewMachine(nil)
	if err := m.Load(path); err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(200 * time.Millisecond)
		m.Keys <- Key{R: 'a'}
		time.Sleep(12 * time.Second)
		m.Break()
	}()
	m.Direct("run")
	if m.errCode != 0 {
		t.Fatalf("error %d in %d", m.errCode, m.errLine)
	}
	for y := 0; y < rows; y++ {
		if s := m.Screen.RowText(y); s != "" {
			t.Log(s)
		}
	}
	return m
}

func TestTetris(t *testing.T) {
	m := autoplay(t, "../examples/tetris.bas")
	if v := m.vars["LN%"]; v == nil || v.N < 1 {
		t.Error("no line was cleared")
	}
}

func TestSnake(t *testing.T) {
	m := autoplay(t, "../examples/snake.bas")
	if v := m.vars["SC%"]; v == nil || v.N < 20 {
		t.Error("the snake did not eat")
	}
}
