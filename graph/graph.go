package graph

import (
    "image/color"
    "github.com/fogleman/primitive"
)

// Graph represents a graph with nodes and edges
 type Graph struct {
    Nodes []Node
    Edges []Edge
 }

// Node represents a node in the graph
 type Node struct {
    ID    int
    X, Y float64
    Color color.Color
 }

// Edge represents an edge in the graph
 type Edge struct {
    From, To int
    Color color.Color
 }

// Render draws the graph
 func (g *Graph) Render() {
    for _, node := range g.Nodes {
        primitive.FilledCircle(500, 500, float64(node.X), float64(node.Y), 10, node.Color)
    }
    for _, edge := range g.Edges {
        from := g.Nodes[edge.From]
        to := g.Nodes[edge.To]
        primitive.Line(500, 500, from.X, from.Y, to.X, to.Y, edge.Color)
    }
 }
