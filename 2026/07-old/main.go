package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"time"
)

const (
	Blue   = "\033[1;34m"
	Yellow = "\033[1;33m"
	Green  = "\033[1;32m"
	Reset  = "\033[0m"
)

func printResult(dur time.Duration, part int, result string) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

type Coordinate struct {
	computed      bool
	coord         [2]int
	shifts        [][2]int
	shift_names   []string
	between_names [][2]string
	name          string
}

func readFile(filePath string) map[string]Coordinate {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	re_location := regexp.MustCompile(`([^\s]+) is at ([0-9]+),([0-9]+)`)
	re_between := regexp.MustCompile(`([^\s]+) is between ([^\s]+) and ([^\s]+)`)
	re_compute := regexp.MustCompile(`([^\s]+) is ([\+\-0-9]+),([\+\-0-9]+) from ([^\s]+)`)
	match := re_location.FindAllStringSubmatch(string(content), -1)
	coordinates := make(map[string]Coordinate)
	for _, m := range match {
		name := m[1]
		val1, _ := strconv.Atoi(m[2])
		val2, _ := strconv.Atoi(m[3])
		coord, ok := coordinates[name]
		if ok {
			coord.coord = [2]int{val1, val2}
			coord.computed = true
			coordinates[name] = coord
		} else {
			coordinates[name] = Coordinate{name: name, coord: [2]int{val1, val2}, computed: true}
		}
	}
	match = re_between.FindAllStringSubmatch(string(content), -1)
	for _, m := range match {
		name := m[1]
		coord, ok := coordinates[name]
		if ok {
			coord.between_names = append(coord.between_names, [2]string{m[2], m[3]})
			coordinates[name] = coord
		} else {
			coordinates[name] = Coordinate{name: name, between_names: [][2]string{{m[2], m[3]}}, computed: false}
		}
	}
	match = re_compute.FindAllStringSubmatch(string(content), -1)
	for _, m := range match {
		name := m[1]
		val1, _ := strconv.Atoi(m[2])
		val2, _ := strconv.Atoi(m[3])
		coord, ok := coordinates[name]
		if ok {
			coord.shift_names = append(coord.shift_names, m[4])
			coord.shifts = append(coord.shifts, [2]int{val1, val2})
			coordinates[name] = coord
		} else {
			coordinates[name] = Coordinate{name: name, shifts: [][2]int{{val1, val2}}, computed: false, shift_names: []string{m[4]}}
		}
	}
	return coordinates
}

func inBetween(first, second int) int {
	return second + (first-second)/2
}

func fromBetween(middle, second int) int {
	return middle + (second - middle)
}

func computeLocations(coordinates map[string]Coordinate, goal string) {
	_, ok := coordinates[goal]
	if !ok {
		coordinates[goal] = Coordinate{computed: false}
	}
	cont := true
	for cont {
		resolved := 0
		cont = false
		for key, coord := range coordinates {
			if coord.computed {
				// Compute shifts.
				for i, shift := range coord.shifts {
					second_coord, ok := coordinates[coord.shift_names[i]]
					if !ok {
						coordinates[coord.shift_names[i]] = Coordinate{computed: false}
						second_coord = coordinates[coord.shift_names[i]]
					}
					if !second_coord.computed {
						second_coord.coord = [2]int{coord.coord[0] - shift[0], coord.coord[1] - shift[1]}
						second_coord.computed = true
						coordinates[coord.shift_names[i]] = second_coord
						cont = true
					}
				}
				// Compute for betweenes
				for _, names := range coord.between_names {
					second_coord, ok := coordinates[names[0]]
					third_coord, ok2 := coordinates[names[1]]
					if !ok {
						coordinates[names[0]] = Coordinate{computed: false}
						second_coord = coordinates[names[0]]
					}
					if !ok2 {
						coordinates[names[1]] = Coordinate{computed: false}
						third_coord = coordinates[names[1]]
					}
					if coord.computed && second_coord.computed && !third_coord.computed {
						third_coord.coord = [2]int{fromBetween(coord.coord[0], second_coord.coord[0]), fromBetween(coord.coord[1], second_coord.coord[1])}
						third_coord.computed = true
						coordinates[names[1]] = third_coord
						cont = true
					}
					if coord.computed && !second_coord.computed && third_coord.computed {
						second_coord.coord = [2]int{fromBetween(coord.coord[0], third_coord.coord[0]), fromBetween(coord.coord[1], third_coord.coord[1])}
						second_coord.computed = true
						coordinates[names[0]] = second_coord
						cont = true
					}
				}
			} else { // not computed
				resolved += 1
				for i, shift := range coord.shifts {
					name := coord.shift_names[i]
					second_coord, ok := coordinates[name]
					if !ok {
						coordinates[name] = Coordinate{computed: false}
					}
					if ok && second_coord.computed {
						coord.computed = true
						coord.coord = [2]int{second_coord.coord[0] + shift[0], second_coord.coord[1] + shift[1]}
						coordinates[key] = coord
						cont = true
					}
				}
				for _, names := range coord.between_names {
					second_coord, ok := coordinates[names[0]]
					third_coord, ok2 := coordinates[names[1]]
					if !ok {
						coordinates[names[0]] = Coordinate{computed: false}
					}
					if !ok2 {
						coordinates[names[1]] = Coordinate{computed: false}
					}
					if ok && ok2 && second_coord.computed && third_coord.computed {
						coord.computed = true
						coord.coord = [2]int{inBetween(second_coord.coord[0], third_coord.coord[0]), inBetween(second_coord.coord[1], third_coord.coord[1])}
						coordinates[key] = coord
						cont = true
					}
				}
			}
			fmt.Println(resolved)
		}
	}
}

func partOne() {
	start := time.Now()
	coordinates := readFile("INPUT")
	computeLocations(coordinates, "SHOVEL")
	res := coordinates["SHOVEL"].coord
	result := fmt.Sprintf("%d,%d", res[0], res[1])
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	start := time.Now()
	coordinates := readFile("INPUT")
	computeLocations(coordinates, "X")
	res := coordinates["X"].coord
	result := fmt.Sprintf("%d,%d", res[0], res[1])
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "7 - Lava Flows" + Reset)
	partOne()
	partTwo()
}
