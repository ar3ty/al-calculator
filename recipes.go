package main

type IngredientType int

const (
	Raw IngredientType = iota
	Processed
	Craftable
)

type Ingredient struct {
	ID       string
	Name     string
	Quantity int
	Type     IngredientType
}

type Recipe struct {
	ID          string
	Name        string
	Tier        int
	Crafter     string
	SellPrice   int
	Ingredients []Ingredient
}

func initRecipes() map[string]Recipe {
	r := map[string]Recipe{}
	r["circuit"] = Recipe{
		ID:        "circuit",
		Name:      "Circuit",
		Tier:      1,
		Crafter:   "MK1",
		SellPrice: 500,
		Ingredients: []Ingredient{
			{
				ID:       "copper_wire",
				Name:     "Copper Wire",
				Quantity: 1,
				Type:     Processed,
			},
			{
				ID:       "gold",
				Name:     "Gold",
				Quantity: 1,
				Type:     Raw,
			},
		},
	}
	r["battery"] = Recipe{
		ID:        "battery",
		Name:      "Battery",
		Tier:      1,
		Crafter:   "MK1",
		SellPrice: 350,
		Ingredients: []Ingredient{
			{
				ID:       "iron_gear",
				Name:     "IronGear",
				Quantity: 1,
				Type:     Processed,
			},
			{
				ID:       "iron",
				Name:     "Iron",
				Quantity: 1,
				Type:     Raw,
			},
		},
	}
	r["engine"] = Recipe{
		ID:        "engine",
		Name:      "Engine",
		Tier:      1,
		Crafter:   "MK1",
		SellPrice: 350,
		Ingredients: []Ingredient{
			{
				ID:       "iron_gear",
				Name:     "Iron Gear",
				Quantity: 1,
				Type:     Processed,
			},
			{
				ID:       "iron",
				Name:     "Iron",
				Quantity: 1,
				Type:     Raw,
			},
		},
	}
	return r
}
