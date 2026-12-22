package basic

import (
	"path/filepath"
	"testing"
	"time"
)

func TestExamplesRun(t *testing.T) {
	files, _ := filepath.Glob("../examples/*.bas")
	for _, f := range files {
		m := NewMachine(nil)
		if err := m.Load(f); err != nil {
			t.Fatal(err)
		}
		go func() {
			time.Sleep(100 * time.Millisecond)
			for _, r := range "50" {
				m.Keys <- Key{R: r}
			}
			m.Keys <- Key{Code: KeyEnter}
			time.Sleep(2 * time.Second)
			m.Break()
		}()
		m.Direct("RUN")
		if m.errCode != 0 {
			t.Errorf("%s: error %d in %d", f, m.errCode, m.errLine)
		}
		for y := 0; y < rows; y++ {
			if s := m.Screen.RowText(y); len(s) > 0 {
				t.Log(s)
			}
		}
	}
}
