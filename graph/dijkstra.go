package graph

import "math"

func getMinUnvisitedNode(n int, visited map[int]struct{}, distances []int) int {

	minDistance := math.MaxInt
	minNode := -1

	for i := range n {
		if _, isVisited := visited[i]; !isVisited && distances[i] < minDistance {
			minDistance = distances[i]
			minNode = i
		}

	}

	return minNode

}

func dijkstra(n int, adj [][][2]int, distances []int, visited map[int]struct{}) []int {

	// for v number of times
	for range n {

		// pick the smallest unvisited node
		minNode := getMinUnvisitedNode(n, visited, distances)

		if minNode == -1 {
			return distances
		}

		visited[minNode] = struct{}{}

		// expand nbrs
		for _, edge := range adj[minNode] {

			nbr := edge[0]
			edgeCost := edge[1]
			if _, isVisited := visited[nbr]; !isVisited {
				distances[nbr] = min(distances[nbr], distances[minNode]+edgeCost)

			}
		}

	}

	return distances

}

func getDijkstraFromSrc(src int, adj [][][2]int, n int) []int {

	distances := make([]int, n)
	for i := range n {
		distances[i] = math.MaxInt
	}

	distances[src] = 0
	visited := make(map[int]struct{})

	return dijkstra(n, adj, distances, visited)

}
