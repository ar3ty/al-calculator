package main

import (
	"context"
	"errors"
	"fmt"
)

// App struct
type App struct {
	ctx     context.Context
	recipes map[string]Recipe
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{recipes: initRecipes()}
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
	recipe, ok := a.recipes[id]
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

	_, ok := a.recipes[id]
	if !ok {
		return CalculationResult{}, errors.New("unknown recipe")
	}

	a.expand(id, qty, raw, processed, intermediates)

	return CalculationResult{
		Raw:          toEntries(raw),
		Processed:    toEntries(processed),
		Intermediate: toEntries(intermediates),
	}, nil
}

func (a *App) GetRecipes() []Recipe {
	recipes := make([]Recipe, 0, len(a.recipes))
	for _, entry := range a.recipes {
		recipes = append(recipes, entry)
	}
	return recipes
}
