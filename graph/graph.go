package graph

import (
    "fmt"
    "io"
)

// Graph represents the graph structure
 type Graph struct {
    nodes map[string]bool
    edges map[string]map[string]bool
}

// NewGraph creates a new graph
func NewGraph() *Graph {
    return &Graph{
        nodes: make(map[string]bool),
        edges: make(map[string]map[string]bool),
    }
}

// AddNode adds a node to the graph
func (g *Graph) AddNode(name string) {
    g.nodes[name] = true
    g.edges[name] = make(map[string]bool)
}

// AddEdge adds an edge between two nodes
func (g *Graph) AddEdge(from, to string) {
    g.edges[from][to] = true
}

// Render renders the graph to the provided writer
func (g *Graph) Render(w io.Writer) error {
    fmt.Fprintln(w, "Graph Nodes:")
    for node := range g.nodes {
        fmt.Fprintf(w, " - %s\n", node)
    }
    fmt.Fprintln(w, "\nGraph Edges:")
    for from, edges := range g.edges {
        for to := range edges {
            fmt.Fprintf(w, " - %s -> %s\n", from, to)
        }
    }
    return nil
}