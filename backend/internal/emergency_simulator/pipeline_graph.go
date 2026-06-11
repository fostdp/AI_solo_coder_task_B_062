package emergency_simulator

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type GraphNode struct {
	ID       int
	NodeType string
	Metadata map[string]float64
}

type GraphEdge struct {
	FromID   int
	ToID     int
	EdgeType string
	Weight   float64
}

type PipelineGraph struct {
	nodes map[int]*GraphNode
	edges []GraphEdge
	adj   map[int][]int
}

func NewPipelineGraph() *PipelineGraph {
	return &PipelineGraph{
		nodes: make(map[int]*GraphNode),
		edges: []GraphEdge{},
		adj:   make(map[int][]int),
	}
}

func (g *PipelineGraph) AddNode(id int, nodeType string, metadata map[string]float64) {
	g.nodes[id] = &GraphNode{
		ID:       id,
		NodeType: nodeType,
		Metadata: metadata,
	}
}

func (g *PipelineGraph) AddEdge(fromID, toID int, edgeType string, weight float64) {
	g.edges = append(g.edges, GraphEdge{
		FromID:   fromID,
		ToID:     toID,
		EdgeType: edgeType,
		Weight:   weight,
	})
	g.adj[fromID] = append(g.adj[fromID], toID)
}

func (g *PipelineGraph) GetNeighbors(nodeID int) []int {
	return g.adj[nodeID]
}

func (g *PipelineGraph) GetNode(id int) *GraphNode {
	return g.nodes[id]
}

func (g *PipelineGraph) TopologicalSort() ([]int, error) {
	inDegree := make(map[int]int)
	for id := range g.nodes {
		inDegree[id] = 0
	}
	for _, edge := range g.edges {
		inDegree[edge.ToID]++
	}

	var queue []int
	for id := range g.nodes {
		if inDegree[id] == 0 {
			queue = append(queue, id)
		}
	}

	var sorted []int
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		sorted = append(sorted, node)
		for _, neighbor := range g.adj[node] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	if len(sorted) != len(g.nodes) {
		return nil, fmt.Errorf("cycle detected in pipeline graph: only %d of %d nodes sorted", len(sorted), len(g.nodes))
	}

	return sorted, nil
}

func (g *PipelineGraph) FindReachableNodes(startID int) []int {
	visited := make(map[int]bool)
	var result []int
	queue := []int{startID}
	visited[startID] = true

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		result = append(result, node)
		for _, neighbor := range g.adj[node] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	return result
}

func (g *PipelineGraph) DetectCycle() bool {
	_, err := g.TopologicalSort()
	return err != nil
}

func (g *PipelineGraph) LoadFromDB(ctx context.Context, pool *pgxpool.Pool) error {
	nodeRows, err := pool.Query(ctx, "SELECT node_type, node_id, metadata_json FROM pipeline_graph_nodes")
	if err != nil {
		return fmt.Errorf("query pipeline_graph_nodes: %w", err)
	}
	for nodeRows.Next() {
		var nodeType string
		var nodeID int
		var metadataJSON []byte
		if err := nodeRows.Scan(&nodeType, &nodeID, &metadataJSON); err != nil {
			nodeRows.Close()
			return fmt.Errorf("scan pipeline_graph_node: %w", err)
		}
		var metadata map[string]float64
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &metadata); err != nil {
				nodeRows.Close()
				return fmt.Errorf("unmarshal metadata_json for node %d: %w", nodeID, err)
			}
		}
		g.AddNode(nodeID, nodeType, metadata)
	}
	nodeRows.Close()

	edgeRows, err := pool.Query(ctx, "SELECT from_node_type, from_node_id, to_node_type, to_node_id, edge_type, weight FROM pipeline_graph_edges")
	if err != nil {
		return fmt.Errorf("query pipeline_graph_edges: %w", err)
	}
	for edgeRows.Next() {
		var fromNodeType, toNodeType, edgeType string
		var fromNodeID, toNodeID int
		var weight float64
		if err := edgeRows.Scan(&fromNodeType, &fromNodeID, &toNodeType, &toNodeID, &edgeType, &weight); err != nil {
			edgeRows.Close()
			return fmt.Errorf("scan pipeline_graph_edge: %w", err)
		}
		g.AddEdge(fromNodeID, toNodeID, edgeType, weight)
	}
	edgeRows.Close()

	return nil
}
