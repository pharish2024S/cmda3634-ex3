## Prompt

3.1 Implement a Linear Solver (35 points)¶
You can find the source code files for this exercise in the folder exercises/03-code. A classic method for solving Poisson problems is Gauss-Seidel iteration. One iteration of Gauss-Seidel loops over all the points of the grid with a 5-point finite difference stencil.
Nx := 80; Ny := 80; for i := 1; i < Nx-1; i++ { for j := 1; j < Ny-1; j++ { x := float64(i)/Nx; y := float64(j)/Ny; u[i][j] = 0.25 * (u[i+1][j] + u[i-1][j] + u[i][j+1] + u[i][j-1] + h*h*f(x, y)) } }
For this to work, you must define the variables for the solution field (u) and the source term (f) the same way as the question above. We call the residual a measure of the error... The residual norm (res) is calculated as:
res := 0.; for i := 1; i < Nx-1; i++ { for j := 1; j < Ny-1; j++ { x := float64(i)/Nx; y := float64(j)/Ny; res += math.Pow(h*h*f(x, y) - (4.0*u[i][j]-u[i-1][j]-u[i+1][j]-u[i][j+1]-u[i][j-1]), 2) } }; res = math.Sqrt(res)
Copy s3.go to q3 and rename it to poisson.go and fill in the missing components. Reuse the code implemented in q2 to output the solution u and generate a png-file. Run the program and collect the solver data as: go run Poisson.go > log.
3.2 Data (15 points). Using your terminal skills filter the log file such that you can plot the convergence plot... Generate a figure and save it as convergence.png.



## AI Response

package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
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

	// 1. Set up the solution as a 2D slice
	u := make([][]float64, Nx)
	for i := range u {
		u[i] = make([]float64, Ny)
	}

	// 2. Main Iteration Loop
	for k := 0; k < 10000; k++ {
		
		// Gauss-Seidel sweep (5-point finite difference stencil)
		for i := 1; i < Nx-1; i++ {
			for j := 1; j < Ny-1; j++ {
				x := float64(i) / float64(Nx)
				y := float64(j) / float64(Ny)
				
				// Formula: u_new = 0.25 * (neighbors + h^2 * f)
				u[i][j] = 0.25 * (u[i+1][j] + u[i-1][j] + u[i][j+1] + u[i][j-1] + h*h*f(x, y))
			}
		}

		// 3. Residual evaluation every 100 iterations
		if k%100 == 0 {
			res := 0.0
			for i := 1; i < Nx-1; i++ {
				for j := 1; j < Ny-1; j++ {
					x := float64(i) / float64(Nx)
					y := float64(j) / float64(Ny)
					
					// Residual formula provided in prompt
					term := h*h*f(x, y) - (4.0*u[i][j] - u[i-1][j] - u[i+1][j] - u[i][j+1] - u[i][j-1])
					res += math.Pow(term, 2)
				}
			}
			res = math.Sqrt(res)

			// Print to terminal for your 'log' file
			fmt.Printf("%d %e\n", k, res)

			// 4. Tolerance check: stop if converged
			if res < resTol {
				break
			}
		}
	}

	// 5. Final Step: Write the solution 'u' to a CSV file
	file, err := os.Create("u.csv")
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer file.Close()
	WriteMatrixToFile(file, u, Nx, Ny)
}

// The source term function f(x,y)
func f(x float64, y float64) float64 {
	return 8. * math.Pi * math.Pi * math.Sin(2.*math.Pi*x) * math.Sin(2.*math.Pi*y)
}

// CSV Writer Helper (Reuse from Q2)
func WriteMatrixToFile(out io.Writer, u [][]float64, Nx int, Ny int) {
	writer := csv.NewWriter(out)
	s := make([]string, Ny)
	for i := 0; i < Nx; i++ {
		for j := 0; j < Ny; j++ {
			s[j] = strconv.FormatFloat(u[i][j], 'g', -1, 64)
		}
		writer.Write(s)
	}
	writer.Flush()
}