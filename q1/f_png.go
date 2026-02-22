package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func f(x float64, y float64) float64 {
	return 8 * math.Pi * math.Pi * math.Sin(2.*math.Pi*x) * math.Sin(2.*math.Pi*y)
}

func Indexes2Points(i, Nx, j, Ny int) (float64, float64) {
	return float64(i) / float64(Nx), float64(j) / float64(Ny)
}

func Float2Grey(x float64) color.Color {
	return color.Gray{128 + uint8(127.*x/(8*math.Pi*math.Pi))}
}

func main() {
	const (
		Nx = 800
		Ny = 800
	)

	img := image.NewRGBA(image.Rect(0, 0, Nx, Nx))

	for i := 0; i < Nx; i++ {
		for j := 0; j < Ny; j++ {
			x, y := Indexes2Points(i, Nx, j, Ny)
			val := f(x, y)
			img.Set(i, j, Float2Grey(val))
		}
	}

	out, _ := os.Create("f.png")
	png.Encode(out, img)
}
