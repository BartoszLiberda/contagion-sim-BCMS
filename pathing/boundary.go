package pathing

import (
	"image/png"
	"os"

	"github.com/bartoszliberda/contagion-sim-BCMS/gui"
)

func LoadGrid(path string) [][]int {
	//open map file
	file, fail := os.Open(path)
	if fail != nil {
		//if failed to open
		panic(fail)
	}
	img, err := png.Decode(file)
	if err != nil {
		//if fail to decode
		if err := file.Close(); err != nil {
			panic(err)
		}
		panic(err)
	}
	//close when done so we don't hog memory
	if err := file.Close(); err != nil {
		panic(err)
	}
	//get bounds of mask
	bounds := img.Bounds()
	W, H := bounds.Dx(), bounds.Dy()
	size := gui.WorldSize
	mapgrid := make([][]int, size)
	const grey = 32768
	for i := range size {
		mapgrid[i] = make([]int, size)
		Y := bounds.Min.Y + (i * H / size)
		for j := range size {
			X := bounds.Min.X + (j * W / size)
			red, green, blue, _ := img.At(X, Y).RGBA()
			//if its above or below grey, see if closer to
			// white or black, if white we store a 1
			if red > grey && green > grey && blue > grey {
				mapgrid[i][j] = 1
			}
		}
	}
	return mapgrid
}
