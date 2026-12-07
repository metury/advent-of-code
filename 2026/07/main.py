#!/usr/bin/env python3

import time
import numpy as np
import sympy as sp
import re


class Printer:
    Blue = "\033[1;34m"
    Yellow = "\033[1;33m"
    Green = "\033[1;32m"
    Reset = "\033[0m"

    def print_result(part, result, time):
        print(
            f"Part {part} [{Printer.Blue}{time:.4f}s{Printer.Reset}]: {Printer.Yellow}{result}{Printer.Reset}"
        )

    def print_day(year, day, name):
        print(
            f"Year {Printer.Green}{year}{Printer.Reset} day {Printer.Green}{day} - {name}{Printer.Reset}"
        )


class Coordinate:
    def __init__(self, name):
        self.name = name
        self.coordinates = [0, 0]
        self.shifts = []
        self.between = []


def read_file(file):
    coordinates = []
    positions = set()
    with open(file, "r") as f:
        for line in f:
            line = line.strip()
            if line == "":
                continue
            parts = line.split()
            name = parts[0]
            positions.add(name)
            c = Coordinate(name)
            if parts[2] == "at":
                c.coordinates = [int(x) for x in parts[3].split(",")]
            elif parts[2] == "between":
                c.between = [parts[3], parts[5]]
                positions.add(parts[3])
                positions.add(parts[5])
            else:
                c.shifts = [parts[4]] + [int(x) for x in parts[2].split(",")]
                positions.add(parts[4])

            coordinates.append(c)
    return coordinates, list(positions)


def solve(coordinates, positions):
    vars_list = sp.symbols(f"x0:{2 * len(positions)}")
    equations = []
    for coordinate in coordinates:
        idx = positions.index(coordinate.name)
        if coordinate.coordinates != [0, 0]:
            equations.append(sp.Eq(vars_list[2 * idx], coordinate.coordinates[0]))
            equations.append(sp.Eq(vars_list[2 * idx + 1], coordinate.coordinates[1]))
        elif len(coordinate.shifts) > 0:
            idx2 = positions.index(coordinate.shifts[0])
            equations.append(
                sp.Eq(vars_list[2 * idx] - vars_list[2 * idx2], coordinate.shifts[1])
            )
            equations.append(
                sp.Eq(
                    vars_list[2 * idx + 1] - vars_list[2 * idx2 + 1],
                    coordinate.shifts[2],
                )
            )
        else:
            idx2 = positions.index(coordinate.between[0])
            idx3 = positions.index(coordinate.between[1])
            equations.append(
                sp.Eq(
                    2 * vars_list[2 * idx] - vars_list[2 * idx2] - vars_list[2 * idx3],
                    0,
                )
            )
            equations.append(
                sp.Eq(
                    2 * vars_list[2 * idx + 1]
                    - vars_list[2 * idx2 + 1]
                    - vars_list[2 * idx3 + 1],
                    0,
                )
            )
    res = sp.solve(equations, vars_list)
    idx = positions.index("SHOVEL")
    i = positions.index("X")
    print(res[vars_list[2 * idx]], res[vars_list[2 * idx + 1]])
    print(res[vars_list[2 * i]], res[vars_list[2 * i + 1]])


def part1():
    start = time.perf_counter()
    coordinates, positions = read_file("INPUT")
    solve(coordinates, positions)
    result = 0
    end = time.perf_counter()
    Printer.print_result(1, result, end - start)


def part2():
    start = time.perf_counter()
    coordinates, positions = read_file("INPUT")
    result = 0
    end = time.perf_counter()
    Printer.print_result(2, int(result), end - start)


if __name__ == "__main__":
    Printer.print_day(2026, 7, "Lava Flows")
    part1()
    part2()
