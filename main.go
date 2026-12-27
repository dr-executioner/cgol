package main

import (
	"fmt"
	"image/color"
	"log"
	"math/rand"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Game struct {
	grid    [][]bool
	counter int
}

func (g *Game) Update() error {
	g.counter++
	if g.counter == 45 {
		g.grid = nextGenGrid(g.grid)
		g.counter = 0
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	offsetX, offsetY := 10, 10
	rectWidth, rectHeight := 300, 300
	cellSize := 10
	gridColor := color.RGBA{100, 100, 100, 255}
	cellColor := color.RGBA{0, 120, 0, 255}
	vector.StrokeRect(screen, float32(offsetX), float32(offsetY), float32(rectWidth), float32(rectHeight), 1, gridColor, false)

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
		for j, col := range row {
			if col {
				vector.FillRect(screen, float32(offsetX)+float32(j*cellSize), float32(offsetY)+float32(i*cellSize), float32(cellSize)-1, float32(cellSize)-1, cellColor, false)
			}
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 320, 320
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
	for i, row := range grid {
		for j := range row {
			grid[i][j] = rand.Float64() < 0.2
		}
	}

	gameGrid := Game{grid: grid}

	ebiten.SetWindowSize(640, 720)
	ebiten.SetWindowTitle("Conway's Game Of Life")
	if err := ebiten.RunGame(&gameGrid); err != nil {
		log.Fatal(err)
	}

}
