package main

import (
	"container/heap"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

const (
	Blue   = "\033[1;34m"
	Yellow = "\033[1;33m"
	Green  = "\033[1;32m"
	Red    = "\033[1;31m"
	Reset  = "\033[0m"
)

// the four doors of a room (or of a whole block of rooms), in this order
const (
	N = iota
	S
	W
	E
)

const (
	INF        = 1 << 60
	EXPANSIONS = 8
)

func printResult(dur time.Duration, part, result int) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Yellow + fmt.Sprint(result) + Reset)
}

func printLastResult(dur time.Duration, part int, message string) {
	fmt.Println("Part " + fmt.Sprint(part) + " [" + Blue + fmt.Sprint(dur) + Reset + "]: " + Red + fmt.Sprint(message) + Reset)
}

type Position struct {
	x int
	y int
}

type Map struct {
	recursive [][]rune
	mundane   [][]bool
	name      rune
}

// Distances between the four doors of one room: dist[from][to].
type Distances [4][4]int

// Everything we need to know about a block of rooms (a room after some
// number of recursive expansions). All "door" values are the four middle
// doors of the block.
type Level struct {
	between Distances // distance from one middle door to another one
	left    [4]int    // best distance from ANY door on the left edge to the middle door
	right   [4]int    // best distance from ANY door on the right edge to the middle door
}

// A vertex of the graph of one recursive map: a block and one of its doors.
type Node struct {
	r    int
	c    int
	door int
}

type Item struct {
	node Node
	dist int
}

type Queue []Item

func (q Queue) Len() int            { return len(q) }
func (q Queue) Less(i, j int) bool  { return q[i].dist < q[j].dist }
func (q Queue) Swap(i, j int)       { q[i], q[j] = q[j], q[i] }
func (q *Queue) Push(x interface{}) { *q = append(*q, x.(Item)) }
func (q *Queue) Pop() interface{} {
	old := *q
	n := len(old)
	item := old[n-1]
	*q = old[:n-1]
	return item
}

func readFile(filePath string) map[rune]Map {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	lines = append(lines, "")
	buffer := []string{}
	maps := make(map[rune]Map)
	current := Map{}
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			if len(buffer) == 1 {
				parts := strings.Split(buffer[0], "\"")
				current.name = rune(parts[1][0])
				buffer = []string{}
			}
			if len(current.recursive) == 0 {
				for i, row := range buffer {
					current.recursive = append(current.recursive, []rune{})
					for _, elmt := range row {
						current.recursive[i] = append(current.recursive[i], rune(elmt))
					}
				}
				buffer = []string{}
			} else if len(current.mundane) == 0 {
				for i, row := range buffer {
					current.mundane = append(current.mundane, []bool{})
					for _, elmt := range row {
						current.mundane[i] = append(current.mundane[i], elmt == '.')
					}
				}
				buffer = []string{}
				maps[current.name] = current
				current = Map{}
			}
		} else {
			buffer = append(buffer, line)
		}
	}
	return maps
}

func (m Map) neighbours(p Position) []Position {
	positions := []Position{
		{p.x - 1, p.y},
		{p.x + 1, p.y},
		{p.x, p.y - 1},
		{p.x, p.y + 1},
	}
	res := []Position{}
	for _, pos := range positions {
		if pos.x >= 0 && pos.x < len(m.mundane) && pos.y >= 0 && pos.y < len(m.mundane) && m.mundane[pos.x][pos.y] {
			res = append(res, pos)
		}
	}
	return res
}

// The tiles where a room has its four openings (middle of each side).
func (m Map) doorPositions() [4]Position {
	size := len(m.mundane)
	mid := size / 2
	return [4]Position{{0, mid}, {size - 1, mid}, {mid, 0}, {mid, size - 1}}
}

// Plain breadth first search inside the mundane map of one room.
func (m Map) bfs(start Position) [][]int {
	size := len(m.mundane)
	dist := make([][]int, size)
	for i := range dist {
		dist[i] = make([]int, size)
		for j := range dist[i] {
			dist[i][j] = INF
		}
	}
	dist[start.x][start.y] = 0
	queue := []Position{start}
	for len(queue) > 0 {
		top := queue[0]
		queue = queue[1:]
		for _, n := range m.neighbours(top) {
			if dist[n.x][n.y] == INF {
				dist[n.x][n.y] = dist[top.x][top.y] + 1
				queue = append(queue, n)
			}
		}
	}
	return dist
}

// Level 0: a block is just one room, distances come from the mundane map.
func (m Map) baseLevel() Level {
	doors := m.doorPositions()
	level := Level{}
	for a := 0; a < 4; a++ {
		dist := m.bfs(doors[a])
		for b := 0; b < 4; b++ {
			level.between[a][b] = dist[doors[b].x][doors[b].y]
		}
	}
	// the left edge of a single room only has one door, the west one
	for b := 0; b < 4; b++ {
		level.left[b] = level.between[W][b]
		level.right[b] = level.between[E][b]
	}
	return level
}

