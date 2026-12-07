package main

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"

	mapset "github.com/deckarep/golang-set/v3"
)

var OPERATIONS = map[string](func(int, string) int){
	`\[[0-9]+\]`:         append,
	`\[\*[0-9]+\]`:       multiply,
	`\[/[0-9]+\]`:        divide,
	`\[[0-9]+->[0-9]+\]`: replace,
	`\[oct\]`:            octal,
	`\[bksp\]`:           backspace,
}

func append(current int, label string) int {
	text := label[1 : len(label)-1]
	value, err := strconv.Atoi(text)
	if err != nil {
		panic(err)
	}
	order := int(math.Pow10(len(text)))
	return current*order + value
}

func multiply(current int, label string) int {
	value, err := strconv.Atoi(label[2 : len(label)-1])
	if err != nil {
		panic(err)
	}
	return current * value
}

func divide(current int, label string) int {
	value, err := strconv.Atoi(label[2 : len(label)-1])
	if err != nil {
		panic(err)
	}
	return current / value
}

func replace(current int, label string) int {
	parts := strings.Split(label, "->")
	old := parts[0][1:]
	new := parts[1][:len(parts[1])-1]

	asString := strconv.Itoa(current)
	asString = strings.ReplaceAll(asString, old, new)

	value, err := strconv.Atoi(asString)
	if err != nil {
		panic(err)
	}
	return value
}

func octal(current int, _ string) int {
	new := 0
	order := 1
	for current > 0 {
		new += (current % 8) * order
		order *= 10
		current /= 8
	}
	return new
}

func backspace(current int, _ string) int {
	current /= 10
	return current
}

func pressButton(current int, label string) int {
	for pattern, fn := range OPERATIONS {
		match, err := regexp.Match(pattern, []byte(label))
		if err != nil {
			panic(err)
		}
		if match {
			new := fn(current, label)
			if new > 9999 {
				return current
			}
			return new
		}
	}
	panic("No button match")
}

type exploration_dfs struct {
	states     map[int]int
	buttons    []string
	maxPresses int
}

func explore_dfs(buttons []string, maxPresses int) map[int]int {
	exp := &exploration_dfs{
		map[int]int{},
		buttons,
		maxPresses,
	}
	dfs(exp, 0, 0)
	return exp.states
}

func dfs(exp *exploration_dfs, current int, depth int) {
	existing := exp.states[current]
	// value in map, not starting value
	explored := existing != 0
	// fmt.Printf("Current: %d, depth: %d, existing: %d\n", current, depth, existing)
	// already explored in fewer steps
	if explored && depth >= existing {
		// fmt.Printf("Already explored %d in %d steps (%d)\n", current, existing, depth)
		return
	}
	// out of steps
	if exp.maxPresses != -1 && depth == exp.maxPresses {
		// record if unexplored
		if !explored {
			exp.states[current] = depth
		}
		return
	}

	exp.states[current] = depth
	// fmt.Printf("states[%d] = %d. Depth = %d\n", current, existing, depth)
	for _, button := range exp.buttons {
		new := pressButton(current, button)
		// for range depth {
		// 	fmt.Printf(".")
		// }
		// fmt.Printf("%d\t%s\t-> %d\n", current, button, new)
		if current != new {
			// fmt.Printf("Button worked: %d (%d)\n", new, len(exp.states))
			dfs(exp, new, depth+1)
		}
	}
}

type exploration_bfs struct {
	states     map[int]mapset.Set[int]
	values     mapset.Set[int]
	buttons    []string
	maxPresses int
}

func explore_bfs(buttons []string, maxPresses int) mapset.Set[int] {

	exp := &exploration_bfs{
		map[int]mapset.Set[int]{
			0: mapset.NewSet[int](0),
		},
		mapset.NewSet[int](0),
		buttons,
		maxPresses,
	}
	bfs(exp, 1)

	outmap := mapset.NewSet[int]()
	for _, states := range exp.states {
		for state := range states.Iter() {
			outmap.Add(state)
		}
	}
	return outmap
}

func bfs(exp *exploration_bfs, depth int) {
	exp.states[depth] = mapset.NewSet[int]()
	added := false

	// fmt.Printf("Depth %d:\n", depth)
	for state := range exp.states[depth-1].Iter() {
		for _, button := range exp.buttons {
			newState := pressButton(state, button)
			if state != newState && !exp.values.Contains(newState) {
				// fmt.Printf("New state from %s: %d\n", button, newState)
				exp.states[depth].Add(newState)
				exp.values.Add(newState)
				added = true
			}
		}
	}

	if (exp.maxPresses == -1 || depth < exp.maxPresses) && added == true {
		bfs(exp, depth+1)
	}
}

func main() {
	var maxPresses int
	if len(os.Args) < 3 {
		maxPresses = -1
	} else {
		maxPresses, _ = strconv.Atoi(os.Args[2])
	}
	contents, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	buttons := strings.Split(string(contents), " ")
	// fmt.Println(buttons)
	options := explore_bfs(buttons, maxPresses)
	// fmt.Println(options)
	sum := 0
	for opt := range options.Iter() {
		sum += opt
	}
	fmt.Println(sum)

	// val := 0
	// val = pressButton(val, "[9]")
	// fmt.Println(val)
	// val = pressButton(val, "[*5]")
	// fmt.Println(val)
	// val = pressButton(val, "[/2]")
	// fmt.Println(val)
	// val = pressButton(val, "[22->123]")
	// fmt.Println(val)
	// val = pressButton(val, "[oct]")
	// fmt.Println(val)
	// val = pressButton(val, "[bksp]")
	// fmt.Println(val)
}
