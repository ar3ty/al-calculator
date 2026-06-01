package main

type MachineType string

const (
	Starter               MachineType = "starter"
	WireMaker             MachineType = "wiremaker"
	Cutter                MachineType = "cutter"
	HydraulicPress        MachineType = "hydraulic_press"
	Furnace               MachineType = "furnace"
	CableMaker            MachineType = "cable_maker"
	Refinery              MachineType = "refinery"
	CrafterMK1            MachineType = "crafter_mk1"
	CrafterMK2            MachineType = "crafter_mk2"
	CrafterMK3            MachineType = "crafter_mk3"
	RadioactiveStarter    MachineType = "radioactive_starter"
	RadioactiveCrafterMK1 MachineType = "radioactive_crafter_mk1"
	RadioactiveCrafterMK2 MachineType = "radioactive_starter_mk2"
)

type Item struct {
	ID        ItemID
	Name      string
	Machine   MachineType
	SellPrice int
	Tier      int
	Recipe    []Ingredient
}

type TreeNode struct {
	Item
	Quantity int
	Children []*TreeNode
}

type Ingredient struct {
	ID       ItemID
	Quantity int
}

type ItemID string

const (
	ItemAluminium ItemID = "aluminium"
	ItemCopper    ItemID = "copper"
	ItemDiamond   ItemID = "diamond"
	ItemGold      ItemID = "gold"
	ItemIron      ItemID = "iron"
	ItemPlutonium ItemID = "plutonium"
	ItemUranium   ItemID = "uranium"

	ItemAluminiumWire ItemID = "aluminium_wire"
	ItemCopperWire    ItemID = "copper_wire"
	ItemDiamondWire   ItemID = "diamond_wire"
	ItemGoldWire      ItemID = "gold_wire"
	ItemIronWire      ItemID = "iron_wire"
	ItemPlutoniumWire ItemID = "plutonium_wire"
	ItemUraniumWire   ItemID = "uranium_wire"

	ItemAluminiumGear ItemID = "aluminium_gear"
	ItemCopperGear    ItemID = "copper_gear"
	ItemDiamondGear   ItemID = "diamond_gear"
	ItemGoldGear      ItemID = "gold_gear"
	ItemIronGear      ItemID = "iron_gear"

	ItemAluminiumLiquid ItemID = "aluminium_liquid"
	ItemCopperLiquid    ItemID = "copper_liquid"
	ItemDiamondLiquid   ItemID = "diamond_liquid"
	ItemGoldLiquid      ItemID = "gold_liquid"
	ItemIronLiquid      ItemID = "iron_liquid"

	ItemAluminiumPlate ItemID = "aluminium_plate"
	ItemCopperPlate    ItemID = "copper_plate"
	ItemDiamondPlate   ItemID = "diamond_plate"
	ItemGoldPlate      ItemID = "gold_plate"
	ItemIronPlate      ItemID = "iron_plate"

	ItemAluminiumCable ItemID = "aluminium_cable"
	ItemCopperCable    ItemID = "copper_cable"
	ItemDiamondCable   ItemID = "diamond_cable"
	ItemGoldCable      ItemID = "gold_cable"
	ItemIronCable      ItemID = "iron_cable"
	ItemPlutoniumCable ItemID = "plutonium_cable"
	ItemUraniumCable   ItemID = "uranium_cable"

	ItemPlutoniumRefined ItemID = "plutonium_refined"
	ItemUraniumRefined   ItemID = "uranium_refined"

	ItemServerRack    ItemID = "server_rack"
	ItemCircuit       ItemID = "circuit"
	ItemElectricBoard ItemID = "electric_board"
	ItemHeaterPlate   ItemID = "heater_plate"
	ItemBattery       ItemID = "battery"
	ItemEngine        ItemID = "engine"
	ItemSolarCell     ItemID = "solar_cell"

	ItemProcessor      ItemID = "processor"
	ItemFan            ItemID = "fan"
	ItemPowerSupply    ItemID = "power_supply"
	ItemSolarPanel     ItemID = "solar_panel"
	ItemAdvancedEngine ItemID = "advanced_engine"
	ItemLaser          ItemID = "laser"
	ItemComputer       ItemID = "computer"

	ItemSuperComputer  ItemID = "super_computer"
	ItemElectricEngine ItemID = "electric_engine"
	ItemAIRobotArms    ItemID = "ai_robot_arms"
	ItemAIProcessor    ItemID = "ai_processor"
	ItemAIRobotHead    ItemID = "ai_robot_head"
	ItemAIRobotBody    ItemID = "ai_robot_body"
	ItemAIRobot        ItemID = "ai_robot"

	ItemPlutoniumCell    ItemID = "plutonium_cell"
	ItemUraniumCell      ItemID = "uranium_cell"
	ItemPlutoniumCircuit ItemID = "plutonium_circuit"
	ItemUraniumCircuit   ItemID = "uranium_circuit"
	ItemExplosive        ItemID = "explosive"
	ItemTrigger          ItemID = "trigger"
	ItemNuclearCell      ItemID = "nuclear_cell"
	ItemNuclearCircuit   ItemID = "nuclear_circuit"

	ItemNuclearCore      ItemID = "nuclear_core"
	ItemIgnitionSystem   ItemID = "ignition_system"
	ItemNuclearProcessor ItemID = "nuclear_processor"
	ItemAtomicBomb       ItemID = "atomic_bomb"
	ItemAIRobotBomber    ItemID = "ai_robot_bomber"
)

