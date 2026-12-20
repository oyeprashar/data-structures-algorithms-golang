package graph

func cycleCheckDirected(currNode int, adj [][]int, visited map[int]struct{}, currPath map[int]struct{}) bool {

	visited[currNode] = struct{}{}
	currPath[currNode] = struct{}{}

	for _, nbr := range adj[currNode] {

		if _, isVisited := visited[nbr]; !isVisited {

			if cycleCheckDirected(nbr, adj, visited, currPath) {
				return true
			}

		} else {
			if _, isCurrentPath := currPath[nbr]; isCurrentPath {
				return true
			}
		}

	}

	delete(currPath, currNode)
	return false

}

func canFinish(numCourses int, prerequisites [][]int) bool {

	visited := make(map[int]struct{}, numCourses)
	currPath := make(map[int]struct{}, numCourses)

	adj := make([][]int, numCourses)

	for _, edge := range prerequisites {
		a := edge[0]
		b := edge[1]
		adj[b] = append(adj[b], a)

	}

	for currNode := range numCourses {
		if _, isVisited := visited[currNode]; !isVisited {
			if cycleCheckDirected(currNode, adj, visited, currPath) {
				return false
			}
		}
	}

	return true

}
