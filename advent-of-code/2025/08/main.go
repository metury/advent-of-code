package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"regexp"
	"strconv"
	"slices"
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

type Vertex = [3]int
type Edge = [2]Vertex

func readFile(filePath string) []Vertex {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	vertices := [][3]int{}
	reg := regexp.MustCompile("([0-9]+),([0-9]+),([0-9]+)")
	matches := reg.FindAllStringSubmatch(string(content), -1)
	for _, line := range matches {
		x, _ := strconv.Atoi(line[1])
		y, _ := strconv.Atoi(line[2])
		z, _ := strconv.Atoi(line[3])
		vertices = append(vertices, Vertex{x,y,z})
	}
	return vertices
}

func eucliden_distance(e Edge) float64 {
	a := e[0]
	b := e[1]
	x := math.Pow(float64(a[0] - b[0]), 2)
	y := math.Pow(float64(a[1] - b[1]), 2)
	z := math.Pow(float64(a[2] - b[2]), 2)
	return math.Sqrt(x + y + z)
}

func get_graph(file_path string) ([]Vertex, []Edge) {
	vertices := readFile(file_path)
	edges := []Edge{}
	for i := 0; i < len(vertices); i++ {
		for j := i + 1; j < len(vertices); j++ {
			edges = append(edges, [2]Vertex{vertices[i], vertices[j]})
		}
	}
	distances := func(e, f Edge) int {
		return int(eucliden_distance(e) - eucliden_distance(f))
	}
	slices.SortFunc(edges, distances)
	return vertices, edges
}

func connect_cylces(vertices []Vertex, edges []Edge, upper_bound int) (map[Vertex]int, Edge) {
	cycle_count := 0
	cycles := make(map[Vertex]int)
	var last_edge Edge
	for i := 0; i < upper_bound; i++ {
		a := edges[i][0]
		b := edges[i][1]
		ca, oka := cycles[a]
		cb, okb := cycles[b]
		if oka && okb {
			if ca != cb {
				for key, val := range cycles {
					if val == cb {
						cycles[key] = ca
					}
				}
			}
		} else if oka {
			cycles[b] = ca
		} else if okb {
			cycles[a] = cb
		} else {
			cycles[a] = cycle_count
			cycles[b] = cycle_count
			cycle_count += 1
		}
		if len(cycles) == len(vertices) {
			check := cycles[vertices[0]]
			same := true
			for _, vertex := range vertices {
				same = same && cycles[vertex] == check
			}
			if same {
				last_edge = edges[i]
				break
			}
		}
	}
	return cycles, last_edge
}

func get_three_max(cycles map[Vertex]int) int{
	counters := make(map[int]int)
	for _, val := range cycles {
		counters[val] += 1
	}
	maximum := [3]int{1,1,1}
	for _, counter := range counters {
		if counter > maximum[0] {
			maximum[2] = maximum[1]
			maximum[1] = maximum[0]
			maximum[0] = counter
		} else if counter > maximum[1] {
			maximum[2] = maximum[1]
			maximum[1] = counter
		} else if counter > maximum[2] {
			maximum[2] = counter
		}
	}
	return maximum[0] * maximum[1] * maximum[2]
}

func partOne() {
	var result int
	start := time.Now()
	vertices, edges := get_graph("INPUT")
	cycles, _ := connect_cylces(vertices, edges, 1000)
	result = get_three_max(cycles)
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	var result int
	start := time.Now()
	vertices, edges := get_graph("INPUT")
	_, edge := connect_cylces(vertices, edges, len(edges))
	result = edge[0][0] * edge[1][0]
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2025" + Reset + " day " + Green + "8 - Playground" + Reset)
	partOne()
	partTwo()
}
