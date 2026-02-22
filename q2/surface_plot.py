import matplotlib.pyplot as plt
import numpy as np
from matplotlib import cm

# 1. Load the data from your Go program
data = np.loadtxt('data1.csv', delimiter=',')

# 2. Create the coordinate grid (Nx and Ny were 40 in your Go code)
Nx, Ny = data.shape
x = np.linspace(0, 1, Nx)
y = np.linspace(0, 1, Ny)
X, Y = np.meshgrid(x, y)

# 3. Set up the figure
fig, ax = plt.subplots(subplot_kw={"projection": "3d"}, figsize=(10, 7))

# 4. Plot the surface
surf = ax.plot_surface(X, Y, data, cmap=cm.coolwarm, linewidth=0, antialiased=False)

# 5. Add labels and numbers (Mandatory for the assignment!)
ax.set_xlabel('X Axis')
ax.set_ylabel('Y Axis')
ax.set_zlabel('f(x, y)')
ax.set_title('Surface Plot of f(x, y)')
fig.colorbar(surf, shrink=0.5, aspect=5)

# 6. Save the figure
plt.savefig('surface.png')
print("Successfully saved surface.png")

