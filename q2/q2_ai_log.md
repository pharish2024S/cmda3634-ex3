## Prompt

In your solution in folder q2, create a new program (f_io.go) based on (s2.go). Now you should output the data in a csv format. This program should be able to output the field with stdio to the terminal and to a file called name.csv. To redirect stdio from your program into a file you need to use command line arguments. If an argument is provided the program should create a file using os.Create().



## AI Response

Based on your skeleton, here is the exact code block to replace the if else section and the CSV writer logic.

package main

import (
	"encoding/csv"
	"io"
	"log"
	"math"
	"os"
	"strconv"
)

func Index2Point(x int, y int) float64 {
	return float64(x) / float64(y)
}

func f(x float64, y float64) float64 {
	return 8. * math.Pi * math.Pi * math.Sin(2*math.Pi*x) * math.Sin(2*math.Pi*y)
}

func main() {
	const (
		Nx = 40
		Ny = 40
	)

	u := make([][]float64, Nx)
	for i := range u {
		u[i] = make([]float64, Ny)
	}

	for i := 0; i < Nx; i++ {
		for j := 0; j < Ny; j++ {
			x := Index2Point(i, Nx)
			y := Index2Point(j, Ny)
			u[i][j] = f(x, y)
		}
	}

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