package world

import (
	"fmt"
	"strings"

	"github.com/needl3/conways-game-of-life/world/cell"
	"github.com/rs/zerolog/log"
)

type Frame [][]cell.Cell
type Map struct {
	generation   uint
	population   uint
	activeFrame  Frame
	bufferFrame  Frame
	printBacklog chan string
	Silent       bool
	cellsBuf     []bool // reused flat buffer for AliveCells
}

func generateFrame(r, c uint) Frame {
	cells := make(Frame, r)
	for i := range r {
		cells[i] = make([]cell.Cell, c)
	}
	return cells
}

func NewWorld(r, c uint) Map {
	log.Info().Msgf("Initializing map with world size: (%d, %d)", r, c)
	return Map{
		activeFrame:  generateFrame(r, c),
		bufferFrame:  generateFrame(r, c),
		printBacklog: make(chan string, 10),
		cellsBuf:     make([]bool, r*c),
	}
}

func (m *Map) SwapActiveFrame() {
	m.activeFrame, m.bufferFrame = m.bufferFrame, m.activeFrame
}

func (m *Map) Next() bool {
	if len(m.activeFrame) == 0 {
		panic("Invalid map. Empty")
	}

	rows := len(m.activeFrame)
	cols := len(m.activeFrame[0])
	hasAliveCells := false
	m.population = 0

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			var n uint16
			if r > 0 {
				if m.activeFrame[r-1][c].IsAlive() {
					n++
				}
				if c > 0 && m.activeFrame[r-1][c-1].IsAlive() {
					n++
				}
				if c < cols-1 && m.activeFrame[r-1][c+1].IsAlive() {
					n++
				}
			}
			if r < rows-1 {
				if m.activeFrame[r+1][c].IsAlive() {
					n++
				}
				if c > 0 && m.activeFrame[r+1][c-1].IsAlive() {
					n++
				}
				if c < cols-1 && m.activeFrame[r+1][c+1].IsAlive() {
					n++
				}
			}
			if c > 0 && m.activeFrame[r][c-1].IsAlive() {
				n++
			}
			if c < cols-1 && m.activeFrame[r][c+1].IsAlive() {
				n++
			}

			hasAliveCells = hasAliveCells || n > 0
			if m.bufferFrame[r][c].SetDecision(m.activeFrame[r][c].Decide(n)) {
				m.population++
			}
		}
	}

	m.SwapActiveFrame()
	m.generation++
	if !m.Silent {
		m.PrintMap()
	}
	return hasAliveCells
}

func (m *Map) PrintMap() {
	rows := len(m.activeFrame)
	cols := len(m.activeFrame[0])
	var sb strings.Builder
	sb.WriteString("\033[H\033[2J")
	fmt.Fprintf(&sb, "Generation: %d\nPopulation: %d\n ", m.generation, m.population)
	for range cols {
		sb.WriteByte('-')
	}
	sb.WriteByte('\n')
	for r := range rows {
		sb.WriteByte('|')
		for c := range cols {
			if m.activeFrame[r][c].IsAlive() {
				sb.WriteByte('#')
			} else {
				sb.WriteByte(' ')
			}
		}
		sb.WriteString("|\n")
	}
	sb.WriteByte(' ')
	for range cols {
		sb.WriteByte('-')
	}
	sb.WriteByte('\n')
	m.printBacklog <- sb.String()
}

func (m *Map) Display() {
	for displayContent := range m.printBacklog {
		fmt.Print(displayContent)
	}
}

func (m *Map) Generation() uint { return m.generation }
func (m *Map) Population() uint { return m.population }

func (m *Map) SetAlive(r, c uint) {
	if r < uint(len(m.activeFrame)) && c < uint(len(m.activeFrame[0])) {
		m.activeFrame[r][c] = cell.NewAliveCell(r, c)
		m.bufferFrame[r][c] = cell.NewAliveCell(r, c)
	}
}

func (m *Map) AliveCells() []bool {
	rows := len(m.activeFrame)
	cols := len(m.activeFrame[0])
	buf := m.cellsBuf
	for r := 0; r < rows; r++ {
		base := r * cols
		for c := 0; c < cols; c++ {
			buf[base+c] = m.activeFrame[r][c].IsAlive()
		}
	}
	return buf
}

func (m *Map) Seed(cellsAlive []cell.Cell) {
	for _, c := range cellsAlive {
		m.population++
		m.activeFrame[c.Row][c.Col] = c
	}
	log.Info().Msgf("Seeded initial world state with %d live cells", len(cellsAlive))
}
