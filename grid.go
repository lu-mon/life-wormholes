package main

import (
	"bytes"
	"sync"
)

// X/Y and Dead/alive constants
const (
	X         = 0
	Y         = 1
	DEAD      = false
	ALIVE     = true
	DEAD_STR  = "□ "
	ALIVE_STR = "■ "
)

// Neighbour constants (refer to 'neighbours' array)
const (
	TOP_LEFT = iota
	TOP
	TOP_RIGHT
	LEFT
	RIGHT
	BOTTOM_LEFT
	BOTTOM
	BOTTOM_RIGHT
)

type Point struct {
	X int
	Y int
}

// Each cell stores a state and a list of neighbours
// If a cell is unaffected by wormholes, it just points to the 'neighbours' array
type Cell struct {
	Alive      bool
	Neighbours []Point
}

// Store two generations of cells and swap the references after iterating
type Grid struct {
	Cells     [][]Cell
	NextCells [][]Cell
}

// The 'direction' is the direction of the affected neighbour
// 'outTo' lists the affected neghbours when travelling from the wormhole cell to direction
// 'inTo' lists the affected neighbours when travelling to the wormhole cell from direction
type Wormhole struct {
	direction int
	outTo     []int
	inTo      []int
}

// Default neighbours - see constants above for order
var neighbours = []Point{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}}

// Define the two wormhole types
var holeTypes = map[string]Wormhole{
	"horizontal": {LEFT, []int{TOP_LEFT, LEFT, BOTTOM_LEFT}, []int{TOP_RIGHT, RIGHT, BOTTOM_RIGHT}},
	"vertical":   {TOP, []int{TOP_LEFT, TOP, TOP_RIGHT}, []int{BOTTOM_LEFT, BOTTOM, BOTTOM_RIGHT}},
}

func MakeGrid(width, height int) *Grid {
	gridCells := make([][]Cell, height)
	gridNextCells := make([][]Cell, height)

	for row := range gridCells {
		gridCells[row] = make([]Cell, width)
		gridNextCells[row] = make([]Cell, width)
		for cell := range gridCells[row] {
			gridCells[row][cell].Neighbours = neighbours
			gridNextCells[row][cell].Neighbours = neighbours
		}
	}

	return &Grid{gridCells, gridNextCells}
}

// Cell-level operation to link its neighbours to the cells at the opposite end of the wormhole
func (g *Grid) linkNeighbours(affectedCell Point, offset [2]int, affectedNeighbours []int, holeDir int) {
	if !g.exists(affectedCell.X, affectedCell.Y) {
		return
	}

	existingNeighbours := g.Cells[affectedCell.Y][affectedCell.X].Neighbours
	newNeighbours := make([]Point, len(existingNeighbours))
	for n, nbr := range existingNeighbours {
		newNeighbours[n] = nbr
	}

	for _, nbr := range affectedNeighbours {
		// This if statement prevents a neighbour being set if a higher priority wormhole already set it
		if existingNeighbours[nbr] != neighbours[nbr] && ((holeDir == TOP && nbr == BOTTOM_RIGHT) ||
			(holeDir == LEFT && (nbr == TOP_RIGHT || nbr == BOTTOM_LEFT || nbr == TOP_LEFT))) {
			continue
		}

		// Set based on default neighbours so that the offsets don't accumulate
		newNeighbours[nbr].X = neighbours[nbr].X + offset[X]
		newNeighbours[nbr].Y = neighbours[nbr].Y + offset[Y]
	}

	g.Cells[affectedCell.Y][affectedCell.X].Neighbours = newNeighbours
	g.NextCells[affectedCell.Y][affectedCell.X].Neighbours = newNeighbours
}

// Wormhole-level operation to link one end to the other
func (g *Grid) connectWormhole(wormhole [2]Point, hole Wormhole) {
	for e, endpoint := range wormhole {
		offset := offset(wormhole[1-e], endpoint)
		g.linkNeighbours(endpoint, offset, hole.outTo, hole.direction)
		g.linkNeighbours(absNeighbour(endpoint, hole.direction), offset, hole.inTo, hole.direction)
	}
}

// Grid-level operation to apply the wormhole map to the grid
func (g *Grid) ApplyWormholes(wormholes map[string][2]Point, holeType string) {
	for _, wormhole := range wormholes {
		g.connectWormhole(wormhole, holeTypes[holeType])
	}
}

func (g *Grid) Iterate() {
	var wg sync.WaitGroup
	for y := range g.Cells {
		wg.Add(1)
		go g.iterateRow(y, &wg)
	}
	wg.Wait()
	g.Cells, g.NextCells = g.NextCells, g.Cells
}

func (g *Grid) iterateRow(y int, wg *sync.WaitGroup) {
	defer wg.Done()
	for x := range g.Cells[y] {
		count := 0
		for _, nbr := range g.Cells[y][x].Neighbours {
			if g.alive(x+nbr.X, y+nbr.Y) {
				count++
			}
		}
		if count < 2 || count > 3 {
			g.NextCells[y][x].Alive = DEAD
		} else if count == 2 {
			g.NextCells[y][x].Alive = g.Cells[y][x].Alive
		} else if count == 3 {
			g.NextCells[y][x].Alive = ALIVE
		}
	}
}

// Put grid state into a string
func (g *Grid) String() string {
	var buffer bytes.Buffer
	for _, row := range g.Cells {
		for _, cell := range row {
			if cell.Alive {
				buffer.WriteString(ALIVE_STR)
			} else {
				buffer.WriteString(DEAD_STR)
			}
		}
		buffer.WriteString("\n")
	}
	return buffer.String()
}

func (g *Grid) exists(x, y int) bool {
	return x >= 0 && x < len(g.Cells[0]) && y >= 0 && y < len(g.Cells)
}

func (g *Grid) alive(x, y int) bool {
	if !g.exists(x, y) {
		return DEAD
	}
	return g.Cells[y][x].Alive
}

// Cell logic helper functions

func offset(p, q Point) [2]int {
	return [2]int{p.X - q.X, p.Y - q.Y}
}

// Gets the absolute neighbour (ignoring wormholes)
func absNeighbour(p Point, nbr int) Point {
	return Point{p.X + neighbours[nbr].X, p.Y + neighbours[nbr].Y}
}
