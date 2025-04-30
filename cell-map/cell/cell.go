package cell

const (
	UNDERPOPULATION_THRESHOLD = 2
	OVERPOPULATION_THRESHOLD  = 3
)

type Cell struct {
	alive bool
	Row   uint
	Col   uint
}

func NewAliveCell(r, c uint) Cell {
	return newCell(true, r, c)
}

func NewDeadCell(r, c uint) Cell {
	return newCell(false, r, c)
}

func newCell(state bool, r, c uint) Cell {
	return Cell{
		alive: state,
		Row:   r,
		Col:   c,
	}
}

func (c *Cell) IsAlive() bool {
	return c.alive
}

func (c *Cell) Decide(nAliveNeighbours uint16) bool {
	if nAliveNeighbours < UNDERPOPULATION_THRESHOLD || nAliveNeighbours > OVERPOPULATION_THRESHOLD {
		return false
	}

	if c.IsAlive() && (nAliveNeighbours == UNDERPOPULATION_THRESHOLD || nAliveNeighbours == OVERPOPULATION_THRESHOLD) {
		return true
	}

	if !c.IsAlive() && nAliveNeighbours == OVERPOPULATION_THRESHOLD {
		return true
	}

	return false

}

func (c *Cell) SetDecision(isAlive bool) bool {
	c.alive = isAlive
	return isAlive
}
