package main

type MachineType int

const (
	Starter MachineType = iota
	WireMaker
	GearCutter
	HydraulicPress
	Furnace
	CableMaker
	Refinery
	CrafterMK1
	CrafterMK2
	CrafterMK3
	RadioactiveStarter
	RadioactiveCrafterMK1
	RadioactiveCrafterMK2
)

type Item struct {
	ID        string
	Name      string
	Machine   MachineType
	SellPrice int
	Tier      int
	Recipe    []Ingredient
}

type Ingredient struct {
	ID       string
	Quantity int
}

func initItems() map[string]Item {
	r := map[string]Item{}

	r["aluminium"] = Item{
		ID:        "aluminium",
		Name:      "Aluminium",
		Machine:   Starter,
		SellPrice: 80,
	}
	r["copper"] = Item{
		ID:        "copper",
		Name:      "Copper",
		Machine:   Starter,
		SellPrice: 80,
	}
	r["diamond"] = Item{
		ID:        "diamond",
		Name:      "Diamond",
		Machine:   Starter,
		SellPrice: 80,
	}
	r["gold"] = Item{
		ID:        "gold",
		Name:      "Gold",
		Machine:   Starter,
		SellPrice: 80,
	}
	r["iron"] = Item{
		ID:        "iron",
		Name:      "Iron",
		Machine:   Starter,
		SellPrice: 80,
	}
	r["plutonium"] = Item{
		ID:        "plutonium",
		Name:      "Plutonium",
		Machine:   RadioactiveStarter,
		SellPrice: 4_000,
	}
	r["uranium"] = Item{
		ID:        "uranium",
		Name:      "Uranium",
		Machine:   RadioactiveStarter,
		SellPrice: 4_000,
	}

	r["aluminium_wire"] = Item{
		ID:        "aluminium_wire",
		Name:      "Aluminium Wire",
		Machine:   WireMaker,
		SellPrice: 150,
		Recipe:    []Ingredient{{ID: "aluminium", Quantity: 1}},
	}
	r["copper_wire"] = Item{
		ID:        "copper_wire",
		Name:      "Copper Wire",
		Machine:   WireMaker,
		SellPrice: 150,
		Recipe:    []Ingredient{{ID: "copper", Quantity: 1}},
	}
	r["diamond_wire"] = Item{
		ID:        "diamond_wire",
		Name:      "Diamond Wire",
		Machine:   WireMaker,
		SellPrice: 150,
		Recipe:    []Ingredient{{ID: "diamond", Quantity: 1}},
	}
	r["gold_wire"] = Item{
		ID:        "gold_wire",
		Name:      "Gold Wire",
		Machine:   WireMaker,
		SellPrice: 150,
		Recipe:    []Ingredient{{ID: "gold", Quantity: 1}},
	}
	r["iron_wire"] = Item{
		ID:        "iron_wire",
		Name:      "Iron Wire",
		Machine:   WireMaker,
		SellPrice: 150,
		Recipe:    []Ingredient{{ID: "iron", Quantity: 1}},
	}
	r["plutonium_wire"] = Item{
		ID:        "plutonium_wire",
		Name:      "Plutonium Wire",
		Machine:   WireMaker,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: "plutonium", Quantity: 1}},
	}
	r["uranium_wire"] = Item{
		ID:        "uranium_wire",
		Name:      "Uranium Wire",
		Machine:   WireMaker,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: "uranium", Quantity: 1}},
	}

	r["aluminium_gear"] = Item{
		ID:        "aluminium_gear",
		Name:      "Aluminium Gear",
		Machine:   GearCutter,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: "aluminium", Quantity: 1}},
	}
	r["copper_gear"] = Item{
		ID:        "copper_gear",
		Name:      "Copper Gear",
		Machine:   GearCutter,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: "copper", Quantity: 1}},
	}
	r["diamond_gear"] = Item{
		ID:        "diamond_gear",
		Name:      "Diamond Gear",
		Machine:   GearCutter,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: "diamond", Quantity: 1}},
	}
	r["gold_gear"] = Item{
		ID:        "gold_gear",
		Name:      "Gold Gear",
		Machine:   GearCutter,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: "gold", Quantity: 1}},
	}
	r["iron_gear"] = Item{
		ID:        "iron_gear",
		Name:      "Iron Gear",
		Machine:   GearCutter,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: "iron", Quantity: 1}},
	}

	r["aluminium_liquid"] = Item{
		ID:        "aluminium_liquid",
		Name:      "Aluminium Liquid",
		Machine:   Furnace,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: "aluminium", Quantity: 1}},
	}
	r["copper_liquid"] = Item{
		ID:        "copper_liquid",
		Name:      "Copper Liquid",
		Machine:   Furnace,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: "copper", Quantity: 1}},
	}
	r["diamond_liquid"] = Item{
		ID:        "diamond_liquid",
		Name:      "Diamond Liquid",
		Machine:   Furnace,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: "diamond", Quantity: 1}},
	}
	r["gold_liquid"] = Item{
		ID:        "gold_liquid",
		Name:      "Gold Liquid",
		Machine:   Furnace,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: "gold", Quantity: 1}},
	}
	r["iron_liquid"] = Item{
		ID:        "iron_liquid",
		Name:      "Iron Liquid",
		Machine:   Furnace,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: "iron", Quantity: 1}},
	}

	r["aluminium_plate"] = Item{
		ID:        "aluminium_plate",
		Name:      "Aluminium Plate",
		Machine:   HydraulicPress,
		SellPrice: 350,
		Recipe:    []Ingredient{{ID: "aluminium", Quantity: 1}},
	}
	r["copper_plate"] = Item{
		ID:        "copper_plate",
		Name:      "Copper Plate",
		Machine:   HydraulicPress,
		SellPrice: 350,
		Recipe:    []Ingredient{{ID: "copper", Quantity: 1}},
	}
	r["diamond_plate"] = Item{
		ID:        "diamond_plate",
		Name:      "Diamond Plate",
		Machine:   HydraulicPress,
		SellPrice: 350,
		Recipe:    []Ingredient{{ID: "diamond", Quantity: 1}},
	}
	r["gold_plate"] = Item{
		ID:        "gold_plate",
		Name:      "Gold Plate",
		Machine:   HydraulicPress,
		SellPrice: 350,
		Recipe:    []Ingredient{{ID: "gold", Quantity: 1}},
	}
	r["iron_plate"] = Item{
		ID:        "iron_plate",
		Name:      "Iron Plate",
		Machine:   HydraulicPress,
		SellPrice: 350,
		Recipe:    []Ingredient{{ID: "iron", Quantity: 1}},
	}

	r["aluminium_cable"] = Item{
		ID:        "aluminium_cable",
		Name:      "Aluminium Cable",
		Machine:   CableMaker,
		SellPrice: 600,
		Recipe:    []Ingredient{{ID: "aluminium_wire", Quantity: 3}},
	}
	r["copper_cable"] = Item{
		ID:        "copper_cable",
		Name:      "Copper Cable",
		Machine:   CableMaker,
		SellPrice: 600,
		Recipe:    []Ingredient{{ID: "copper_wire", Quantity: 3}},
	}
	r["diamond_cable"] = Item{
		ID:        "diamond_cable",
		Name:      "Diamond Cable",
		Machine:   CableMaker,
		SellPrice: 600,
		Recipe:    []Ingredient{{ID: "diamond_wire", Quantity: 3}},
	}
	r["gold_cable"] = Item{
		ID:        "gold_cable",
		Name:      "Gold Cable",
		Machine:   CableMaker,
		SellPrice: 600,
		Recipe:    []Ingredient{{ID: "gold_wire", Quantity: 3}},
	}
	r["iron_cable"] = Item{
		ID:        "iron_cable",
		Name:      "Iron Cable",
		Machine:   CableMaker,
		SellPrice: 600,
		Recipe:    []Ingredient{{ID: "iron_wire", Quantity: 3}},
	}
	r["plutonium_cable"] = Item{
		ID:        "plutonium_cable",
		Name:      "Plutonium Cable",
		Machine:   CableMaker,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: "plutonium_wire", Quantity: 3}},
	}
	r["uranium_cable"] = Item{
		ID:        "uranium_cable",
		Name:      "Uranium Cable",
		Machine:   CableMaker,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: "uranium_wire", Quantity: 3}},
	}

	r["plutonium_refined"] = Item{
		ID:        "plutonium_refined",
		Name:      "Plutonium Refined",
		Machine:   Refinery,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: "plutonium", Quantity: 1}},
	}
	r["uranium_refined"] = Item{
		ID:        "uranium_refined",
		Name:      "Uranium Refined",
		Machine:   Refinery,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: "uranium", Quantity: 1}},
	}

	r["server_rack"] = Item{
		ID:        "server_rack",
		Name:      "Server Rack",
		Machine:   CrafterMK1,
		SellPrice: 320,
		Recipe: []Ingredient{
			{ID: "aluminium", Quantity: 1},
			{ID: "iron", Quantity: 1},
		},
	}
	r["circuit"] = Item{
		ID:        "circuit",
		Name:      "Circuit",
		Machine:   CrafterMK1,
		SellPrice: 460,
		Recipe: []Ingredient{
			{ID: "copper_wire", Quantity: 1},
			{ID: "gold", Quantity: 1},
		},
	}
	r["electric_board"] = Item{
		ID:        "electric_board",
		Name:      "Electric Board",
		Machine:   CrafterMK1,
		SellPrice: 460,
		Recipe: []Ingredient{
			{ID: "copper_wire", Quantity: 1},
			{ID: "aluminium", Quantity: 1},
		},
	}
	r["heater_plate"] = Item{
		ID:        "heater_plate",
		Name:      "Heater Plate",
		Machine:   CrafterMK1,
		SellPrice: 460,
		Recipe: []Ingredient{
			{ID: "iron_wire", Quantity: 1},
			{ID: "aluminium", Quantity: 1},
		},
	}
	r["battery"] = Item{
		ID:        "battery",
		Name:      "Battery",
		Machine:   CrafterMK1,
		SellPrice: 560,
		Recipe: []Ingredient{
			{ID: "copper_liquid", Quantity: 1},
			{ID: "copper", Quantity: 1},
		},
	}
	r["engine"] = Item{
		ID:        "engine",
		Name:      "Engine",
		Machine:   CrafterMK1,
		SellPrice: 560,
		Recipe: []Ingredient{
			{ID: "iron_gear", Quantity: 1},
			{ID: "iron", Quantity: 1},
		},
	}
	r["solar_cell"] = Item{
		ID:        "solar_cell",
		Name:      "Solar Cell",
		Machine:   CrafterMK1,
		SellPrice: 560,
		Recipe: []Ingredient{
			{ID: "diamond_liquid", Quantity: 1},
			{ID: "gold", Quantity: 1},
		},
	}

	r["processor"] = Item{
		ID:        "processor",
		Name:      "Processor",
		Machine:   CrafterMK2,
		SellPrice: 4_530,
		Recipe: []Ingredient{
			{ID: "circuit", Quantity: 1},
			{ID: "gold_liquid", Quantity: 3},
			{ID: "diamond_wire", Quantity: 3},
		},
	}
	r["fan"] = Item{
		ID:        "fan",
		Name:      "Fan",
		Machine:   CrafterMK2,
		SellPrice: 4_620,
		Recipe: []Ingredient{
			{ID: "circuit", Quantity: 1},
			{ID: "diamond_gear", Quantity: 3},
			{ID: "aluminium", Quantity: 6},
		},
	}
	r["power_supply"] = Item{
		ID:        "power_supply",
		Name:      "Power Supply",
		Machine:   CrafterMK2,
		SellPrice: 4_620,
		Recipe: []Ingredient{
			{ID: "circuit", Quantity: 1},
			{ID: "diamond", Quantity: 6},
			{ID: "aluminium_liquid", Quantity: 3},
		},
	}
	r["solar_panel"] = Item{
		ID:        "solar_panel",
		Name:      "Solar Panel",
		Machine:   CrafterMK2,
		SellPrice: 7_500,
		Recipe: []Ingredient{
			{ID: "solar_cell", Quantity: 2},
			{ID: "circuit", Quantity: 1},
			{ID: "electric_board", Quantity: 2},
		},
	}

	r["advanced_engine"] = Item{
		ID:        "advanced_engine",
		Name:      "Advanced Engine",
		Machine:   CrafterMK2,
		SellPrice: 17_700,
		Recipe: []Ingredient{
			{ID: "engine", Quantity: 5},
			{ID: "circuit", Quantity: 5},
			{ID: "diamond", Quantity: 5},
		},
	}
	r["laser"] = Item{
		ID:        "laser",
		Name:      "Laser",
		Machine:   CrafterMK2,
		SellPrice: 18_300,
		Recipe: []Ingredient{
			{ID: "battery", Quantity: 5},
			{ID: "heater_plate", Quantity: 5},
			{ID: "iron_liquid", Quantity: 5},
		},
	}
	r["computer"] = Item{
		ID:        "computer",
		Name:      "Computer",
		Machine:   CrafterMK2,
		SellPrice: 41_310,
		Recipe: []Ingredient{
			{ID: "fan", Quantity: 1},
			{ID: "power_supply", Quantity: 1},
			{ID: "processor", Quantity: 1},
		},
	}

	r["super_computer"] = Item{
		ID:        "super_computer",
		Name:      "Super Computer",
		Machine:   CrafterMK3,
		SellPrice: 344_480,
		Recipe: []Ingredient{
			{ID: "computer", Quantity: 2},
			{ID: "server_rack", Quantity: 1},
			{ID: "circuit", Quantity: 3},
			{ID: "gold_cable", Quantity: 3},
		},
	}
	r["electric_engine"] = Item{
		ID:        "electric_engine",
		Name:      "Electric Engine",
		Machine:   CrafterMK3,
		SellPrice: 156_760,
		Recipe: []Ingredient{
			{ID: "battery", Quantity: 2},
			{ID: "advanced_engine", Quantity: 2},
			{ID: "electric_board", Quantity: 2},
			{ID: "iron_plate", Quantity: 5},
		},
	}

	r["ai_robot_arms"] = Item{
		ID:        "ai_robot_arms",
		Name:      "AI Robot Arms",
		Machine:   CrafterMK3,
		SellPrice: 158_960,
		Recipe: []Ingredient{
			{ID: "laser", Quantity: 2},
			{ID: "aluminium_plate", Quantity: 2},
			{ID: "aluminium_cable", Quantity: 3},
			{ID: "iron", Quantity: 8},
		},
	}
	r["ai_processor"] = Item{
		ID:        "ai_processor",
		Name:      "AI Processor",
		Machine:   CrafterMK3,
		SellPrice: 1_410_000,
		Recipe: []Ingredient{
			{ID: "circuit", Quantity: 10},
			{ID: "super_computer", Quantity: 1},
			{ID: "copper_plate", Quantity: 6},
			{ID: "copper_cable", Quantity: 4},
		},
	}

	r["ai_robot_head"] = Item{
		ID:        "ai_robot_head",
		Name:      "AI Robot Head",
		Machine:   CrafterMK3,
		SellPrice: 5_700_000,
		Recipe: []Ingredient{
			{ID: "ai_processor", Quantity: 1},
			{ID: "gold_plate", Quantity: 5},
			{ID: "diamond_cable", Quantity: 10},
			{ID: "circuit", Quantity: 10},
		},
	}
	r["ai_robot_body"] = Item{
		ID:        "ai_robot_body",
		Name:      "AI Robot Body",
		Machine:   CrafterMK3,
		SellPrice: 1_330_000,
		Recipe: []Ingredient{
			{ID: "electric_engine", Quantity: 1},
			{ID: "solar_panel", Quantity: 2},
			{ID: "ai_robot_arms", Quantity: 1},
			{ID: "electric_board", Quantity: 5},
		},
	}
	r["ai_robot"] = Item{
		ID:        "ai_robot",
		Name:      "AI Robot",
		Machine:   CrafterMK3,
		SellPrice: 28_180_000,
		Recipe: []Ingredient{
			{ID: "ai_robot_body", Quantity: 1},
			{ID: "ai_robot_head", Quantity: 1},
			{ID: "iron_plate", Quantity: 10},
			{ID: "diamond_plate", Quantity: 5},
		},
	}

	r["plutonium_cell"] = Item{
		ID:        "plutonium_cell",
		Name:      "Plutonium Cell",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "plutonium", Quantity: 2},
			{ID: "solar_cell", Quantity: 2},
			{ID: "diamond_liquid", Quantity: 2},
			{ID: "gold_cable", Quantity: 2},
			{ID: "copper_cable", Quantity: 2},
		},
	}
	r["uranium_cell"] = Item{
		ID:        "uranium_cell",
		Name:      "Uranium Cell",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "uranium", Quantity: 2},
			{ID: "solar_cell", Quantity: 2},
			{ID: "diamond_liquid", Quantity: 2},
			{ID: "gold_cable", Quantity: 2},
			{ID: "copper_cable", Quantity: 2},
		},
	}
	r["plutonium_circuit"] = Item{
		ID:        "plutonium_circuit",
		Name:      "Plutonium Circuit",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "plutonium", Quantity: 4},
			{ID: "circuit", Quantity: 5},
			{ID: "copper", Quantity: 5},
			{ID: "gold_cable", Quantity: 1},
			{ID: "diamond_wire", Quantity: 2},
		},
	}
	r["uranium_circuit"] = Item{
		ID:        "uranium_circuit",
		Name:      "Uranium Circuit",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "uranium", Quantity: 4},
			{ID: "circuit", Quantity: 5},
			{ID: "copper", Quantity: 5},
			{ID: "gold_cable", Quantity: 1},
			{ID: "diamond_wire", Quantity: 2},
		},
	}
	r["explosive"] = Item{
		ID:        "explosive",
		Name:      "Explosive",
		Machine:   CrafterMK3,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "circuit", Quantity: 5},
			{ID: "diamond_wire", Quantity: 10},
			{ID: "copper_cable", Quantity: 10},
			{ID: "heater_plate", Quantity: 10},
		},
	}
	r["trigger"] = Item{
		ID:        "trigger",
		Name:      "Trigger",
		Machine:   CrafterMK3,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "iron", Quantity: 40},
			{ID: "diamond_wire", Quantity: 10},
			{ID: "circuit", Quantity: 5},
			{ID: "electric_board", Quantity: 5},
		},
	}

	r["nuclear_cell"] = Item{
		ID:        "nuclear_cell",
		Name:      "Nuclear Cell",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "plutonium_cell", Quantity: 1},
			{ID: "uranium_cell", Quantity: 1},
			{ID: "solar_cell", Quantity: 3},
			{ID: "electric_board", Quantity: 3},
			{ID: "heater_plate", Quantity: 3},
		},
	}
	r["nuclear_circuit"] = Item{
		ID:        "nuclear_circuit",
		Name:      "Nuclear Circuit",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
		},
	}
	r[""] = Item{
		ID:        "",
		Name:      "",
		Machine:   CrafterMK3,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
		},
	}

	r[""] = Item{
		ID:        "",
		Name:      "",
		Machine:   CrafterMK3,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
		},
	}
	r[""] = Item{
		ID:        "",
		Name:      "",
		Machine:   CrafterMK3,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
		},
	}

	r[""] = Item{
		ID:        "",
		Name:      "",
		Machine:   CrafterMK3,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
		},
	}
	r[""] = Item{
		ID:        "",
		Name:      "",
		Machine:   CrafterMK3,
		SellPrice: 2,
		Recipe: []Ingredient{
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
			{ID: "", Quantity: 1},
		},
	}

	for id, item := range r {
		item.Tier = computeTier(id, r)
		r[id] = item
	}
	return r
}

func computeTier(id string, r map[string]Item) int {
	item, ok := r[id]
	if !ok || len(item.Recipe) == 0 {
		return 0
	}
	maxIngredientTier := 0
	for _, ing := range item.Recipe {
		t := computeTier(ing.ID, r)
		if t > maxIngredientTier {
			maxIngredientTier = t
		}
	}
	return maxIngredientTier + 1

}
