package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"regexp"
	"strconv"
	"sort"
	"time"
)

const (
	Blue   = "\033[1;34m"
	Yellow = "\033[1;33m"
	Green  = "\033[1;32m"
	Reset  = "\033[0m"
)

func printResult(dur time.Duration, part, result int) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

func readFile(filePath string) [][3]int {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	positions := [][3]int{}
	reg := regexp.MustCompile("([0-9]+),([0-9]+),([0-9]+)")
	matches := reg.FindAllStringSubmatch(string(content), -1)
	for _, line := range matches {
		x, _ := strconv.Atoi(line[1])
		y, _ := strconv.Atoi(line[2])
		z, _ := strconv.Atoi(line[3])
		positions = append(positions, [3]int{x,y,z})
	}
	return positions
}

func eucliden_distance(a, b [3]int) float64 {
	x := math.Pow(float64(a[0] - b[0]), 2)
	y := math.Pow(float64(a[1] - b[1]), 2)
	z := math.Pow(float64(a[2] - b[2]), 2)
	return math.Sqrt(x + y + z)
}

func partOne() {
	result := 1
	start := time.Now()
	positions := readFile("INPUT")
	connected := make(map[[2][3]int]bool)
	cycles := make(map[[3]int]int)
	cycle_count := 0
	for i := 0; i < 1000; i++ {
		candidates := [2][3]int{positions[0], positions[1]}
		for f, first := range positions {
			for s, second := range positions {
				if f > s {
					cand_dist := eucliden_distance(candidates[0], candidates[1])
					new_cand := eucliden_distance(first, second)
					_, old_connected := connected[candidates]
					_, new_connected := connected[[2][3]int{first, second}]
					if old_connected {
							candidates = [2][3]int{first, second}
					} else if !new_connected && cand_dist > new_cand {
							candidates = [2][3]int{first, second}
					}
				}
			}
		}
		connected[candidates] = true
		c1, ok1 := cycles[candidates[0]]
		c2, ok2 := cycles[candidates[1]]
		if ok1 && ok2 {
			for key, val := range cycles {
				if val == c2 {
					cycles[key] = c1
				}
			}
		} else if ok1 {
			cycles[candidates[1]] = c1
		} else if ok2 {
			cycles[candidates[0]] = c2
		} else {
			cycles[candidates[0]] = cycle_count
			cycles[candidates[1]] = cycle_count
			cycle_count += 1
		}
	}
	counters := make(map[int]int)
	for _, val := range cycles {
		_, ok := counters[val]
		if ok {
			counters[val] += 1
		} else {
			counters[val] = 1
		}
	}
	array := []int{}
	for _, counter := range counters {
		array = append(array, counter)
	}
	sort.Ints(array)
	for i, j := 0, len(array)-1; i < j; i, j = i+1, j-1 {
        array[i], array[j] = array[j], array[i]
  }
	for i := 0; i < 3; i++ {
		result *= array[i]
	}
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	var result int
	start := time.Now()
	positions := readFile("INPUT")
	cycles := make(map[[3]int]int)
	cycle_count := 0
	var last [2][3]int
	for {
		candidates := [2][3]int{positions[0], positions[1]}
		for f, first := range positions {
			for s, second := range positions {
				if f > s {
					cand_dist := eucliden_distance(candidates[0], candidates[1])
					new_cand := eucliden_distance(first, second)
					c1, ok1 := cycles[candidates[0]]
					c2, ok2 := cycles[candidates[1]]
					c3, ok3 := cycles[first]
					c4, ok4 := cycles[second]
					if ok1 && ok2 && c1 == c2 {
						if !ok3 || !ok4 || c3 != c4 {
							candidates = [2][3]int{first, second}
						}
					} else if !ok3 || !ok4 || c3 != c4 {
						if cand_dist > new_cand {
							candidates = [2][3]int{first, second}
						}
					}
				}
			}
		}
		c1, ok1 := cycles[candidates[0]]
		c2, ok2 := cycles[candidates[1]]
		if ok1 && ok2 && c1 == c2 {
			break
		}
		if ok1 && ok2 {
			for key, val := range cycles {
				if val == c2 {
					cycles[key] = c1
				}
			}
		} else if ok1 {
			cycles[candidates[1]] = c1
		} else if ok2 {
			cycles[candidates[0]] = c2
		} else {
			cycles[candidates[0]] = cycle_count
			cycles[candidates[1]] = cycle_count
			cycle_count += 1
		}
		last = candidates
	}
	result = last[0][0] * last[1][0]
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2025" + Reset + " day " + Green + "8 - Playground" + Reset)
	partOne()
	partTwo()
}
