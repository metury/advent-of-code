#!/usr/bin/env python3

def read_file(file):
    cubes = dict()
    with open(file, 'r') as f:
        for line in f:
            cubes[line[:-1]] = True
    return cubes

def part1():
    my_sum = 0
    cubes = read_file("INPUT")
    for cube in cubes:
        coords = [int(x) for x in cube.split(",")]
        for i in range(len(coords)):
            coords[i] += 1
            cand = ",".join([str(x) for x in coords])
            if not cand in cubes:
                my_sum += 1
            coords[i] -= 2
            cand = ",".join([str(x) for x in coords])
            if not cand in cubes:
                my_sum += 1
            coords[i] += 1
    print(f"Part 1: {my_sum}")

# This part is wrong. You have to do search starting from one face.
# If you manage to go outside cunt it in, otherwise not.
def part2():
    my_sum = 0
    cubes = read_file("INPUT")
    for cube in cubes:
        coords = [int(x) for x in cube.split(",")]
        for i in range(len(coords)):
            in_front = True
            in_back = True
            for j in range(20):
                if j < coords[i]:
                    tmp = coords[i]
                    coords[i] = j
                    cand = ",".join([str(x) for x in coords])
                    if cand in cubes:
                        in_front = False
                    coords[i] = tmp
                if j > coords[i]:
                    tmp = coords[i]
                    coords[i] = j
                    cand = ",".join([str(x) for x in coords])
                    if cand in cubes:
                        in_back = False
                    coords[i] = tmp
            if in_front:
                my_sum += 1
            if in_back:
                my_sum += 1
    print(f"Part 2: {my_sum}")

if __name__ == "__main__":
    print("Year 2022 day 18 - Boiling Boulders")
    part1()
    part2()
