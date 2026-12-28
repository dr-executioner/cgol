package main

import (
	"cgol/constants"
	"fmt"
	"image/color"
	"log"
	"math/rand"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Game struct {
	grid    [][]bool
	prev [][]bool
	counter int
}

func (g *Game) Update() error {
	g.counter++
	if g.counter == 45 {
		g.prev = g.grid
		g.grid = nextGenGrid(g.grid)
		g.counter = 0
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	cellSize, gap := 20, 2
	offsetX, offsetY := 20, 20

	screen.Fill(constants.Background)

	// cols, rows := rectWidth/cellSize, rectHeight/cellSize
	// for i := range cols {
	// 	if i == 0 {
	// 		continue
	// 	}
	// 	travelDistance := i * cellSize
	// 	vector.StrokeLine(screen, float32(offsetX)+float32(travelDistance), float32(offsetY), float32(offsetX)+float32(travelDistance), float32(offsetY)+float32(rectHeight), 1, gridColor, false)

	// }

	// for i := range rows {
	// 	if i == 0 {
	// 		continue
	// 	}
	// 	travelDistance := i * cellSize
	// 	vector.StrokeLine(screen, float32(offsetX), float32(offsetY)+float32(travelDistance), float32(offsetX)+float32(rectWidth), float32(offsetY)+float32(travelDistance), 1, gridColor, false)
	// }

	for i, row := range g.grid {
		for j, alive := range row {

			was := g.prev[i][j]
			clr := constants.Dead

			if alive && was {
				clr = constants.Green
			}else if alive {
				clr = constants.Yellow
			}else if was {
				clr = constants.Red
			}

			x := float32(offsetX + j*cellSize)
			y := float32(offsetY + i*cellSize)
			drawCell(screen, x, y, float32(cellSize-gap), 2, clr)
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 640, 640
}

func drawCell(screen *ebiten.Image, x, y, size, r float32, clr color.Color) {
	
	vector.FillRect(screen, x, y+r, size, size-2*r, clr, true)
	vector.FillRect(screen, x+r, y, size-2*r, size, clr, true)

	vector.FillCircle(screen, x+r, y+r, r, clr, true)          
	vector.FillCircle(screen, x+size-r, y+r, r, clr, true)      
	vector.FillCircle(screen, x+r, y+size-r, r, clr, true)      
	vector.FillCircle(screen, x+size-r, y+size-r, r, clr, true)
}

func makeGrid[T any](n int, fill T) [][]T {
	grid := make([][]T, n)
	for i := range grid {
		row := make([]T, n)
		for j := range row {
			row[j] = fill
		}
		grid[i] = row
	}
	return grid
}

func printGrid[T any](grid [][]T) {
	for _, row := range grid {
		for j, col := range row {
			if j > 0 {
				fmt.Print(" ")
			}
			fmt.Print(col)
		}
		fmt.Println()
	}
}

func countAliveNeighbours(grid [][]bool, row int, col int) int {
	aliveCount := 0
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			nr := row + dr
			nc := col + dc

			if nr < 0 || nc < 0 || nr >= len(grid) || nc >= len(grid[0]) {
				continue
			}

			if grid[nr][nc] {
				aliveCount++
			}
		}
	}
	return aliveCount
}

func nextGenGrid(grid [][]bool) [][]bool {
	nextGrid := makeGrid(len(grid), false)
	for i := range grid {
		for j := range grid[i] {
			aliveCount := countAliveNeighbours(grid, i, j)
			if grid[i][j] {
				if aliveCount == 2 || aliveCount == 3 {
					nextGrid[i][j] = true
				}
			} else {
				if aliveCount == 3 {
					nextGrid[i][j] = true
				}
			}
		}
	}
	return nextGrid
}

func main() {

	n := 30
	grid := makeGrid(n, false)
	prev:= makeGrid(n, false)
	for i, row := range grid {
		for j := range row {
			grid[i][j] = rand.Float64() < 0.2
		}
	}

	gameGrid := Game{grid: grid, prev: prev}

	ebiten.SetWindowSize(640, 640)
	ebiten.SetWindowTitle("Conway's Game Of Life")
	if err := ebiten.RunGame(&gameGrid); err != nil {
		log.Fatal(err)
	}

}
