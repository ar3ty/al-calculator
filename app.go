package main

import (
	"context"
	"errors"
	"fmt"
)

// App struct
type App struct {
	ctx   context.Context
	items map[string]Item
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

type ResourceEntry struct {
	ID       string
	Name     string
	Machine  MachineType
	Quantity int
}

type CalculationResult struct {
	Raw          []ResourceEntry
	Processed    []ResourceEntry
	Intermediate []ResourceEntry
}

func toEntries(m map[string]int) []ResourceEntry {
	entries := make([]ResourceEntry, 0, len(m))
	for id, qty := range m {
		entries = append(entries, ResourceEntry{ID: id, Quantity: qty})
	}
	return entries
}

func (a *App) expand(id string, qty int, raw, processed, intermediates map[string]int) {
	recipe, ok := a.items[id]
	if !ok {
		return
	}
	for _, i := range recipe.Ingredients {
		total := i.Quantity * qty
		switch i.Type {
		case Raw:
			raw[i.ID] += total
		case Processed:
			processed[i.ID] += total
		case Craftable:
			intermediates[i.ID] += total
			a.expand(i.ID, total, raw, processed, intermediates)
		}
	}
}

func (a *App) Calculate(id string, qty int) (CalculationResult, error) {
	raw := map[string]int{}
	processed := map[string]int{}
	intermediates := map[string]int{}

	_, ok := a.items[id]
	if !ok {
		return CalculationResult{}, errors.New("unknown item")
	}

	a.expand(id, qty, raw, processed, intermediates)

	return CalculationResult{
		Raw:          toEntries(raw),
		Processed:    toEntries(processed),
		Intermediate: toEntries(intermediates),
	}, nil
}

func (a *App) GetItems() []Item {
	items := make([]Item, 0, len(a.items))
	for _, entry := range a.items {
		items = append(items, entry)
	}
	return items
}