func initItems() map[ItemID]Item {
	r := map[ItemID]Item{}

	r[ItemAluminium] = Item{
		ID:        ItemAluminium,
		Name:      "Aluminium",
		Machine:   Starter,
		SellPrice: 80,
	}
	r[ItemCopper] = Item{
		ID:        ItemCopper,
		Name:      "Copper",
		Machine:   Starter,
		SellPrice: 80,
	}
	r[ItemDiamond] = Item{
		ID:        ItemDiamond,
		Name:      "Diamond",
		Machine:   Starter,
		SellPrice: 80,
	}
	r[ItemGold] = Item{
		ID:        ItemGold,
		Name:      "Gold",
		Machine:   Starter,
		SellPrice: 80,
	}
	r[ItemIron] = Item{
		ID:        ItemIron,
		Name:      "Iron",
		Machine:   Starter,
		SellPrice: 80,
	}
	r[ItemPlutonium] = Item{
		ID:        ItemPlutonium,
		Name:      "Plutonium",
		Machine:   RadioactiveStarter,
		SellPrice: 4_000,
	}
	r[ItemUranium] = Item{
		ID:        ItemUranium,
		Name:      "Uranium",
		Machine:   RadioactiveStarter,
		SellPrice: 4_000,
	}

	r[ItemAluminiumWire] = Item{
		ID:        ItemAluminiumWire,
		Name:      "Aluminium Wire",
		Machine:   WireMaker,
		SellPrice: 150,
		Recipe:    []Ingredient{{ID: ItemAluminium, Quantity: 1}},
	}
	r[ItemCopperWire] = Item{
		ID:        ItemCopperWire,
		Name:      "Copper Wire",
		Machine:   WireMaker,
		SellPrice: 150,
		Recipe:    []Ingredient{{ID: ItemCopper, Quantity: 1}},
	}
	r[ItemDiamondWire] = Item{
		ID:        ItemDiamondWire,
		Name:      "Diamond Wire",
		Machine:   WireMaker,
		SellPrice: 150,
		Recipe:    []Ingredient{{ID: ItemDiamond, Quantity: 1}},
	}
	r[ItemGoldWire] = Item{
		ID:        ItemGoldWire,
		Name:      "Gold Wire",
		Machine:   WireMaker,
		SellPrice: 150,
		Recipe:    []Ingredient{{ID: ItemGold, Quantity: 1}},
	}
	r[ItemIronWire] = Item{
		ID:        ItemIronWire,
		Name:      "Iron Wire",
		Machine:   WireMaker,
		SellPrice: 150,
		Recipe:    []Ingredient{{ID: ItemIron, Quantity: 1}},
	}
	r[ItemPlutoniumWire] = Item{
		ID:        ItemPlutoniumWire,
		Name:      "Plutonium Wire",
		Machine:   WireMaker,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: ItemPlutonium, Quantity: 1}},
	}
	r[ItemUraniumWire] = Item{
		ID:        ItemUraniumWire,
		Name:      "Uranium Wire",
		Machine:   WireMaker,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: ItemUranium, Quantity: 1}},
	}

	r[ItemAluminiumGear] = Item{
		ID:        ItemAluminiumGear,
		Name:      "Aluminium Gear",
		Machine:   Cutter,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: ItemAluminium, Quantity: 1}},
	}
	r[ItemCopperGear] = Item{
		ID:        ItemCopperGear,
		Name:      "Copper Gear",
		Machine:   Cutter,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: ItemCopper, Quantity: 1}},
	}
	r[ItemDiamondGear] = Item{
		ID:        ItemDiamondGear,
		Name:      "Diamond Gear",
		Machine:   Cutter,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: ItemDiamond, Quantity: 1}},
	}
	r[ItemGoldGear] = Item{
		ID:        ItemGoldGear,
		Name:      "Gold Gear",
		Machine:   Cutter,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: ItemGold, Quantity: 1}},
	}
	r[ItemIronGear] = Item{
		ID:        ItemIronGear,
		Name:      "Iron Gear",
		Machine:   Cutter,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: ItemIron, Quantity: 1}},
	}

	r[ItemAluminiumLiquid] = Item{
		ID:        ItemAluminiumLiquid,
		Name:      "Aluminium Liquid",
		Machine:   Furnace,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: ItemAluminium, Quantity: 1}},
	}
	r[ItemCopperLiquid] = Item{
		ID:        ItemCopperLiquid,
		Name:      "Copper Liquid",
		Machine:   Furnace,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: ItemCopper, Quantity: 1}},
	}
	r[ItemDiamondLiquid] = Item{
		ID:        ItemDiamondLiquid,
		Name:      "Diamond Liquid",
		Machine:   Furnace,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: ItemDiamond, Quantity: 1}},
	}
	r[ItemGoldLiquid] = Item{
		ID:        ItemGoldLiquid,
		Name:      "Gold Liquid",
		Machine:   Furnace,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: ItemGold, Quantity: 1}},
	}
	r[ItemIronLiquid] = Item{
		ID:        ItemIronLiquid,
		Name:      "Iron Liquid",
		Machine:   Furnace,
		SellPrice: 200,
		Recipe:    []Ingredient{{ID: ItemIron, Quantity: 1}},
	}

	r[ItemAluminiumPlate] = Item{
		ID:        ItemAluminiumPlate,
		Name:      "Aluminium Plate",
		Machine:   HydraulicPress,
		SellPrice: 350,
		Recipe:    []Ingredient{{ID: ItemAluminium, Quantity: 1}},
	}
	r[ItemCopperPlate] = Item{
		ID:        ItemCopperPlate,
		Name:      "Copper Plate",
		Machine:   HydraulicPress,
		SellPrice: 350,
		Recipe:    []Ingredient{{ID: ItemCopper, Quantity: 1}},
	}
	r[ItemDiamondPlate] = Item{
		ID:        ItemDiamondPlate,
		Name:      "Diamond Plate",
		Machine:   HydraulicPress,
		SellPrice: 350,
		Recipe:    []Ingredient{{ID: ItemDiamond, Quantity: 1}},
	}
	r[ItemGoldPlate] = Item{
		ID:        ItemGoldPlate,
		Name:      "Gold Plate",
		Machine:   HydraulicPress,
		SellPrice: 350,
		Recipe:    []Ingredient{{ID: ItemGold, Quantity: 1}},
	}
	r[ItemIronPlate] = Item{
		ID:        ItemIronPlate,
		Name:      "Iron Plate",
		Machine:   HydraulicPress,
		SellPrice: 350,
		Recipe:    []Ingredient{{ID: ItemIron, Quantity: 1}},
	}

	r[ItemAluminiumCable] = Item{
		ID:        ItemAluminiumCable,
		Name:      "Aluminium Cable",
		Machine:   CableMaker,
		SellPrice: 600,
		Recipe:    []Ingredient{{ID: ItemAluminiumWire, Quantity: 3}},
	}
	r[ItemCopperCable] = Item{
		ID:        ItemCopperCable,
		Name:      "Copper Cable",
		Machine:   CableMaker,
		SellPrice: 600,
		Recipe:    []Ingredient{{ID: ItemCopperWire, Quantity: 3}},
	}
	r[ItemDiamondCable] = Item{
		ID:        ItemDiamondCable,
		Name:      "Diamond Cable",
		Machine:   CableMaker,
		SellPrice: 600,
		Recipe:    []Ingredient{{ID: ItemDiamondWire, Quantity: 3}},
	}
	r[ItemGoldCable] = Item{
		ID:        ItemGoldCable,
		Name:      "Gold Cable",
		Machine:   CableMaker,
		SellPrice: 600,
		Recipe:    []Ingredient{{ID: ItemGoldWire, Quantity: 3}},
	}
	r[ItemIronCable] = Item{
		ID:        ItemIronCable,
		Name:      "Iron Cable",
		Machine:   CableMaker,
		SellPrice: 600,
		Recipe:    []Ingredient{{ID: ItemIronWire, Quantity: 3}},
	}
	r[ItemPlutoniumCable] = Item{
		ID:        ItemPlutoniumCable,
		Name:      "Plutonium Cable",
		Machine:   CableMaker,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: ItemPlutoniumWire, Quantity: 3}},
	}
	r[ItemUraniumCable] = Item{
		ID:        ItemUraniumCable,
		Name:      "Uranium Cable",
		Machine:   CableMaker,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: ItemUraniumWire, Quantity: 3}},
	}

	r[ItemPlutoniumRefined] = Item{
		ID:        ItemPlutoniumRefined,
		Name:      "Plutonium Refined",
		Machine:   Refinery,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: ItemPlutonium, Quantity: 1}},
	}
	r[ItemUraniumRefined] = Item{
		ID:        ItemUraniumRefined,
		Name:      "Uranium Refined",
		Machine:   Refinery,
		SellPrice: 12_000,
		Recipe:    []Ingredient{{ID: ItemUranium, Quantity: 1}},
	}

	r[ItemServerRack] = Item{
		ID:        ItemServerRack,
		Name:      "Server Rack",
		Machine:   CrafterMK1,
		SellPrice: 320,
		Recipe: []Ingredient{
			{ID: ItemAluminium, Quantity: 1},
			{ID: ItemIron, Quantity: 1},
		},
	}
	r[ItemCircuit] = Item{
		ID:        ItemCircuit,
		Name:      "Circuit",
		Machine:   CrafterMK1,
		SellPrice: 460,
		Recipe: []Ingredient{
			{ID: ItemCopperWire, Quantity: 1},
			{ID: ItemGold, Quantity: 1},
		},
	}
	r[ItemElectricBoard] = Item{
		ID:        ItemElectricBoard,
		Name:      "Electric Board",
		Machine:   CrafterMK1,
		SellPrice: 460,
		Recipe: []Ingredient{
			{ID: ItemCopperWire, Quantity: 1},
			{ID: ItemAluminium, Quantity: 1},
		},
	}
	r[ItemHeaterPlate] = Item{
		ID:        ItemHeaterPlate,
		Name:      "Heater Plate",
		Machine:   CrafterMK1,
		SellPrice: 460,
		Recipe: []Ingredient{
			{ID: ItemIronWire, Quantity: 1},
			{ID: ItemAluminium, Quantity: 1},
		},
	}
	r[ItemBattery] = Item{
		ID:        ItemBattery,
		Name:      "Battery",
		Machine:   CrafterMK1,
		SellPrice: 560,
		Recipe: []Ingredient{
			{ID: ItemCopperLiquid, Quantity: 1},
			{ID: ItemCopper, Quantity: 1},
		},
	}
	r[ItemEngine] = Item{
		ID:        ItemEngine,
		Name:      "Engine",
		Machine:   CrafterMK1,
		SellPrice: 560,
		Recipe: []Ingredient{
			{ID: ItemIronGear, Quantity: 1},
			{ID: ItemIron, Quantity: 1},
		},
	}
	r[ItemSolarCell] = Item{
		ID:        ItemSolarCell,
		Name:      "Solar Cell",
		Machine:   CrafterMK1,
		SellPrice: 560,
		Recipe: []Ingredient{
			{ID: ItemDiamondLiquid, Quantity: 1},
			{ID: ItemGold, Quantity: 1},
		},
	}

	r[ItemProcessor] = Item{
		ID:        ItemProcessor,
		Name:      "Processor",
		Machine:   CrafterMK2,
		SellPrice: 4_530,
		Recipe: []Ingredient{
			{ID: ItemCircuit, Quantity: 1},
			{ID: ItemGoldLiquid, Quantity: 3},
			{ID: ItemDiamondWire, Quantity: 3},
		},
	}
	r[ItemFan] = Item{
		ID:        ItemFan,
		Name:      "Fan",
		Machine:   CrafterMK2,
		SellPrice: 4_620,
		Recipe: []Ingredient{
			{ID: ItemCircuit, Quantity: 1},
			{ID: ItemDiamondGear, Quantity: 3},
			{ID: ItemAluminium, Quantity: 6},
		},
	}
	r[ItemPowerSupply] = Item{
		ID:        ItemPowerSupply,
		Name:      "Power Supply",
		Machine:   CrafterMK2,
		SellPrice: 4_620,
		Recipe: []Ingredient{
			{ID: ItemCircuit, Quantity: 1},
			{ID: ItemDiamond, Quantity: 6},
			{ID: ItemAluminiumLiquid, Quantity: 3},
		},
	}
	r[ItemSolarPanel] = Item{
		ID:        ItemSolarPanel,
		Name:      "Solar Panel",
		Machine:   CrafterMK2,
		SellPrice: 7_500,
		Recipe: []Ingredient{
			{ID: ItemSolarCell, Quantity: 2},
			{ID: ItemCircuit, Quantity: 1},
			{ID: ItemElectricBoard, Quantity: 2},
		},
	}

	r[ItemAdvancedEngine] = Item{
		ID:        ItemAdvancedEngine,
		Name:      "Advanced Engine",
		Machine:   CrafterMK2,
		SellPrice: 17_700,
		Recipe: []Ingredient{
			{ID: ItemEngine, Quantity: 5},
			{ID: ItemCircuit, Quantity: 5},
			{ID: ItemDiamond, Quantity: 5},
		},
	}
	r[ItemLaser] = Item{
		ID:        ItemLaser,
		Name:      "Laser",
		Machine:   CrafterMK2,
		SellPrice: 18_300,
		Recipe: []Ingredient{
			{ID: ItemBattery, Quantity: 5},
			{ID: ItemHeaterPlate, Quantity: 5},
			{ID: ItemIronLiquid, Quantity: 5},
		},
	}
	r[ItemComputer] = Item{
		ID:        ItemComputer,
		Name:      "Computer",
		Machine:   CrafterMK2,
		SellPrice: 41_310,
		Recipe: []Ingredient{
			{ID: ItemFan, Quantity: 1},
			{ID: ItemPowerSupply, Quantity: 1},
			{ID: ItemProcessor, Quantity: 1},
		},
	}

	r[ItemSuperComputer] = Item{
		ID:        ItemSuperComputer,
		Name:      "Super Computer",
		Machine:   CrafterMK3,
		SellPrice: 344_480,
		Recipe: []Ingredient{
			{ID: ItemComputer, Quantity: 2},
			{ID: ItemServerRack, Quantity: 1},
			{ID: ItemCircuit, Quantity: 3},
			{ID: ItemGoldCable, Quantity: 3},
		},
	}
	r[ItemElectricEngine] = Item{
		ID:        ItemElectricEngine,
		Name:      "Electric Engine",
		Machine:   CrafterMK3,
		SellPrice: 156_760,
		Recipe: []Ingredient{
			{ID: ItemBattery, Quantity: 2},
			{ID: ItemAdvancedEngine, Quantity: 2},
			{ID: ItemElectricBoard, Quantity: 2},
			{ID: ItemIronPlate, Quantity: 5},
		},
	}

	r[ItemAIRobotArms] = Item{
		ID:        ItemAIRobotArms,
		Name:      "AI Robot Arms",
		Machine:   CrafterMK3,
		SellPrice: 158_960,
		Recipe: []Ingredient{
			{ID: ItemLaser, Quantity: 2},
			{ID: ItemAluminiumPlate, Quantity: 2},
			{ID: ItemAluminiumCable, Quantity: 3},
			{ID: ItemIron, Quantity: 8},
		},
	}
	r[ItemAIProcessor] = Item{
		ID:        ItemAIProcessor,
		Name:      "AI Processor",
		Machine:   CrafterMK3,
		SellPrice: 1_410_000,
		Recipe: []Ingredient{
			{ID: ItemCircuit, Quantity: 10},
			{ID: ItemSuperComputer, Quantity: 1},
			{ID: ItemCopperPlate, Quantity: 6},
			{ID: ItemCopperCable, Quantity: 4},
		},
	}

	r[ItemAIRobotHead] = Item{
		ID:        ItemAIRobotHead,
		Name:      "AI Robot Head",
		Machine:   CrafterMK3,
		SellPrice: 5_700_000,
		Recipe: []Ingredient{
			{ID: ItemAIProcessor, Quantity: 1},
			{ID: ItemGoldPlate, Quantity: 5},
			{ID: ItemDiamondCable, Quantity: 10},
			{ID: ItemCircuit, Quantity: 10},
		},
	}
	r[ItemAIRobotBody] = Item{
		ID:        ItemAIRobotBody,
		Name:      "AI Robot Body",
		Machine:   CrafterMK3,
		SellPrice: 1_330_000,
		Recipe: []Ingredient{
			{ID: ItemElectricEngine, Quantity: 1},
			{ID: ItemSolarPanel, Quantity: 2},
			{ID: ItemAIRobotArms, Quantity: 1},
			{ID: ItemElectricBoard, Quantity: 5},
		},
	}
	r[ItemAIRobot] = Item{
		ID:        ItemAIRobot,
		Name:      "AI Robot",
		Machine:   CrafterMK3,
		SellPrice: 28_180_000,
		Recipe: []Ingredient{
			{ID: ItemAIRobotBody, Quantity: 1},
			{ID: ItemAIRobotHead, Quantity: 1},
			{ID: ItemIronPlate, Quantity: 10},
			{ID: ItemDiamondPlate, Quantity: 5},
		},
	}

	r[ItemPlutoniumCell] = Item{
		ID:        ItemPlutoniumCell,
		Name:      "Plutonium Cell",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 83_440,
		Recipe: []Ingredient{
			{ID: ItemPlutonium, Quantity: 2},
			{ID: ItemSolarCell, Quantity: 2},
			{ID: ItemDiamondLiquid, Quantity: 2},
			{ID: ItemGoldCable, Quantity: 2},
			{ID: ItemCopperCable, Quantity: 2},
		},
	}
	r[ItemUraniumCell] = Item{
		ID:        ItemUraniumCell,
		Name:      "Uranium Cell",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 83_440,
		Recipe: []Ingredient{
			{ID: ItemUranium, Quantity: 2},
			{ID: ItemSolarCell, Quantity: 2},
			{ID: ItemDiamondLiquid, Quantity: 2},
			{ID: ItemGoldCable, Quantity: 2},
			{ID: ItemCopperCable, Quantity: 2},
		},
	}
	r[ItemPlutoniumCircuit] = Item{
		ID:        ItemPlutoniumCircuit,
		Name:      "Plutonium Circuit",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 137_200,
		Recipe: []Ingredient{
			{ID: ItemPlutonium, Quantity: 4},
			{ID: ItemCircuit, Quantity: 5},
			{ID: ItemCopper, Quantity: 5},
			{ID: ItemGoldCable, Quantity: 1},
			{ID: ItemDiamondWire, Quantity: 2},
		},
	}
	r[ItemUraniumCircuit] = Item{
		ID:        ItemUraniumCircuit,
		Name:      "Uranium Circuit",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 137_200,
		Recipe: []Ingredient{
			{ID: ItemUranium, Quantity: 4},
			{ID: ItemCircuit, Quantity: 5},
			{ID: ItemCopper, Quantity: 5},
			{ID: ItemGoldCable, Quantity: 1},
			{ID: ItemDiamondWire, Quantity: 2},
		},
	}
	r[ItemExplosive] = Item{
		ID:        ItemExplosive,
		Name:      "Explosive",
		Machine:   CrafterMK3,
		SellPrice: 66_800,
		Recipe: []Ingredient{
			{ID: ItemCircuit, Quantity: 5},
			{ID: ItemDiamondWire, Quantity: 10},
			{ID: ItemCopperCable, Quantity: 10},
			{ID: ItemHeaterPlate, Quantity: 10},
		},
	}
	r[ItemTrigger] = Item{
		ID:        ItemTrigger,
		Name:      "Trigger",
		Machine:   CrafterMK3,
		SellPrice: 55_600,
		Recipe: []Ingredient{
			{ID: ItemIron, Quantity: 40},
			{ID: ItemDiamondWire, Quantity: 10},
			{ID: ItemCircuit, Quantity: 5},
			{ID: ItemElectricBoard, Quantity: 5},
		},
	}

	r[ItemNuclearCell] = Item{
		ID:        ItemNuclearCell,
		Name:      "Nuclear Cell",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 1_190_000,
		Recipe: []Ingredient{
			{ID: ItemPlutoniumCell, Quantity: 1},
			{ID: ItemUraniumCell, Quantity: 1},
			{ID: ItemSolarCell, Quantity: 3},
			{ID: ItemElectricBoard, Quantity: 3},
			{ID: ItemHeaterPlate, Quantity: 3},
		},
	}
	r[ItemNuclearCircuit] = Item{
		ID:        ItemNuclearCircuit,
		Name:      "Nuclear Circuit",
		Machine:   RadioactiveCrafterMK1,
		SellPrice: 2_030_000,
		Recipe: []Ingredient{
			{ID: ItemUraniumCircuit, Quantity: 1},
			{ID: ItemPlutoniumCircuit, Quantity: 1},
			{ID: ItemCircuit, Quantity: 3},
			{ID: ItemGoldCable, Quantity: 3},
			{ID: ItemProcessor, Quantity: 3},
		},
	}
	r[ItemIgnitionSystem] = Item{
		ID:        ItemIgnitionSystem,
		Name:      "Ignition System",
		Machine:   CrafterMK3,
		SellPrice: 13_100_000,
		Recipe: []Ingredient{
			{ID: ItemTrigger, Quantity: 2},
			{ID: ItemExplosive, Quantity: 5},
			{ID: ItemAIProcessor, Quantity: 2},
			{ID: ItemBattery, Quantity: 5},
		},
	}

	r[ItemNuclearCore] = Item{
		ID:        ItemNuclearCore,
		Name:      "Nuclear Core",
		Machine:   RadioactiveCrafterMK2,
		SellPrice: 12_740_000,
		Recipe: []Ingredient{
			{ID: ItemNuclearCell, Quantity: 1},
			{ID: ItemUraniumCell, Quantity: 1},
			{ID: ItemPlutoniumCell, Quantity: 1},
			{ID: ItemProcessor, Quantity: 10},
			{ID: ItemDiamondCable, Quantity: 4},
			{ID: ItemGoldCable, Quantity: 4},
		},
	}
	r[ItemNuclearProcessor] = Item{
		ID:        ItemNuclearProcessor,
		Name:      "Nuclear Processor",
		Machine:   RadioactiveCrafterMK2,
		SellPrice: 33_770_000,
		Recipe: []Ingredient{
			{ID: ItemNuclearCircuit, Quantity: 1},
			{ID: ItemUraniumCircuit, Quantity: 1},
			{ID: ItemPlutoniumCircuit, Quantity: 1},
			{ID: ItemAIProcessor, Quantity: 1},
			{ID: ItemProcessor, Quantity: 5},
			{ID: ItemDiamondPlate, Quantity: 10},
		},
	}

	/*
		r[ItemAtomicBomb] = Item{
			ID:        ItemAtomicBomb,
			Name:      "Atomic Bomb",
			Machine:   RadioactiveCrafterMK2,
			SellPrice: 548_540_000,
			Recipe: []Ingredient{
				{ID: "", Quantity: 1},
				{ID: "", Quantity: 1},
				{ID: "", Quantity: 1},
				{ID: "", Quantity: 1},
			},
		}
		r[ItemAIRobotBomber] = Item{
			ID:        ItemAIRobotBomber,
			Name:      "AI Robot Bomber",
			Machine:   RadioactiveCrafterMK2,
			SellPrice: 5_600_000_000,
			Recipe: []Ingredient{
				{ID: "", Quantity: 1},
				{ID: "", Quantity: 1},
				{ID: "", Quantity: 1},
				{ID: "", Quantity: 1},
			},
		}
	*/

	for id, item := range r {
		item.Tier = computeTier(id, r)
		r[id] = item
	}
	return r
}

func computeTier(id ItemID, r map[ItemID]Item) int {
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
