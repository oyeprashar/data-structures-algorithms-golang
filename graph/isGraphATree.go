package graph

/*
   Properties of a valid tree :
       - No loops
       - No disconnected components
*/

func detectCycleUndirected(currNode int, adj [][]int, visited map[int]struct{}, parent []int) bool {

	visited[currNode] = struct{}{}

	for _, nbr := range adj[currNode] {

		if _, isVisited := visited[nbr]; !isVisited {

			parent[nbr] = currNode
			if detectCycleUndirected(nbr, adj, visited, parent) {
				return true
			}

		} else {

			// this means we came from nbr to currnode and again going to nbr and saying
			// it is visited. If that is not the case, return true if it is visited still
			if parent[currNode] != nbr {
				return true
			}
		}

	}

	return false

}

func dfs2(currNode int, visited map[int]struct{}, adj [][]int) {

	visited[currNode] = struct{}{}

	for _, nbr := range adj[currNode] {

		if _, isVisited := visited[nbr]; !isVisited {
			dfs2(nbr, visited, adj)
		}
	}
}

func validTree(n int, edges [][]int) bool {

	// generate adj
	adj := make([][]int, n)

	for _, edge := range edges {
		u, v := edge[0], edge[1]
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	cycleVisitedSet := make(map[int]struct{})
	parent := make([]int, n)

	for i := range n {
		parent[i] = -1
	}

	if detectCycleUndirected(0, adj, cycleVisitedSet, parent) {
		return false
	}

	componentCount := 0
	visited := make(map[int]struct{})

	for i := range n {
		if _, isVisited := visited[i]; !isVisited {
			componentCount++
			dfs2(i, visited, adj)

		}

		if componentCount > 1 {
			return false
		}

	}

	return true

}
