import matplotlib.pyplot as plt
import numpy as np

# Load the iteration and residual columns from your filtered data
# unpack=True lets us assign the columns to two separate variables
iterations, residuals = np.loadtxt('filtered_log', unpack=True)

plt.figure(figsize=(10, 6))

# Use semilogy to create a log-scale on the Y-axis
plt.semilogy(iterations, residuals, 'k-o', markersize=3, label='L2 Residual')

plt.xlabel('Iteration Number')
plt.ylabel('Residual (L2 Norm)')
plt.title('Gauss-Seidel Convergence History')
plt.grid(True, which="both", ls="-", alpha=0.5)
plt.legend()

# The assignment requires this specific filename
plt.savefig('convergence.png')
print("Successfully generated convergence.png")