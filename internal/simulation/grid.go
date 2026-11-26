package simulation

import (
	"fmt"
	"image/png"
	"os"
)

// LoadGrid preserves the supplied nearest-neighbour mask sampling and threshold.
func LoadGrid(path string, size int) ([][]int, error) {
	if size < 1 {
		return nil, fmt.Errorf("world size must be positive")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		return nil, err
	}
	bounds := img.Bounds()
	grid := make([][]int, size)
	for y := 0; y < size; y++ {
		grid[y] = make([]int, size)
		for x := 0; x < size; x++ {
			red, green, blue, _ := img.At(bounds.Min.X+x*bounds.Dx()/size, bounds.Min.Y+y*bounds.Dy()/size).RGBA()
			if red > 32768 && green > 32768 && blue > 32768 {
				grid[y][x] = 1
			}
		}
	}
	return grid, nil
}
