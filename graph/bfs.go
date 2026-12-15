package graph

func Bfs(root int, graph *Graph) []int {

	ordering := []int{}
	queue := []int{root}
	visited := make(map[int]struct{}, 0)
	visited[root] = struct{}{}

	for len(queue) > 0 {

		curr := queue[0]
		queue = queue[1:]
		ordering = append(ordering, curr)

		for _, nbrData := range graph.Adj[curr] {

			_, isVisited := visited[nbrData]
			if isVisited == false {
				queue = append(queue, nbrData)
				visited[nbrData] = struct{}{}
			}

		}

	}

	return ordering

}
