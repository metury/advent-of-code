package main

import (
	"fmt"
	"log"
	"os"
	"strings"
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

type Button struct {
	indeces []int
}

func (b* Button) press(lights []bool) []bool {
	new_lights := make([]bool, len(lights))
	for i := range new_lights {
		new_lights[i] = lights[i]
	}
	for _, i := range b.indeces {
		new_lights[i] = !lights[i]
	}
	return new_lights
}

type Machine struct {
	lights []bool
	buttons []Button
	joltage []int
}

func (m* Machine) matches(lights []bool) bool {
	if len(lights) != len(m.lights) {
		return false
	}
	for i := 0; i < len(lights) && i < len(m.lights); i++ {
		if m.lights[i] != lights[i] {
			return false
		}
	}
	return true
}

func readFile(filePath string) []Machine {
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	machines := []Machine{}
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	for _, line := range lines {
		m := Machine{[]bool{}, []Button{}, []int{}}
		parts := strings.Split(line, " ")

		lights := parts[0][1:len(parts[0])-1]
		m.lights = make([]bool, len(lights))
		for i, light := range lights {
			if light == '#' {
				m.lights[i] = true
			} else {
				m.lights[i] = false
			}
		}
		
		m.buttons = make([]Button, len(parts) - 2)
		for i := 1; i < len(parts) - 1; i++ {
			button := parts[i][1:len(parts[i])-1]
			numbers := strings.Split(button, ",")
			m.buttons[i - 1] = Button{[]int{}}
			for _, number := range numbers {
				if len(number) > 0 {
					n, _ := strconv.Atoi(number)
					m.buttons[i - 1].indeces = append(m.buttons[i - 1].indeces, n)
				}
			}
		}

		joltage := parts[len(parts)-1][1:len(parts[len(parts)-1])-1]
		numbers := strings.Split(joltage, ",")
		m.joltage = make([]int, len(numbers))
		for i, number := range numbers {
			m.joltage[i], _ = strconv.Atoi(number)
		}

		machines = append(machines, m)
	}
	return machines
}

func light_as_string(lights []bool) string {
	characters := make([]rune, len(lights))
	for i, l := range lights {
		if l {
			characters[i] = '#'
		} else {
			characters[i] = '.'
		}
	}
	return string(characters)
}

func find_shortest_path(machine Machine) int {
	start := make([]bool, len(machine.lights))
	reached := make(map[string]int)
	reached[light_as_string(start)] = 0
	queue := [][]bool{start}
	for len(queue) > 0 {
		top := queue[0]
		if machine.matches(top) {
			return reached[light_as_string(top)]
		}
		queue = queue[1:]
		for _, button := range machine.buttons {
			next := button.press(top)
			_, ok := reached[light_as_string(next)]
			if !ok {
				reached[light_as_string(next)] = reached[light_as_string(top)] + 1
				queue = append(queue, next)
			}
		}
	}
	return reached[light_as_string(machine.lights)]
}

func partOne() {
	result := 0
	start := time.Now()
	machines := readFile("INPUT")
	for _, m := range machines {
		result += find_shortest_path(m)
	}
	end := time.Now()
	printResult(end.Sub(start), 1, result)
}

func partTwo() {
	result := 0
	start := time.Now()
	machines := readFile("INPUT")
	for _, m := range machines {
		result += find_shortest_path_joltage(m)
		fmt.Println(result)
	}
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2025" + Reset + " day " + Green + "10 - Factory" + Reset)
	partOne()
	partTwo()
}
