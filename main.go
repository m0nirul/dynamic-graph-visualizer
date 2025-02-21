package main

import (
    "dynamic-graph-visualizer/graph"
    "fmt"
    "log"
    "net/http"
)

func main() {
    // Initialize the graph
    g := graph.NewGraph()
    
    // Add some nodes and edges
    g.AddNode("Node1")
    g.AddNode("Node2")
    g.AddEdge("Node1", "Node2")
    
    // Start the HTTP server
    http.HandleFunc("/graph", func(w http.ResponseWriter, r *http.Request) {
        if err := g.Render(w); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            log.Printf("Error rendering graph: %v", err)
        }
    })
    
    fmt.Println("Starting server on :8080")
    if err := http.ListenAndServe(":8080", nil); err != nil {
        log.Fatalf("Could not start server: %v", err)
    }
}