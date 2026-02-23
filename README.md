# Exercise 3

## Contents

1. Question: Output a discretized function
   ![f plot](q1/f.png)

   - [code](f_png.go)
   - [README](q1/README.md)
   - [AI log](q1/q1_ai_log.md)

2. Question: Simple I/O with CSV
   ![surface plot](q2/surface.png)

   ![screenshot](q2/screenshot.png)

   - [f_io](q2/f_io.go)
   - [code](q2/surface_plot.py) or [code](q2/surface_plot.m)
   - [data1](q2/data1.csv)
   - [data2](q2/data2.csv)
   - [AI log](q2/q2_ai_log.md)

3. Question: Poisson Solver
   ![surface plot](q3/u.png)

   ![convergence plot](q3/convergence.png)

   - [code](q3/poisson.go)
   - [README](q3/README.md)
   - [AI log](q3/q3_ai_log.md)

## Reflection

This exercise was a deep dive into how we actually see and solve math in code. The biggest takeaway for me was the workflow: moving from Go (where the heavy math happens) to Python (where the pretty pictures happen). Dealing with a restricted server environment on matrix was a bit of a headache, but it taught me how to find workarounds—like hunting for specific Anaconda paths or using virtual environments—when standard tools aren't available.

## AI use

AI helped me relaise that there wasa missing pip module and helped me write the bash command to run both surface_plot.py and plot.py. It helped me fill in the missing code segments as well whenever I got stuck.