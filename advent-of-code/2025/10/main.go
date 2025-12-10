package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"strconv"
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


func AppendFile(data, filename string) {
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(data); err != nil {
		log.Fatal(err)
	}
}

func WriteToFile(data, filename string) {
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(data); err != nil {
		log.Fatal(err)
	}
}

func (b* Button) at_most(joltage []int) int {
	my_min := 1_000_000
	for _, i := range b.indices {
		if joltage[i] < my_min {
			my_min = joltage[i]
		}
	}
	return my_min
}

type Button struct {
	indices []int
}

func (b* Button) press(lights []bool) []bool {
	new_lights := make([]bool, len(lights))
	for i := range new_lights {
		new_lights[i] = lights[i]
	}
	for _, i := range b.indices {
		new_lights[i] = !lights[i]
	}
	return new_lights
}

func (b* Button) remove(joltage []int, multi int) []int {
	new_joltage := make([]int, len(joltage))
	for i := range joltage {
		new_joltage[i] = joltage[i]
	}
	for _, i := range b.indices {
		new_joltage[i] -= multi
	}
	return new_joltage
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
					m.buttons[i - 1].indices = append(m.buttons[i - 1].indices, n)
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

func get_str(button_id int, current []int) string {
	return fmt.Sprint(current,button_id)
}

func write_equations(machine Machine, id int) int {
	file := fmt.Sprintf("tmp/lp-%d.lp",id)
	WriteToFile("", file)
	matrix := [][]bool{}
	AppendFile("Minimize\n", file)
	AppendFile("	obj: ", file)
	for j := range machine.buttons {
		AppendFile(fmt.Sprintf("a%d + ", j), file)
	}
	AppendFile("0\n", file)
	AppendFile("Subject To\n", file)
	for i, joltage := range machine.joltage {
		row := make([]bool, len(machine.buttons))
		AppendFile(fmt.Sprintf("	e%d: ", i), file)
		for j, button := range machine.buttons {
			for _, k := range button.indices {
				if k == i {
					row[j] = true
					AppendFile(fmt.Sprintf("a%d + ", j), file)
				}
			}
		}
		AppendFile(fmt.Sprintf("0 = %d\n", joltage), file)
		matrix = append(matrix, row)
	}
	AppendFile("Bounds\n", file)
	for j := range machine.buttons {
		AppendFile(fmt.Sprintf("0 <= a%d <= 500\n", j), file)
	}
	AppendFile("General\n", file)
	for j := range machine.buttons {
		AppendFile(fmt.Sprintf("a%d\n", j), file)
	}
	AppendFile("End\n", file)
	return 0
}

func str(joltage []int) string {
	return fmt.Sprint(joltage)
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
	for i, m := range machines {
		result += write_equations(m, i)
	}
	end := time.Now()
	printResult(end.Sub(start), 2, result)
}

func main() {
	fmt.Println("Year " + Green + "2025" + Reset + " day " + Green + "10 - Factory" + Reset)
	partOne()
	partTwo()
}
