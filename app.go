package main

import (
	"context"
	"errors"
	"fmt"
)

type GraphNode struct {
	ID        ItemID
	Name      string
	Machine   MachineType
	Quantity  int
	SellPrice int
	X         int
	Y         float64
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

func (a *App) Calculate(id ItemID, qty int) (CalculationResult, error) {
	_, ok := a.items[id]
	if !ok {
		return CalculationResult{}, errors.New("unknown item")
	}

	m := map[int]map[ItemID]int{}
	g := &Graph{}

	a.buildGraph(id, qty, -1, m, g)
	layoutGraph(0, 0, g)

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

func (a *App) buildGraph(
	id ItemID,
	qty int,
	parentIdx int,
	m map[int]map[ItemID]int,
	g *Graph,
) {
	item, ok := a.items[id]
	if !ok {
		return
	}

	idx := len(g.Nodes)

	g.Nodes = append(g.Nodes, GraphNode{
		ID:        item.ID,
		Name:      item.Name,
		Machine:   item.Machine,
		Quantity:  qty,
		SellPrice: item.SellPrice,
		X:         item.Tier,
	})

	if parentIdx >= 0 {
		g.Edges = append(g.Edges, GraphEdge{
			From: idx,
			To:   parentIdx,
		})
	}

	for _, ing := range item.Recipe {
		ing_item := a.items[ing.ID]
		if m[ing_item.Tier] == nil {
			m[ing_item.Tier] = map[ItemID]int{}
		}
		m[ing_item.Tier][ing.ID] += qty * ing.Quantity
		a.buildGraph(ing.ID, ing.Quantity*qty, idx, m, g)
	}
}

func getChildren(nodeIdx int, g *Graph) []int {
	children := []int{}
	for _, edge := range g.Edges {
		if edge.To == nodeIdx {
			children = append(children, edge.From)
		}
	}
	return children
}

func countLeaves(nodeIdx int, g *Graph) int {
	children := getChildren(nodeIdx, g)
	if len(children) == 0 {
		return 1
	}
	total := 0
	for _, childIdx := range children {
		total += countLeaves(childIdx, g)
	}
	return total
}

func layoutGraph(nodeIdx int, offset float64, g *Graph) {
	children := getChildren(nodeIdx, g)

	if len(children) == 0 {
		g.Nodes[nodeIdx].Y = offset
		return
	}

	current := offset
	for _, childIdx := range children {
		leaves := float64(countLeaves(childIdx, g))
		layoutGraph(childIdx, current, g)
		current += leaves
	}

	first := g.Nodes[children[0]].Y
	last := g.Nodes[children[len(children)-1]].Y
	g.Nodes[nodeIdx].Y = (first + last) / 2
}