// The middle doors of the recursive map, expressed as graph vertices.
func (m Map) doorNodes() [4]Node {
	size := len(m.recursive)
	mid := size / 2
	return [4]Node{{0, mid, N}, {size - 1, mid, S}, {mid, 0, W}, {mid, size - 1, E}}
}

func lookup(dist map[Node]int, n Node) int {
	d, ok := dist[n]
	if ok {
		return d
	}
	return INF
}

// Dijkstra on the graph of one recursive map. Every vertex is a (block, door)
// pair. Inside a block we jump between doors with the distances of the level
// below, and between two neighbouring blocks we walk one step through the
// middle doors. sources holds the starting distance of every start vertex.
func (m Map) shortest(levels map[rune]Level, sources map[Node]int) map[Node]int {
	size := len(m.recursive)
	dist := make(map[Node]int)
	q := &Queue{}
	relax := func(n Node, d int) {
		old, ok := dist[n]
		if !ok || d < old {
			dist[n] = d
			heap.Push(q, Item{n, d})
		}
	}
	for node, val := range sources {
		if val < INF {
			relax(node, val)
		}
	}
	for q.Len() > 0 {
		top := heap.Pop(q).(Item)
		if top.dist > lookup(dist, top.node) {
			continue
		}
		r, c, door := top.node.r, top.node.c, top.node.door
		room := levels[m.recursive[r][c]]
		// walk through the block to another one of its doors
		for other := 0; other < 4; other++ {
			if other == door || room.between[door][other] >= INF {
				continue
			}
			relax(Node{r, c, other}, top.dist+room.between[door][other])
		}
		// step into the neighbouring block
		switch door {
		case E:
			if c+1 < size {
				relax(Node{r, c + 1, W}, top.dist+1)
			}
		case W:
			if c > 0 {
				relax(Node{r, c - 1, E}, top.dist+1)
			}
		case S:
			if r+1 < size {
				relax(Node{r + 1, c, N}, top.dist+1)
			}
		case N:
			if r > 0 {
				relax(Node{r - 1, c, S}, top.dist+1)
			}
		}
	}
	return dist
}

// One expansion: the level of a block made out of the blocks of the level below.
func (m Map) nextLevel(levels map[rune]Level) Level {
	size := len(m.recursive)
	doors := m.doorNodes()
	next := Level{}
	for a := 0; a < 4; a++ {
		dist := m.shortest(levels, map[Node]int{doors[a]: 0})
		for b := 0; b < 4; b++ {
			next.between[a][b] = lookup(dist, doors[b])
		}
	}
	left := make(map[Node]int)
	right := make(map[Node]int)
	for r := 0; r < size; r++ {
		leftRoom := levels[m.recursive[r][0]]
		rightRoom := levels[m.recursive[r][size-1]]
		for d := 0; d < 4; d++ {
			left[Node{r, 0, d}] = leftRoom.left[d]
			right[Node{r, size - 1, d}] = rightRoom.right[d]
		}
	}
	distLeft := m.shortest(levels, left)
	distRight := m.shortest(levels, right)
	for b := 0; b < 4; b++ {
		next.left[b] = lookup(distLeft, doors[b])
		next.right[b] = lookup(distRight, doors[b])
	}
	return next
}

// The final answer: from any door on the left edge of the whole map to any
// door on the right edge.
func (m Map) answer(levels map[rune]Level) int {
	size := len(m.recursive)
	left := make(map[Node]int)
	for r := 0; r < size; r++ {
		room := levels[m.recursive[r][0]]
		for d := 0; d < 4; d++ {
			left[Node{r, 0, d}] = room.left[d]
		}
	}
	dist := m.shortest(levels, left)
	best := INF
	for r := 0; r < size; r++ {
		room := levels[m.recursive[r][size-1]]
		for d := 0; d < 4; d++ {
			v := lookup(dist, Node{r, size - 1, d})
			w := room.right[d]
			if v < INF && w < INF && v+w < best {
				best = v + w
			}
		}
	}
	return best
}

func solve(maps map[rune]Map, top rune, expansions int) int {
	levels := make(map[rune]Level)
	for name, m := range maps {
		levels[name] = m.baseLevel()
	}
	for i := 0; i < expansions; i++ {
		next := make(map[rune]Level)
		for name, m := range maps {
			next[name] = m.nextLevel(levels)
		}
		levels = next
	}
	return maps[top].answer(levels)
}

func partOne() {
	var result int
	start := time.Now()
	maps := readFile("INPUT")
	result = solve(maps, 'T', EXPANSIONS)
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	start := time.Now()
	end := time.Now()
	printLastResult(end.Sub(start), 2, "Deliver The Supplies")
}

func main() {
	fmt.Println("Year " + Green + "2026" + Reset + " day " + Green + "12 - Unfathomable Workshop" + Reset)
	partOne()
	partTwo()
}
