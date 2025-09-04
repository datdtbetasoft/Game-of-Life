package main

import (
	"fmt"
)

// Kích thước lưới
const (
	width  = 8
	height = 8
)

// Hàm đếm số ô sống xung quanh vị trí (x, y)
func countNeighbors(grid [][]bool, x, y int) int {
	dirs := []struct{ dx, dy int }{
		{-1, -1}, {0, -1}, {1, -1},
		{-1, 0} /*(x,y)*/, {1, 0},
		{-1, 1}, {0, 1}, {1, 1},
	}
	count := 0
	for _, d := range dirs {
		nx, ny := x+d.dx, y+d.dy
		if nx >= 0 && nx < width && ny >= 0 && ny < height && grid[ny][nx] {
			count++
		}
	}
	return count
}

// Hàm tạo thế hệ tiếp theo dựa trên quy tắc Conway
func nextGeneration(grid [][]bool) [][]bool {
	next := make([][]bool, height)
	for i := range next {
		next[i] = make([]bool, width)
	}

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			alive := grid[y][x]
			neighbors := countNeighbors(grid, x, y)

			if alive && (neighbors == 2 || neighbors == 3) {
				next[y][x] = true // Sống sót
			} else if !alive && neighbors == 3 {
				next[y][x] = true // Sinh mới
			} else {
				next[y][x] = false // Chết
			}
		}
	}
	return next
}

// Hàm in lưới ra màn hình
func printGrid(grid [][]bool) {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if grid[y][x] {
				fmt.Print("* ")
			} else {
				fmt.Print(". ")
			}
		}
		fmt.Println()
	}
	fmt.Println()
}

func main() {
	// Khởi tạo lưới ví dụ ban đầu (thế hệ 0)
	grid := [][]bool{
		{false, false, false, false, false, false, false, false},
		{false, false, false, true, true, false, false, false},
		{false, false, false, true, true, false, false, false},
		{false, false, false, true, true, false, false, false},
		{false, false, false, false, false, false, false, false},
		{false, false, false, false, false, false, false, false},
		{false, false, false, false, false, false, false, false},
		{false, false, false, false, false, false, false, false},
	}

	fmt.Println("Generation 0:")
	printGrid(grid)

	// Lặp và in 5 thế hệ tiếp theo
	for gen := 1; gen <= 5; gen++ {
		grid = nextGeneration(grid)
		fmt.Printf("Generation %d:\n", gen)
		printGrid(grid)
	}
}
