package main

import (
	"data-structures-algorithms-golang/dynamicProgramming"
	"fmt"
)

/*
	using this file as a playground
*/

func main() {

	//g := graph.NewGraph(5)
	//
	//g.AddNode(0, 1)
	//g.AddNode(0, 2)
	//g.AddNode(1, 2)
	//g.AddNode(2, 3)
	//g.AddNode(2, 4)
	//
	//fmt.Println(graph.Bfs(0, g))
	//dfsOrdering := []int{}
	//graph.Dfs(0, g.Adj,  make(map[int]struct{}, 0), &dfsOrdering)
	//fmt.Println(dfsOrdering)
	//

	//vi := make(map[])

	fmt.Println(dynamicProgramming.MinCoins([]int{25, 10, 5}, 30))
	fmt.Println(dynamicProgramming.MinCoins([]int{9, 6, 5, 1}, 19))
	fmt.Println(dynamicProgramming.MinCoins([]int{5, 1}, 0))
	fmt.Println(dynamicProgramming.MinCoins([]int{4, 6, 2}, 5))

}
