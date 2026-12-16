package disjointSet

type DisjointSet struct {
	size   int
	parent []int
	rank   []int
}

func NewDisjointSet(size int) *DisjointSet {

	parent := make([]int, size)
	rank := make([]int, size)

	for i := range size {
		parent[i] = -1
		rank[i] = 1
	}

	return &DisjointSet{
		size:   size,
		parent: parent,
		rank:   rank,
	}
}

func (d *DisjointSet) findParent(element int) int {

	if d.parent[element] == -1 {
		return element
	}

	d.parent[element] = d.findParent(d.parent[element])
	return d.parent[element]
}

func (d *DisjointSet) Union(element1, element2 int) {

	parent1 := d.findParent(element1)
	parent2 := d.findParent(element2)

	if parent1 == parent2 {
		return
	}

	rank1 := d.rank[parent1]
	rank2 := d.rank[parent2]

	if rank1 > rank2 {
		d.parent[parent2] = parent1
		d.rank[parent1] += d.rank[parent2]

	} else {
		d.parent[parent1] = parent2
		d.rank[parent2] += d.rank[parent1]
	}

}
