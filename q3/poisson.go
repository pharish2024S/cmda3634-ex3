package main

import (
	"fmt"
	"math"
	"os" // Added missing import
)

func main() {
	Solver()
}

func Solver() {
	const (
		Nx     = 80
		Ny     = 80
		h      = 1. / float64(Nx)
		resTol = 1e-8
	)

	// 1. Initialize the 2D slice for solution u (Nx+1 by Ny+1)
	u := make([][]float64, Nx+1)
	for i := range u {
		u[i] = make([]float64, Ny+1)
	}

	var res float64 // Use a single variable for the scope of the function

	for k := 0; k < 10000; k++ {
		// 2. Gauss-Seidel sweep
		for i := 1; i < Nx; i++ {
			for j := 1; j < Ny; j++ {
				x := float64(i) * h
				y := float64(j) * h
				u[i][j] = 0.25 * (u[i+1][j] + u[i-1][j] + u[i][j+1] + u[i][j-1] + h*h*f(x, y))
			}
		}

		// 3. Residual evaluation every 100 iterations
		if k%100 == 0 {
			res = 0.0 // Reset residual for this check
			for i := 1; i < Nx; i++ {
				for j := 1; j < Ny; j++ {
					x := float64(i) * h
					y := float64(j) * h
					// Finite difference residual formula
					val := (h * h * f(x, y)) - (4.0*u[i][j] - u[i-1][j] - u[i+1][j] - u[i][j+1] - u[i][j-1])
					res += val * val
				}
			}
			res = math.Sqrt(res)
			fmt.Printf("%d %.10e\n", k, res)

			// 4. Tolerance check
			if res < resTol {
				fmt.Printf("Converged at iteration %d\n", k)
				break
			}
		}
	}

	// 5. Write solution u to a csv file
	file, err := os.Create("u.csv")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	for i := 0; i <= Nx; i++ {
		for j := 0; j <= Ny; j++ {
			fmt.Fprintf(file, "%.8f", u[i][j])
			if j < Ny {
				fmt.Fprintf(file, ",")
			}
		}
		fmt.Fprintf(file, "\n")
	}
}

func f(x float64, y float64) float64 {
	return 8. * math.Pi * math.Pi * math.Sin(2.*math.Pi*x) * math.Sin(2.*math.Pi*y)
}