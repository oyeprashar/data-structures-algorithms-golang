package graph

func isGraphCyclicHelper(currNode int, visited map[int]struct{}, currPath map[int]struct{}, adj [][]int) bool {

	visited[currNode] = struct{}{}
	currPath[currNode] = struct{}{}

	for _, nbr := range adj[currNode] {

		if _, isVisited := visited[nbr]; !isVisited {

			if isGraphCyclicHelper(nbr, visited, currPath, adj) {
				return true
			}

		} else {
			if _, isInCurrentPath := currPath[nbr]; isInCurrentPath {
				return true
			}

		}

	}

	delete(currPath, currNode)
	return false

}

func isGraphCyclic(n int, adj [][]int) bool {

	visited := make(map[int]struct{})
	currPath := make(map[int]struct{})

	for i := range n {
		if _, isVisited := visited[i]; !isVisited {
			if isGraphCyclicHelper(i, visited, currPath, adj) {
				return true
			}

		}
	}
	return false
}
