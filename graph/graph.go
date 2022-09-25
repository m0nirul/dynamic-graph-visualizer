package graph

import (
	"image/color"
	"github.com/fogleman/ego/ego"
)

// Graph represents a graph structure with nodes and edges.
//
// It is responsible for managing nodes and edges, and providing methods to manipulate them.
// It is also responsible for rendering the graph.
//
// It is a part of the dynamic-graph-visualizer project.
//
// It is used by the main package to create and manipulate the graph.
//
// It is used by the graph package to render the graph.
//
// It is a part of the graph package.
//
// It is a part of the dynamic-graph-visualizer project.

// Node represents a node in the graph.
//
// It is responsible for storing the node's data and providing methods to manipulate it.
// It is also responsible for rendering the node.
//
// It is a part of the dynamic-graph-visualizer project.
//
// It is used by the graph package to create and manipulate nodes.
//
// It is a part of the graph package.
//
// It is a part of the dynamic-graph-visualizer project.

// Edge represents an edge in the graph.
//
// It is responsible for storing the edge's data and providing methods to manipulate it.
// It is also responsible for rendering the edge.
//
// It is a part of the dynamic-graph-visualizer project.
//
// It is used by the graph package to create and manipulate edges.
//
// It is a part of the graph package.
//
// It is a part of the dynamic-graph-visualizer project.

// Graph struct
//
// Contains a slice of Nodes and a slice of Edges.
// Also contains a boolean flag to indicate if the graph is in interactive mode.
//
// It is a part of the dynamic-graph-visualizer project.
//
// It is used by the main package to create and manipulate the graph.
//
// It is used by the graph package to render the graph.
//
// It is a part of the graph package.
//
// It is a part of the dynamic-graph-visualizer project.
type Graph struct {
	Nodes      []Node
	Edges      []Edge
	Interactive bool
}

// Node struct
//
// Contains an ID, a position, and a color.
//
// It is a part of the dynamic-graph-visualizer project.
//
// It is used by the graph package to create and manipulate nodes.
//
// It is a part of the graph package.
//
// It is a part of the dynamic-graph-visualizer project.
type Node struct {
	ID       int
	Position ego.Point
	Color    color.Color
}

// Edge struct
//
// Contains two nodes and a color.
//
// It is a part of the dynamic-graph-visualizer project.
//
// It is used by the graph package to create and manipulate edges.
//
// It is a part of the graph package.
//
// It is a part of the dynamic-graph-visualizer project.
type Edge struct {
	From, To   Node
	Color    color.Color
}

// Render renders the graph.
//
// It is responsible for rendering the nodes and edges of the graph.
// It is also responsible for handling interactive mode.
//
// It is a part of the dynamic-graph-visualizer project.
//
// It is used by the main package to render the graph.
//
// It is a part of the graph package.
//
// It is a part of the dynamic-graph-visualizer project.
func (g *Graph) Render() {
	for _, node := range g.Nodes {
		ego.Stroke(node.Position, 5, node.Color, 1)
	}
	for _, edge := range g.Edges {
		if g.Interactive {
			// Correct rendering for interactive mode
			ego.Line(edge.From.Position, edge.To.Position, edge.Color, 2)
		} else {
			ego.Line(edge.From.Position, edge.To.Position, edge.Color, 1)
		}
	}
}