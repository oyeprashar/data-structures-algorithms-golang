package graph

type Graph struct {
	NumberOfNodes int
	adj           map[int][]int
}

func NewGraph(size int) *Graph {
	return &Graph{NumberOfNodes: size, adj: make(map[int][]int)}

}

func (g *Graph) AddNode(u, v int) {
	g.adj[u] = append(g.adj[u], v)
	g.adj[v] = append(g.adj[v], u)
}
