package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	mapset "github.com/deckarep/golang-set/v3"
)

type lightGrid struct {
	sets map[int]mapset.Set[int]
	size int
	rows [][]int
}

func (lg *lightGrid) add(light1 int, light2 int) {
	set1, ok := lg.sets[light1]
	if ok {
		set1.Add(light2)
	} else {
		lg.sets[light1] = mapset.NewSet[int](light2)
	}

	set2, ok := lg.sets[light2]
	if ok {
		set2.Add(light1)
	} else {
		lg.sets[light2] = mapset.NewSet[int](light1)
	}
}

func (lg *lightGrid) tl() int {
	for light, set := range lg.sets {
		if set.Cardinality() == 2 {
			return light
		}
	}
	return -1
}

func (lg *lightGrid) firstRow(zero int) {
	row := make([]int, lg.size)
	row[0] = zero
	current := zero
	last := zero
	for i := range lg.size {
		row[i] = current
		for connection := range lg.sets[current].Iter() {
			if lg.sets[connection].Cardinality() <= 3 && connection != last {
				last = current
				current = connection
				break
			}
		}
	}
	lg.rows[0] = row
}

func (lg *lightGrid) nextRow(i int) bool {
	if i == lg.size-1 {
		return false
	}
	row := make([]int, lg.size)

	for j, light := range lg.rows[i] {
		for connection := range lg.sets[light].Iter() {
			if !(j > 0 && connection == lg.rows[i][j-1]) && !(j < lg.size-1 && connection == lg.rows[i][j+1]) {
				row[j] = connection
				lg.sets[connection].Remove(light)
			}
		}
	}
	lg.rows[i+1] = row
	return true
}

func (lg *lightGrid) nextZero(i int) int {
	for connection := range lg.sets[lg.rows[i][0]].Iter() {
		if connection != lg.rows[i][1] && !(i > 0 && connection == lg.rows[i-1][0]) && i < lg.size {
			return connection
		}
	}
	return -1
}

func (lg *lightGrid) buildGrid(zero int) {
	lg.rows = make([][]int, lg.size)
	lg.firstRow(zero)
	i := 0
	for lg.nextRow(i) {
		i++
	}
}

func main() {
	contents, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	lines := strings.Split(string(contents), "\n")

	lights := lightGrid{map[int]mapset.Set[int]{}, 0, nil}
	for _, line := range lines {
		parts := strings.Split(line, "-")
		light, err := strconv.Atoi(parts[0])
		if err != nil {
			panic(err)
		}
		connections := strings.Split(parts[1], ",")
		for _, connection := range connections {
			con, err := strconv.Atoi(connection)
			if err != nil {
				panic(err)
			}
			lights.add(light, con)
		}
	}
	lights.size = int(math.Sqrt(float64(len(lights.sets))))
	tl := lights.tl()

	x1, y1, x2, y2, x3, y3, x26, y26 := -1, -1, -1, -1, -1, -1, -1, -1

	lights.buildGrid(tl)
	for i, row := range lights.rows {
		for j, light := range row {
			if light == 1 {
				x1 = i
				y1 = j
			}
			if light == 2 {
				x2 = i
				y2 = j
			}
			if light == 3 {
				x3 = i
				y3 = j
			}
			if light == 2026 {
				x26 = i
				y26 = j
			}
		}
	}

	i := 0
	// 1: 47, 30
	// 2: 29, 59
	// 3: 56, 35
	// 56 > 47 > 29 && 59 > 35 > 30
	for !((x3 > x1) && (x1 > x2) && (y2 > y3) && (y3 > y1)) && i < 4 {
		x1, y1 = y1, lights.size-x1-1
		x2, y2 = y2, lights.size-x2-1
		x3, y3 = y3, lights.size-x3-1
		x26, y26 = y26, lights.size-x26-1
		i++
	}
	fmt.Printf("Rotation: %d:\n1: %d,%d\n2: %d,%d\n3: %d,%d\n2026: %d,%d\n", i*90, x1, y1, x2, y2, x3, y3, x26, y26)
	fmt.Printf("%d > %d > %d AND %d > %d > %d ?\n", x3, x1, x2, y2, y3, y1)

	xShift := 47 - x1
	yShift := 30 - y1

	fmt.Printf("1 Location:    %d,%d\n", x1+xShift, y1+yShift)
	fmt.Printf("2 Location:    %d,%d\n", x2+xShift, y2+yShift)
	fmt.Printf("3 Location:    %d,%d\n", x3+xShift, y3+yShift)
	fmt.Printf("2026 Location: %d,%d\n", x26+xShift, y26+yShift)
	fmt.Printf("Center value:  %d\n", lights.rows[lights.size/2][lights.size/2])
}
