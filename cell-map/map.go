package cell_map

import (
	"fmt"

	"github.com/needl3/conways-game-of-life/cell-map/cell"
	"github.com/needl3/conways-game-of-life/common"
	"github.com/rs/zerolog/log"
)

type Frame [][]cell.Cell
type Map struct {
	generation  uint
	population  uint
	activeFrame Frame
	bufferFrame Frame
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

func NewMap(r, c uint) Map {
	log.Info().Msgf("Initializing map with world size: (%d, %d)", r, c)

	return Map{
		activeFrame: generateFrame(r, c),
		bufferFrame: generateFrame(r, c),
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

func printRow(c string, n uint) {
	for _ = range n {
		fmt.Printf(c)
	}
	fmt.Printf("\n")
}

func (m *Map) PrintMap() {
	fmt.Printf("\033[H\033[2J")
	fmt.Println("Generation: ", m.generation)
	fmt.Println("Population: ", m.population)
	fmt.Printf(" ")
	printRow("-", uint(len(m.activeFrame[0])))

	for row := range m.activeFrame {
		fmt.Printf("|")
		for col := range m.activeFrame[row] {
			if m.activeFrame[row][col].IsAlive() {
				fmt.Printf("#")
			} else {
				fmt.Printf(" ")
			}
		}
		fmt.Printf("|\n")
	}

	fmt.Printf(" ")
	printRow("-", uint(len(m.activeFrame[0])))
}

func (m *Map) Seed(cellsAlive []cell.Cell) {
	for _, c := range cellsAlive {
		m.population++
		m.activeFrame[c.Row][c.Col] = c
	}
	log.Info().Msgf("Seeded initial world state with %d live cells", len(cellsAlive))
}
