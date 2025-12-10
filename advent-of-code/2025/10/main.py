#!/usr/bin/env python3

import highspy
import numpy as np

def solve_lp_example():
    h = highspy.Highs()
    inf = highspy.kHighsInf
    col_x = 0 # Index for x
    h.addVar(0.0, inf) 
    col_y = 1 # Index for y
    h.addVar(0.0, inf)
    h.changeObjectiveSense(highspy.ObjSense.kMaximize)
    h.changeColCost(col_x, 3.0)
    h.changeColCost(col_y, 4.0)
    h.addRow(
        -inf, 14.0,                            # Lower and Upper bounds of the row
        2,                                     # Number of non-zero elements
        np.array([col_x, col_y], dtype=np.int32),   # Indices of variables
        np.array([1.0, 2.0], dtype=np.double)       # Coefficients (1x + 2y)
    )
    h.addRow(
        -inf, 0.0,
        2,
        np.array([col_x, col_y], dtype=np.int32),
        np.array([3.0, -1.0], dtype=np.double)
    )
    h.addRow(
        -inf, 2.0,
        2,
        np.array([col_x, col_y], dtype=np.int32),
        np.array([1.0, -1.0], dtype=np.double)
    )
    h.run()
    model_status = h.getModelStatus()
    info = h.getInfo()
    solution = h.getSolution()
    print(f"Model Status: {h.modelStatusToString(model_status)}")
    print(f"Objective Value: {info.objective_function_value}")
    print(f"Solution:")
    print(f"  x = {solution.col_value[col_x]}")
    print(f"  y = {solution.col_value[col_y]}")

def read_file(file):
    with open(file, 'r') as f:
        for line in f:
            print(line)

def part1():
    print(f"Part 1: {0}")

def part2():
    print(f"Part 2: {0}")

if __name__ == "__main__":
    print("Year 2025 day 10 - Factory")
    solve_lp_example()
    part1()
    part2()
