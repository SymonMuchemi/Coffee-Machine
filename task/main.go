package main

import (
	"fmt"
	"strings"
)

type T struct {
	Water int `json:"water"`
	Milk  int `json:"milk"`
	Beans int `json:"beans"`
	Cash  int `json:"cash"`
	Cups  int `json:"cups"`
}

var state = T{
	Water: 400,
	Milk:  540,
	Beans: 120,
	Cash:  550,
	Cups:  9,
}

func main() {
	var option string
	printMessage()
	fmt.Println()
	printMachineState(&state)

	for {
		fmt.Print("\nWrite action (buy, fill, take):\n> ")
		_, _ = fmt.Scanf("%s", &option)
		switch strings.ToLower(option) {
		case "buy":
			saleCoffee(&state)
		case "fill":
			fillUp(&state)
		case "take":
			takeCash(&state)
		case "remaining":
			printMachineState(&state)
		case "exit":
			break
		}
	}
}

func printMessage() {
	fmt.Print("Starting to make a coffee\nGrinding coffee beans\nBoiling water\nMixing boiled water with crushed coffee beans\nPouring coffee into the cup\nPouring some milk into the cup\nCoffee is ready!")
}

func printMachineState(state *T) {
	fmt.Println("The coffee machine has:")
	fmt.Println(state.Water, " ml of water")
	fmt.Println(state.Milk, " ml of milk")
	fmt.Println(state.Beans, " g of coffee beans")
	fmt.Println(state.Cups, " disposable cups")
	fmt.Printf("$%d of money", state.Cash)
}

func saleCoffee(state *T) {
	var option string

	fmt.Print("\nWhat do you want to buy? 1 - espresso, 2 - latte, 3 - cappuccino, 4 - americano, back to main main menu:\n> ")
	_, _ = fmt.Scanf("%s", &option)

	switch strings.ToLower(option) {
	case "1":
		if !areAvailableResourcesEnough(1, state) {
			return
		}
		state.Cups -= 1
		state.Water -= 250
		state.Beans -= 16
		state.Cash += 4
	case "2":
		if !areAvailableResourcesEnough(2, state) {
			return
		}
		state.Cups -= 1
		state.Water -= 350
		state.Beans -= 20
		state.Milk -= 75
		state.Cash += 7

	case "3":
		if !areAvailableResourcesEnough(3, state) {
			return
		}
		state.Cups -= 1
		state.Water -= 200
		state.Beans -= 12
		state.Milk -= 100
		state.Cash += 6
	case "4":
		if !areAvailableResourcesEnough(4, state) {
			return
		}
		state.Cups -= 1
		state.Water -= 450
		state.Beans -= 16
		state.Cash += 4
	case "back":
		return
	}
}

func areAvailableResourcesEnough(coffeeOption int, state *T) bool {
	var requiredWater int
	var requiredMilk int
	var requiredBeans int
	var requiredCups int = 1

	switch coffeeOption {
	case 1:
		requiredWater = 250
		requiredMilk = 0
		requiredBeans = 16
	case 2:
		requiredWater = 350
		requiredMilk = 75
		requiredBeans = 20
	case 3:
		requiredWater = 200
		requiredMilk = 100
		requiredBeans = 12
	case 4:
		requiredWater = 450
		requiredMilk = 100
		requiredBeans = 12
	}

	if state.Water < requiredWater {
		fmt.Println("Sorry, not enough water!")
		return false
	}

	if state.Milk < requiredMilk {
		fmt.Println("Sorry, not enough milk!")
		return false
	}

	if state.Beans < requiredBeans {
		fmt.Println("Sorry, not enough coffee beans!")
		return false
	}

	if state.Cups < requiredCups {
		fmt.Println("Sorry, not enough cups!")
		return false
	}

	fmt.Println("I have enough resources, making you a coffee!")
	return true
}

func fillUp(state *T) {
	var water int
	var milk int
	var beans int
	var cups int

	fmt.Print("\nWrite how many ml of water you want to add:\n> ")
	_, _ = fmt.Scanf("%d", &water)

	fmt.Print("Write how many ml of milk you want to add:\n> ")
	_, _ = fmt.Scanf("%d", &milk)

	fmt.Print("Write how many grams of coffee beans you want to add:\n> ")
	_, _ = fmt.Scanf("%d", &beans)

	fmt.Print("Write how many cups of disposable you want to add:\n> ")
	_, _ = fmt.Scanf("%d", &cups)

	state.Beans += beans
	state.Water += water
	state.Milk += milk
	state.Cups += cups
}

func takeCash(state *T) {
	if state.Cash > 0 {
		fmt.Printf("I gave you $%d\n", state.Cash)
		state.Cash = 0
	}
}
