package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
	"math/big"
	"slices"
)

const (
	Blue   = "\033[1;34m"
	Yellow = "\033[1;33m"
	Green  = "\033[1;32m"
	Reset  = "\033[0m"
)

func printResult(dur time.Duration, part int, result big.Int) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(&result) + Reset)
}

type Device struct {
	name string
	outputs []string
}

type Path struct {
	must_contain []string
	path_counter []big.Int
	resolved_dependencies int
}

func new_path(contains []string) Path {
	return Path{must_contain: contains, path_counter: make([]big.Int, 4), resolved_dependencies: 0}
}

func (p* Path) update(next string) {
	for i, c := range p.must_contain {
		if c == next {
			p.path_counter[i+1].Add(&p.path_counter[i+1], &p.path_counter[0])
			p.path_counter[0] = *big.NewInt(0)
			j := (i + 1) % 2
			p.path_counter[3].Add(&p.path_counter[j+1], &p.path_counter[3])
			p.path_counter[j+1] = *big.NewInt(0)
		}
	}
}

func (p* Path) add(other Path) {
	p.resolved_dependencies += 1
	for i := range p.path_counter {
		p.path_counter[i].Add(&p.path_counter[i], &other.path_counter[i])
	}
}

func parse_device(input string) Device {
	parts := strings.Split(input, ":")
	outputs := strings.Split(parts[1][1:], " ")
	return Device{name: parts[0], outputs: outputs}
}

func readFile(filePath string) map[string]Device {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	devices := make(map[string]Device)
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		if len(line) > 0 {
			d := parse_device(line)
			devices[d.name] = d
		}
	}
	return devices
}

func insert(array []string, element string) []string {
	for i, e := range array {
		if e == element {
			array = slices.Delete(array, i, i+1)
			break
		}
	}
	return append(array, element)
}

func dependencies(devices map[string]Device, start string) map[string]int {
	counter := make(map[string]int)
	found := make(map[[2]string]bool)
	counter[start] = 0
	queue := []string{start}
	for len(queue) > 0 {
		top := queue[0]
		queue = queue[1:]
		for _, out := range devices[top].outputs {
			_, ok := found[[2]string{top,out}]
			if !ok {
				counter[out] += 1
				found[[2]string{top,out}] = true
				queue = append(queue, out)
			}
		}
	}
	return counter
}

func all_paths(devices map[string]Device, dependencies map[string]int, start string, end string, crucial []string) big.Int {
	counter := make(map[string]Path)
	counter[start] = new_path(crucial)
	counter[start].path_counter[0] = *big.NewInt(1)
	queue := []string{start}
	for len(queue) > 0 {
		top := queue[0]
		queue = queue[1:]
		for _, out := range devices[top].outputs {
			p, ok := counter[out]
			if !ok {
				p = new_path(crucial)
			}
			p.add(counter[top])
			p.update(out)
			counter[out] = p
			if p.resolved_dependencies == dependencies[out] {
				queue = append(queue, out)
			}
		}
	}
	if len(crucial) == 0 {
		return counter[end].path_counter[0]
	}
	return counter[end].path_counter[3]
}

func partOne() {
	var result big.Int
	start := time.Now()
	devices := readFile("INPUT")
	dep := dependencies(devices, "you")
	result = all_paths(devices, dep, "you", "out", []string{})
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	var result big.Int
	start := time.Now()
	devices := readFile("INPUT")
	dep := dependencies(devices, "svr")
	result = all_paths(devices, dep, "svr", "out", []string{"dac", "fft"})
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2025" + Reset + " day " + Green + "11 - Reactor" + Reset)
	partOne()
	partTwo()
}
