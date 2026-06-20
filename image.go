package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

// Loads an image from a file
func loadImage(filename string) (image.Image, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return png.Decode(file)
}

// Loads the initial state of the grid from a PNG file
func loadInitialState(filename string) (*Grid, error) {
	img, err := loadImage(filename)
	if err != nil {
		return nil, err
	}

	bounds := img.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y
	grid := MakeGrid(width, height)

	for y := range height {
		for x := range width {
			r, g, b, _ := img.At(x, y).RGBA()
			state := r > 0 || g > 0 || b > 0
			grid.Cells[y][x].Alive = state
			grid.NextCells[y][x].Alive = state
		}
	}

	return grid, nil
}

// Loads the wormholes from a PNG file
func loadWormholes(filename string) (map[string][2]Point, error) {
	img, err := loadImage(filename)
	if err != nil {
		return nil, err
	}

	bounds := img.Bounds()
	wormholes := make(map[string][2]Point)

	for y := range bounds.Max.Y {
		for x := range bounds.Max.X {
			r, g, b, _ := img.At(x, y).RGBA()
			if r == 0 && g == 0 && b == 0 {
				continue
			}

			// Create a colour key and adds the wormhole location to a map
			// If the key doesn't already exist, the point is added with {} as the second point
			// If the key already exists, the point replaces the {}
			key := fmt.Sprintf("%d:%d:%d", r, g, b)
			if points, ok := wormholes[key]; ok {
				wormholes[key] = [2]Point{points[0], {x, y}}
			} else {
				wormholes[key] = [2]Point{{x, y}, {}}
			}
		}
	}

	return wormholes, nil
}

// Saves the current state of the grid as a PNG file
func saveGridAsPNG(grid *Grid, filename string) error {
	img := image.NewRGBA(image.Rect(0, 0, len(grid.Cells[0]), len(grid.Cells)))

	for y := range grid.Cells {
		for x := range grid.Cells[y] {
			if grid.Cells[y][x].Alive {
				img.Set(x, y, color.RGBA{255, 255, 255, 255}) // White for alive cells
			} else {
				img.Set(x, y, color.RGBA{0, 0, 0, 255}) // Black for dead cells
			}
		}
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, img)
}
