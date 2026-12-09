package main

import (
	"fmt"
	"os"
	"seven/graph"
	"strings"

	mapset "github.com/deckarep/golang-set/v3"
)

func main() {
	contents, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	index := graph.PointIndex{}

	lines := strings.Split(string(contents), "\n")
	for _, line := range lines {
		index.HandleLine(line)
	}

	// fmt.Println("Finding Shovel:")
	visited := mapset.NewSet[string]()
	// loc := index.GetLocation(index["SHOVEL"], visited)
	// if loc == nil {
	// 	fmt.Println("Failed")
	// } else {
	// 	fmt.Printf("Shovel location: %d,%d\n", loc.X, loc.Y)
	// }

	for name, point := range index {
		visited.Clear()
		loc := index.GetLocation(point, visited)
		if loc != nil {
			fmt.Printf("%s at %d,%d\n", name, loc.X, loc.Y)
		} else {
			fmt.Printf("%s at nil\n", name)
		}
	}

	visited.Clear()
	loc := index.GetLocation(index["X"], visited)
	if loc == nil {
		fmt.Println("Finding X failed")
	} else {
		fmt.Printf("X location: %d,%d\n", loc.X, loc.Y)
	}

	// // add backreference for any missed in forward pass
	// for _, line := range lines {
	// 	if strings.Contains(line, "from") && pointCloud[strings.Split(line, " ")[4]] == nil {
	// 		graph.NewBackreference(line, pointCloud)
	// 	}
	// }

	// // add backreference for any missed in forward pass
	// for name, point := range pointCloud {
	// 	if name == "X" {
	// 		loc := point.GetLocation(pointCloud)
	// 		fmt.Printf("X Location:      %d,%d\n", loc.X, loc.Y)
	// 		return
	// 	}
	// }
}
