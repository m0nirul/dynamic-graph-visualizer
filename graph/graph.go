package graph

import (
    "sync"
)

// Node represents a node in the graph
 type Node struct {
    ID   int
    Data interface{}
}

// Edge represents an edge in the graph
 type Edge struct {
    From int
    To   int
    Weight int
}

// Graph represents the graph structure
 type Graph struct {
    nodes  map[int]Node
    edges  map[int][]Edge
    mutex  sync.RWMutex
}

// NewGraph creates a new graph
 func NewGraph() *Graph {
    return &Graph{
        nodes: make(map[int]Node),
        edges: make(map[int][]Edge),
    }
}

// AddNode adds a node to the graph
 func (g *Graph) AddNode(id int, data interface{}) {
    g.mutex.Lock()
    defer g.mutex.Unlock()
    g.nodes[id] = Node{ID: id, Data: data}
}

// AddEdge adds an edge to the graph
 func (g *Graph) AddEdge(from, to, weight int) {
    g.mutex.Lock()
    defer g.mutex.Unlock()
    g.edges[from] = append(g.edges[from], Edge{From: from, To: to, Weight: weight})
}

// GetNodes returns all nodes in the graph
 func (g *Graph) GetNodes() map[int]Node {
    g.mutex.RLock()
    defer g.mutex.RUnlock()
    return g.nodes
}

// GetEdges returns all edges in the graph
 func (g *Graph) GetEdges() map[int][]Edge {
    g.mutex.RLock()
    defer g.mutex.RUnlock()
    return g.edges
}