package disjointSet

type DisJointSet struct {
	size   int
	rank   []int
	parent []int
}

// TC : logn
func (d DisJointSet) findParent(element int) int {

	if d.parent[element] == -1 {
		return element
	}

	d.parent[element] = d.findParent(d.parent[element])
	return d.parent[element]

}

// TC : logn
func (d *DisJointSet) Union(element1, element2 int) {

	parent1 := d.findParent(element1)
	parent2 := d.findParent(element2)

	if parent1 == parent2 {
		return
	}

	rank1 := d.rank[parent1]
	rank2 := d.rank[parent2]

	// jisska rank bada who baap
	if rank1 > rank2 {
		d.parent[parent2] = parent1
		d.rank[parent1] += d.rank[parent2]

	} else {
		d.parent[parent1] = parent2
		d.rank[parent2] += d.rank[parent1]
	}

}
