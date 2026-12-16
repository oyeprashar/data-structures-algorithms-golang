package graph

// connected and undirected with value of node being unique
type Node struct {
	Val       int
	Neighbors []*Node
}

// either return the stored cloned node or create one, add to key and return this
func getClonedNode(currNode *Node, clonedNodesDict map[int]*Node) *Node {

	var clonedNode *Node

	if _, exists := clonedNodesDict[currNode.Val]; exists {
		clonedNode = clonedNodesDict[currNode.Val]
	} else {
		clonedNode = &Node{Val: currNode.Val}
		clonedNodesDict[currNode.Val] = clonedNode
	}

	return clonedNode

}

func cloneGraphHelper(currNode *Node, clonedNodesDict map[int]*Node, visited map[int]struct{}) *Node {

	visited[currNode.Val] = struct{}{}
	clonedCurrNode := getClonedNode(currNode, clonedNodesDict)
	clonedNbrs := []*Node{}

	for _, nbr := range currNode.Neighbors {

		clonedNbr := getClonedNode(nbr, clonedNodesDict)
		clonedNbrs = append(clonedNbrs, clonedNbr)

		// here we need to pass the original nbr instance so that we can access its nbrs too!
		if _, isVisited := visited[nbr.Val]; !isVisited {
			cloneGraphHelper(nbr, clonedNodesDict, visited)
		}
	}

	clonedCurrNode.Neighbors = clonedNbrs
	return clonedCurrNode

}

func cloneGraph(node *Node) *Node {

	if node == nil {
		return nil
	}

	visited := make(map[int]struct{})
	clonedNodesDict := make(map[int]*Node)
	return cloneGraphHelper(node, clonedNodesDict, visited)
}
