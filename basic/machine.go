package basic

import (
	"math/rand"
	"slices"
	"sync/atomic"
	"time"
)

// Key is one keystroke sent to the machine. R is set for characters, Code for other keys.
type Key struct {
	R    rune
	Code int
}

// Special key codes.
const (
	KeyEnter = iota + 1
	KeyBackspace
	KeyDelete
	KeyInsert
	KeyLeft
	KeyRight
	KeyUp
	KeyDown
	KeyHome
	KeyClear
	KeyEnd
	KeyTab
	KeyBreak
	KeyF1 // F1..F10 are consecutive
)

// KeyKana toggles romaji to katakana input.
const (
	KeyKana = 100
)

// Note is a tone (Freq 0 is a rest) lasting Dur seconds.
type Note struct{ Freq, Dur float64 }

// Host provides what the machine needs from the outside world.
type Host interface {
	Play(voices [][]Note)
	Quit()
}

type instr struct {
	line int
	mark byte // 'F' FOR, 'N' NEXT, 'W' WHILE, 'E' WEND
	fn   func()
}

type dataItem struct {
	s      string
	quoted bool
}

// Machine is a BASIC computer: program, variables, screen and keyboard.
type Machine struct {
	Screen *Screen
	Keys   chan Key
	host   Host
	brk    atomic.Bool

	prog     map[int]string
	code     []instr
	progLen  int
	lineAt   map[int]int
	dirty    bool
	pc       int
	contPC   int
	data     []dataItem
	dataLine map[int]int
	dataPos  int

	ev      events
	running atomic.Bool
	clock   time.Duration // TIME$ offset

	mem     [1 << 20]byte
	ports   [1 << 16]byte
	segment int

	common     map[string]bool
	vars       map[string]*Value
	arrays     map[string]*array
	fns        map[string]*userFn
	defType    [26]byte
	base       int
	depth      int
	forStack   []forFrame
	gosubStack []int
	whileStack []int

	onError           int
	inHandler         bool
	errCode, errLine  int
	resumePC          int
	trace             bool
	view              view
	lastX, lastY      float64
	files             map[int]*file
	rng               *rand.Rand
	lastRnd           float64
	start             time.Time
	auto, autoStep    int
	lastLine          int
	printColumn       int
	insert            bool
	kana              bool
	pending           string
	playOctave, tempo int
	noteLen           int
}

// NewMachine returns a powered-on machine. host may be nil.
func NewMachine(host Host) *Machine {
	m := &Machine{
		Screen: NewScreen(), Keys: make(chan Key, 4096), host: host,
		prog: map[int]string{}, files: map[int]*file{}, dirty: true, contPC: -1,
		rng: rand.New(rand.NewSource(1)), start: time.Now(),
		playOctave: 4, tempo: 120, noteLen: 4,
	}
	m.clearVars()
	m.view.clip = m.Screen.fullClip()
	return m
}

// Break asks the running program to stop.
func (m *Machine) Break() {
	m.brk.Store(true)
	select {
	case m.Keys <- Key{Code: KeyBreak}:
	default:
	}
}

func (m *Machine) lineNumbers() []int {
	out := make([]int, 0, len(m.prog))
	for n := range m.prog {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// changed invalidates everything that depends on the program text.
func (m *Machine) changed() {
	m.dirty, m.contPC = true, -1
}
