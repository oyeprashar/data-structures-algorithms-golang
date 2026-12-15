package graph

type Graph struct {
	NumberOfNodes int
	Adj           map[int][]int
}

func NewGraph(size int) *Graph {
	return &Graph{NumberOfNodes: size, Adj: make(map[int][]int)}

}

func (g *Graph) AddNode(u, v int) {
	g.Adj[u] = append(g.Adj[u], v)
	g.Adj[v] = append(g.Adj[v], u)
}
