![Demo GIF](./assets/cgol.gif)

# Conway’s Game of Life in Go

A small Game of Life simulation written in Go, drawn in a window with Ebitengine. I built it while learning Go.

## What it does

- Starts with a random scatter of live cells on a 30 by 30 grid.
- Updates the grid about every 45 frames using Conway’s rules.
- Draws live cells in green on a dark grid.

## The rules

1. A live cell with 2 or 3 live neighbours survives.
2. A dead cell with exactly 3 live neighbours becomes alive.
3. Every other cell is dead in the next generation.

The edges don’t wrap. Anything past the border counts as dead.

## Run it

You need Go installed. Then, from the project folder:

```
go mod tidy
go run .
```

## What’s inside

- makeGrid builds the 2D slice of bools.
- countAliveNeighbours counts the 8 surrounding cells.
- nextGenGrid reads the old grid and writes a new one.
- Game has Update, Draw and Layout, as Ebitengine needs.

## Ideas for later

- An infinite grid that you can drag around.
- Building logic circuits out of gliders, like a number comparator.

## Built with

- Go
- [Ebitengine](https://ebitengine.org)
