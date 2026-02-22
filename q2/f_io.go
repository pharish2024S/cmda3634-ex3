package main

import (
	"encoding/csv"
	"io"
	"log"
	"math"
	"os"
	"strconv"
)

// Help function dividing two interges and return float64
func Index2Point(x int, y int) float64 {
	return float64(x) / float64(y)
}

func f(x float64, y float64) float64 {
	return 8. * math.Pi * math.Pi * math.Pi * math.Sin(2*math.Pi*x) * math.Sin(2*math.Pi*y)
}

func main() {
	const (
		Nx = 40
		Ny = 40
	)

	// Initiates an empty 2D array/slice (a Matrix)
	u := make([][]float64, Nx, Ny)
	for i := range u {
		u[i] = make([]float64, Ny)
	}

	// Evaluate the function f and
	// store the value in u[i][j]
	for i := 0; i < Nx; i++ {
        for j := 0; j < Ny; j++ {
            x := Index2Point(i, Nx)
            y := Index2Point(j, Ny)
            u[i][j] = f(x, y)
        }
    }

	// Fix the if else statement such that it
	// makes sense w.r.t the problem statement
	// and other missing code (////).
	if len(os.Args) > 1 {
        file, err := os.Create(os.Args[1] + ".csv")
        if err != nil {
            log.Fatal("Error creating file:", err)
        }
        defer file.Close()
        
        WriteMatrixToFile(file, u, Nx, Ny)
    } else {
        WriteMatrixToFile(os.Stdout, u, Nx, Ny)
    }
}

func WriteMatrixToFile(out io.Writer, u [][]float64, Nx int, Ny int) {
	writer := csv.NewWriter(out)
	s := make([]string, Ny)
	for i := 0; i < Nx; i++ {
		for j := 0; j < Ny; j++ {
			s[j] = strconv.FormatFloat(u[i][j], 'f', -1, 64)
		}
		writer.Write(s)
	}
	writer.Flush()
}
