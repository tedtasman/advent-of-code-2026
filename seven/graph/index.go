package graph

import (
	"fmt"
	"strconv"
	"strings"

	mapset "github.com/deckarep/golang-set/v3"
)

type PointIndex map[string]*Point

func (pi PointIndex) getDefault(name string) *Point {
	point := pi[name]
	if point == nil {
		newPoint := &Point{
			Name:  name,
			Pos:   nil,
			Edges: []Edge{},
		}
		pi[name] = newPoint
		return newPoint
	} else {
		return point
	}
}

func (pi PointIndex) addReference(from string, to string, offset *Position) {
	// fmt.Printf("Linking %s --> %s\n", from, to)
	newRef := &Reference{
		To:     to,
		Offset: offset,
	}
	// fmt.Println(newRef)
	existingPoint := pi.getDefault(from)
	existingPoint.Edges = append(existingPoint.Edges, *newRef)
}

func (pi PointIndex) addBisection(a string, b string, c string) {
	newBi := &Bisection{a, c}
	existingPoint := pi.getDefault(b)
	existingPoint.Edges = append(existingPoint.Edges, newBi)
}

func (pi PointIndex) addNeighbor(a string, b string, c string) {
	newBi := &Neighbor{b, c}
	existingPoint := pi.getDefault(a)
	existingPoint.Edges = append(existingPoint.Edges, newBi)
}

func (pi PointIndex) HandleLine(line string) {
	isDefinite := strings.Contains(line, "is at")
	isReference := strings.Contains(line, "from")
	isBisect := strings.Contains(line, "between")

	if isDefinite {
		pi.NewDefinite(line)
	} else if isReference {
		pi.NewReference(line)
	} else if isBisect {
		pi.NewBisection(line)
	} else {
		fmt.Printf("No match: %s\n", line)
	}
}

func (pi PointIndex) NewDefinite(line string) {
	parts := strings.Split(line, " ")
	coords := strings.Split(parts[3], ",")
	x, err := strconv.Atoi(coords[0])
	y, err := strconv.Atoi(coords[1])
	if err != nil {
		panic(fmt.Errorf("Failed to read: %s", line))
	}
	point := pi.getDefault(parts[0])
	if point.Pos == nil {
		point.Pos = &Position{X: x, Y: y}
	}
}

func (pi PointIndex) NewReference(line string) {
	parts := strings.Split(line, " ")

	offsets := strings.Split(parts[2], ",")

	xOffset, err := strconv.Atoi(offsets[0])
	yOffset, err := strconv.Atoi(offsets[1])
	if err != nil {
		panic(fmt.Errorf("Failed to read: %s", line))
	}

	pi.addReference(parts[0], parts[4], &Position{X: xOffset, Y: yOffset})
	pi.addReference(parts[4], parts[0], &Position{X: -xOffset, Y: -yOffset})
}

func (pi PointIndex) NewBisection(line string) {
	parts := strings.Split(line, " ")
	pi.addBisection(parts[3], parts[0], parts[5])
	pi.addNeighbor(parts[3], parts[0], parts[5])
	pi.addNeighbor(parts[5], parts[0], parts[3])
}

func (pi PointIndex) GetLocation(point *Point, visited mapset.Set[string]) *Position {
	if visited.Contains(point.Name) {
		return point.Pos
	}
	// fmt.Printf("Getting location for %s\n", point.Name)
	visited.Add(point.Name)
	i := 0
	for point.Pos == nil && i < len(point.Edges) {
		pos := point.Edges[i].Trace(pi, visited)
		if pos != nil {
			point.Pos = pos
		}
		i++
	}
	if point.Pos != nil {
		// fmt.Printf("%s is at %d,%d\n", point.Name, point.Pos.X, point.Pos.Y)
	}
	return point.Pos
}
