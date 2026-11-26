package simulation

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestMaskThresholdScalingAndOrientation(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.SetRGBA(0, 0, color.RGBA{127, 127, 127, 255})
	img.SetRGBA(1, 0, color.RGBA{128, 128, 128, 255})
	img.SetRGBA(0, 1, color.RGBA{255, 127, 255, 255})
	img.SetRGBA(1, 1, color.RGBA{255, 255, 255, 255})
	path := filepath.Join(t.TempDir(), "mask.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	grid, err := LoadGrid(path, 4)
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			want := 0
			if x >= 2 {
				want = 1
			}
			if grid[y][x] != want {
				t.Fatalf("grid[%d][%d] = %d, want %d", y, x, grid[y][x], want)
			}
		}
	}
}
