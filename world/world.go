package world

import (
	"fmt"

	"github.com/needl3/conways-game-of-life/world/cell"
	"github.com/needl3/conways-game-of-life/common"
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
}

func generateFrame(r, c uint) Frame {
	cells := make(Frame, r)
	for i := range r {
		cells[i] = make([]cell.Cell, c)
		for x := range c {
			cells[i][x] = cell.NewDeadCell(i, x)
		}
	}
	return cells
}

func NewWorld(r, c uint) Map {
	log.Info().Msgf("Initializing map with world size: (%d, %d)", r, c)

	return Map{
		activeFrame:  generateFrame(r, c),
		bufferFrame:  generateFrame(r, c),
		printBacklog: make(chan string, 10),
	}
}

func (m *Map) SwapActiveFrame() {
	tempFrame := m.activeFrame
	m.activeFrame = m.bufferFrame
	m.bufferFrame = tempFrame
}

func (m *Map) Next() bool {
	if len(m.activeFrame) == 0 {
		panic("Invalid map. Empty")
	}

	hasAliveCells := false
	m.population = 0
	for row := range m.activeFrame {
		for col := range m.activeFrame[row] {
			m.panicIfInvalidRowOrColProvided(row, col)
			nAliveNeighbours := m.countAliveNeighbours(row, col)

			hasAliveCells = hasAliveCells || nAliveNeighbours > 0

			activeCell := m.activeFrame[row][col]
			bufferCell := &m.bufferFrame[row][col]
			if bufferCell.SetDecision(activeCell.Decide(nAliveNeighbours)) {
				m.IncrPopulation()
			}
		}
	}
	m.SwapActiveFrame()
	m.IncrGeneration()
	if !m.Silent {
		m.PrintMap()
	}
	return hasAliveCells
}

func (m *Map) IncrGeneration() {
	m.generation++
}

func (m *Map) IncrPopulation() {
	m.population++
}

func (m *Map) countAliveNeighbours(r, c int) uint16 {
	aliveUpperCell := common.BoolToUint(m.IsUpperCellAlive(r, c))
	aliveRightCell := common.BoolToUint(m.IsRightCellAlive(r, c))
	aliveUpperRightCell := common.BoolToUint(m.IsUpperRightCellAlive(r, c))
	aliveLowerCell := common.BoolToUint(m.IsLowerCellAlive(r, c))
	aliveLeftCell := common.BoolToUint(m.IsLeftCellAlive(r, c))
	aliveLowerLeftCell := common.BoolToUint(m.IsLowerLeftCellAlive(r, c))
	aliveUpperLeftCell := common.BoolToUint(m.IsUpperLeftCellAlive(r, c))
	aliveLowerRightCell := common.BoolToUint(m.IsLowerRightCellAlive(r, c))

	return aliveUpperCell + aliveRightCell + aliveUpperRightCell + aliveLowerCell + aliveLeftCell + aliveLowerLeftCell + aliveUpperLeftCell + aliveLowerRightCell
}

func (m *Map) IsUpperCellAlive(r, c int) bool {
	if r == 0 {
		return false
	}

	return m.activeFrame[r-1][c].IsAlive()
}

func (m *Map) IsLowerCellAlive(r, c int) bool {
	if r == len(m.activeFrame)-1 {
		return false
	}

	return m.activeFrame[r+1][c].IsAlive()
}

func (m *Map) IsLeftCellAlive(r, c int) bool {
	if c == 0 {
		return false
	}

	return m.activeFrame[r][c-1].IsAlive()
}

func (m *Map) IsRightCellAlive(r, c int) bool {
	if c == len(m.activeFrame[0])-1 {
		return false
	}

	return m.activeFrame[r][c+1].IsAlive()
}

func (m *Map) IsUpperLeftCellAlive(r, c int) bool {
	if r == 0 || c == 0 {
		return false
	}
	return m.activeFrame[r-1][c-1].IsAlive()
}

func (m *Map) IsUpperRightCellAlive(r, c int) bool {
	if r == 0 || c == len(m.activeFrame[0])-1 {
		return false
	}
	return m.activeFrame[r-1][c+1].IsAlive()
}

func (m *Map) IsLowerLeftCellAlive(r, c int) bool {
	if r == len(m.activeFrame)-1 || c == 0 {
		return false
	}
	return m.activeFrame[r+1][c-1].IsAlive()
}

func (m *Map) IsLowerRightCellAlive(r, c int) bool {
	if r == len(m.activeFrame)-1 || c == len(m.activeFrame[0])-1 {
		return false
	}
	return m.activeFrame[r+1][c+1].IsAlive()
}

func (m *Map) panicIfInvalidRowOrColProvided(r, c int) {
	if r > len(m.activeFrame) || c > len(m.activeFrame[0]) || r < 0 || c < 0 {
		panic(fmt.Sprintf("Invalid row and column provided: (%d, %d)", r, c))
	}
}

func printRow(c string, n uint) string {
	s := ""
	for _ = range n {
		s += fmt.Sprintf(c)
	}
	s += fmt.Sprintf("\n")
	return s
}

func (m *Map) PrintMap() {
	printContent := "\033[H\033[2J"
	printContent += fmt.Sprintf("Generation: %d\n", m.generation)
	printContent += fmt.Sprintf("Population: %d\n", m.population)
	printContent += fmt.Sprintf(" ")
	printContent += printRow("-", uint(len(m.activeFrame[0])))

	for row := range m.activeFrame {
		printContent += fmt.Sprintf("|")
		for col := range m.activeFrame[row] {
			if m.activeFrame[row][col].IsAlive() {
				printContent += fmt.Sprintf("#")
			} else {
				printContent += fmt.Sprintf(" ")
			}
		}
		printContent += fmt.Sprintf("|\n")
	}

	printContent += fmt.Sprintf(" ")
	printContent += printRow("-", uint(len(m.activeFrame[0])))

	m.printBacklog <- printContent
}

func (m *Map) Display() {
	for displayContent := range m.printBacklog {
		fmt.Printf(displayContent)
	}
}

func (m *Map) Generation() uint {
	return m.generation
}

func (m *Map) Population() uint {
	return m.population
}

func (m *Map) SetAlive(r, c uint) {
	if r < uint(len(m.activeFrame)) && c < uint(len(m.activeFrame[0])) {
		m.activeFrame[r][c] = cell.NewAliveCell(r, c)
		m.bufferFrame[r][c] = cell.NewAliveCell(r, c)
	}
}

func (m *Map) AliveCells() [][]bool {
	cells := make([][]bool, len(m.activeFrame))
	for r := range m.activeFrame {
		cells[r] = make([]bool, len(m.activeFrame[r]))
		for c := range m.activeFrame[r] {
			cells[r][c] = m.activeFrame[r][c].IsAlive()
		}
	}
	return cells
}

func (m *Map) Seed(cellsAlive []cell.Cell) {
	for _, c := range cellsAlive {
		m.population++
		m.activeFrame[c.Row][c.Col] = c
	}
	log.Info().Msgf("Seeded initial world state with %d live cells", len(cellsAlive))
}
