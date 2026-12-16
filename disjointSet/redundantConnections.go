package disjointSet

func findRedundantConnection(edges [][]int) []int {

	disjointSet := NewDisjointSet(len(edges) + 1)

	for i := range len(edges) {
		u, v := edges[i][0], edges[i][1]

		parent1 := disjointSet.findParent(u)
		parent2 := disjointSet.findParent(v)

		if parent1 == parent2 {
			return edges[i]
		}

		disjointSet.Union(parent1, parent2)
	}

	return []int{}

}
