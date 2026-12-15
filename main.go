package main

import (
	"data-structures-algorithms-golang/graph"
	"fmt"
)

/*
	using this file as a playground
*/

func main() {

	g := graph.NewGraph(5)

	g.AddNode(0, 1)
	g.AddNode(0, 2)
	g.AddNode(1, 2)
	g.AddNode(2, 3)
	g.AddNode(2, 4)

	fmt.Println(graph.Bfs(0, g))


}

