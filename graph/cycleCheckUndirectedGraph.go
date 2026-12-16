package graph

func detectCycleUndirected2(currNode int, adj [][]int, visited map[int]struct{}, parent []int) bool {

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
