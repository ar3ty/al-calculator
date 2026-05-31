package main

import (
	"context"
	"errors"
	"fmt"
)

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

func (a *App) expand(id ItemID, qty int, m map[int]map[ItemID]int) {
	item, ok := a.items[id]
	if !ok {
		return
	}

	for _, i := range item.Recipe {
		ing := a.items[i.ID]
		if m[ing.Tier] == nil {
			m[ing.Tier] = map[ItemID]int{}
		}
		m[ing.Tier][i.ID] += qty
		a.expand(i.ID, i.Quantity*qty, m)
	}
}

func (a *App) Calculate(id ItemID, qty int) (CalculationResult, error) {
	_, ok := a.items[id]
	if !ok {
		return CalculationResult{}, errors.New("unknown item")
	}

	m := map[int]map[ItemID]int{}

	a.expand(id, qty, m)

	return CalculationResult{
		Item:   Ingredient{ID: id, Quantity: qty},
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
