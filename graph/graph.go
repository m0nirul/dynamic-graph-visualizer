package graph

	import (
		"sync"
	)

	// Node represents a node in the graph.
	type Node struct {
		ID    int
		Data  interface{}
		Edges []*Edge
	}

	// Edge represents an edge in the graph.
	type Edge struct {
		From *Node
		To   *Node
		Weight int
	}

	// Graph represents the graph structure.
	type Graph struct {
		Nodes []*Node
		mu    sync.Mutex
	}

	// AddNode adds a node to the graph.
	func (g *Graph) AddNode(node *Node) {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.Nodes = append(g.Nodes, node)
	}

	// AddEdge adds an edge to the graph.
	func (g *Graph) AddEdge(from, to *Node, weight int) {
		g.mu.Lock()
		defer g.mu.Unlock()
		edge := &Edge{From: from, To: to, Weight: weight}
		from.Edges = append(from.Edges, edge)
		to.Edges = append(to.Edges, edge)
	}