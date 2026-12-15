package graph

func Dfs(root int, adj map[int][]int, visited map[int]struct{}, ordering *[]int) {

	visited[root] = struct{}{}
	*ordering = append(*ordering, root)

	for _, nbr := range adj[root] {

		_, isVisited := visited[nbr]

		if isVisited == false {
			Dfs(nbr, adj, visited, ordering)
		}
	}

}
