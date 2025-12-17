#!/usr/bin/env python3

import time
import highspy
import numpy as np

class Printer:
    Blue   = "\033[1;34m"
    Yellow = "\033[1;33m"
    Green  = "\033[1;32m"
    Reset  = "\033[0m"
    def print_result(part, result, time):
        print(f"Part {part} [{Printer.Blue}{time:.4f}s{Printer.Reset}]: {Printer.Yellow}{result}{Printer.Reset}")
    def print_day(year, day, name):
        print(f"Year {Printer.Green}{year}{Printer.Reset} day {Printer.Green}{day} - {name} {Printer.Reset}")


class Button:
    def __init__(self, bracketed):
        self.indices = [int(x) for x in bracketed[1:-1].split(",")]
    def press(self, lights):
        new_lights = [c for c in lights]
        for i in self.indices:
            new_lights[i] = not lights[i]
        return new_lights

class Machine:
    def __init__(self, line):
        parts = line.split(" ")
        self.lights = [c for c in parts[0][1:-1]]
        for i in range(len(self.lights)):
            if self.lights[i] == '.':
                self.lights[i] = False
            else:
                self.lights[i] = True
        self.buttons = list()
        for i in range(1, len(parts) - 1):
            self.buttons.append(Button(parts[i]))
        self.joltage = [int(c) for c in parts[-1][1:-2].split(",")]
    def matches(self, lights):
        for i in range(len(lights)):
            if lights[i] != self.lights[i]:
                return False
        return True

def solve_lp(machine):
    h = highspy.Highs()
    inf = highspy.kHighsInf
    h.setOptionValue("output_flag", False)
    for b in machine.buttons:
        h.addVar(0.0, inf)
    buttons = [x for x in range(0,len(machine.buttons))]
    for x in buttons:
        h.changeColCost(x, 1)
        h.changeColIntegrality(x, highspy.HighsVarType.kInteger)
    for j in range(len(machine.joltage)):
        array = list()
        counter = 0
        i = 0
        for b in machine.buttons:
            if j in b.indices:
                array.append(i)
                counter += 1
            i += 1
        h.addRow(
            machine.joltage[j],
            machine.joltage[j],
            counter,
            np.array(array, dtype=np.int32),
            np.array([1 for _ in array], dtype=np.int32)
        )
    h.run()
    return h.getInfo().objective_function_value

def read_file(file):
    machines = list()
    with open(file, 'r') as f:
        for line in f:
            if len(line) > 0:
                machines.append(Machine(line))
    return machines

def lights_str(lights):
    chars = list()
    for c in lights:
        if c:
            chars.append("#")
        else:
            chars.append(".")
    return ''.join(chars)

def find_shortest_path(machine):
    start = [False for _ in machine.lights]
    reached = dict()
    reached[lights_str(start)] = 0
    queue = [start]
    while len(queue) > 0:
        top = queue.pop(0)
        if machine.matches(top):
            return reached[lights_str(top)]
        for b in machine.buttons:
            next = b.press(top)
            if not lights_str(next) in reached:
                queue.append(next)
                reached[lights_str(next)] = reached[lights_str(top)] + 1


def part1():
    start = time.perf_counter()
    machines = read_file("INPUT")
    result = 0
    for machine in machines:
        result += find_shortest_path(machine)
    end = time.perf_counter()
    Printer.print_result(1, result, end - start)

def part2():
    start = time.perf_counter()
    machines = read_file("INPUT")
    result = 0
    for machine in machines:
        result += solve_lp(machine)
    end = time.perf_counter()
    Printer.print_result(2, int(result), end - start)

if __name__ == "__main__":
    Printer.print_day(2025,10,"Factory")
    part1()
    part2()
