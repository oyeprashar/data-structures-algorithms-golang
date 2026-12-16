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

	fmt.Println(dynamicProgramming.Knapsack01(4, []int{1, 2, 3}, []int{4, 5, 1}))
	fmt.Println(dynamicProgramming.Knapsack01(3, []int{1, 2, 3}, []int{4, 5, 6}))
	fmt.Println(dynamicProgramming.Knapsack01(5, []int{10, 40, 30, 50}, []int{5, 4, 2, 3}))

}
