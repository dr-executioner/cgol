package game

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	windowSize  = 640
	cellSize    = 20
	cellGap     = 2
	gridOffset  = 20
	updateEvery = 45
)

var (
	background = color.RGBA{R: 11, G: 14, B: 22, A: 255}
	dead       = color.RGBA{R: 20, G: 24, B: 33, A: 255}
	green      = color.RGBA{R: 34, G: 197, B: 94, A: 255}
	yellow     = color.RGBA{R: 251, G: 191, B: 36, A: 255}
	red        = color.RGBA{R: 153, G: 75, B: 90, A: 255}
)

type Game struct {
	grid     [][]bool
	previous [][]bool
	frame    int
}

// New creates a randomly populated square Game of Life grid.
func New(size int, density float64) *Game {
	grid := makeGrid(size)
	for row := range grid {
		for col := range grid[row] {
			grid[row][col] = rand.Float64() < density
		}
	}

	return &Game{grid: grid, previous: makeGrid(size)}
}

func (g *Game) Update() error {
	g.frame++
	if g.frame >= updateEvery {
		g.previous = g.grid
		g.grid = nextGeneration(g.grid)
		g.frame = 0
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(background)

	for row, cells := range g.grid {
		for col, alive := range cells {
			wasAlive := g.previous[row][col]
			cellColor := dead
			switch {
			case alive && wasAlive:
				cellColor = green
			case alive:
				cellColor = yellow
			case wasAlive:
				cellColor = red
			}

			x := float32(gridOffset + col*cellSize)
			y := float32(gridOffset + row*cellSize)
			drawCell(screen, x, y, float32(cellSize-cellGap), 2, cellColor)
		}
	}
}

func (g *Game) Layout(_, _ int) (int, int) {
	return windowSize, windowSize
}

func drawCell(screen *ebiten.Image, x, y, size, radius float32, clr color.Color) {
	vector.FillRect(screen, x, y+radius, size, size-2*radius, clr, true)
	vector.FillRect(screen, x+radius, y, size-2*radius, size, clr, true)
	vector.FillCircle(screen, x+radius, y+radius, radius, clr, true)
	vector.FillCircle(screen, x+size-radius, y+radius, radius, clr, true)
	vector.FillCircle(screen, x+radius, y+size-radius, radius, clr, true)
	vector.FillCircle(screen, x+size-radius, y+size-radius, radius, clr, true)
}

func makeGrid(size int) [][]bool {
	grid := make([][]bool, size)
	for row := range grid {
		grid[row] = make([]bool, size)
	}
	return grid
}

func countAliveNeighbours(grid [][]bool, row, col int) int {
	aliveCount := 0
	for rowOffset := -1; rowOffset <= 1; rowOffset++ {
		for colOffset := -1; colOffset <= 1; colOffset++ {
			if rowOffset == 0 && colOffset == 0 {
				continue
			}

			neighborRow := row + rowOffset
			neighborCol := col + colOffset
			if neighborRow < 0 || neighborRow >= len(grid) || neighborCol < 0 || neighborCol >= len(grid[neighborRow]) {
				continue
			}
			if grid[neighborRow][neighborCol] {
				aliveCount++
			}
		}
	}
	return aliveCount
}

func nextGeneration(grid [][]bool) [][]bool {
	next := makeGrid(len(grid))
	for row := range grid {
		for col, alive := range grid[row] {
			neighbors := countAliveNeighbours(grid, row, col)
			next[row][col] = neighbors == 3 || (alive && neighbors == 2)
		}
	}
	return next
}
