package main

import (
	"context"
	"errors"
	"fmt"
)

type GraphNode struct {
	ID       ItemID
	Name     string
	Machine  MachineType
	Quantity int
	X        int
	Y        int
}

type GraphEdge struct {
	From int
	To   int
}

type Graph struct {
	Nodes []GraphNode
	Edges []GraphEdge
}

// App struct
type App struct {
	ctx   context.Context
	items map[ItemID]Item
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{items: initItems()}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

type CalculationResult struct {
	Item   Ingredient
	Graph  *Graph
	ByTier map[int][]Ingredient
}

func toEntries(m map[int]map[ItemID]int) map[int][]Ingredient {
	r := map[int][]Ingredient{}
	for i, tier := range m {
		layer := make([]Ingredient, 0, len(tier))
		for id, qty := range tier {
			layer = append(layer, Ingredient{ID: id, Quantity: qty})
		}
		r[i] = layer
	}
	return r
}

func (a *App) buildTree(id ItemID, qty int, m map[int]map[ItemID]int) *TreeNode {
	item, ok := a.items[id]
	if !ok {
		return nil
	}

	node := &TreeNode{Item: item, Quantity: qty}
	for _, ing := range item.Recipe {
		ing_item := a.items[ing.ID]
		if m[ing_item.Tier] == nil {
			m[ing_item.Tier] = map[ItemID]int{}
		}
		m[ing_item.Tier][ing.ID] += qty * ing.Quantity
		child := a.buildTree(ing.ID, ing.Quantity*qty, m)
		if child != nil {
			node.Children = append(node.Children, child)
		}
	}
	return node
}

func (a *App) Calculate(id ItemID, qty int) (CalculationResult, error) {
	_, ok := a.items[id]
	if !ok {
		return CalculationResult{}, errors.New("unknown item")
	}

	m := map[int]map[ItemID]int{}
	tree := a.buildTree(id, qty, m)

	g := &Graph{}
	buildGraph(tree, -1, map[int]int{}, g)

	return CalculationResult{
		Item:   Ingredient{ID: id, Quantity: qty},
		Graph:  g,
		ByTier: toEntries(m),
	}, nil
}

func (a *App) GetItems() []Item {
	items := make([]Item, 0, len(a.items))
	for _, entry := range a.items {
		items = append(items, entry)
	}
	return items
}

func buildGraph(node *TreeNode, parentIdx int, counters map[int]int, g *Graph) {
	idx := len(g.Nodes)

	y := counters[node.Tier]
	counters[node.Tier]++

	g.Nodes = append(g.Nodes, GraphNode{
		ID:       node.ID,
		Name:     node.Name,
		Machine:  node.Machine,
		Quantity: node.Quantity,
		X:        node.Tier,
		Y:        y,
	})

	if parentIdx >= 0 {
		g.Edges = append(g.Edges, GraphEdge{
			From: idx,
			To:   parentIdx,
		})
	}

	for _, child := range node.Children {
		buildGraph(child, idx, counters, g)
	}
}
