package main

import (
	"fmt"
	"sort"
	"github.com/fatih/color"
	"strconv"
)

func main() {
	day1ptOne("data.txt")
	day1ptTwo("data.txt")
}

type BoxCount struct {
	ID 		string
	Count	int
}

type Inventory []BoxCount

func day1ptOne (filename string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 1 Part One Answer using %s\n"), filename)

	// Read in data via channel using helper method dataChannel
	dc := make(chan string)
	go dataChannel(filename, dc)

	// Count boxes by ID 
	boxes := make(map[string]int)
	for i := range dc {
		if _, ok := boxes[i]; ok {
			boxes[i] +=1
		} else {
			boxes[i] = 1
		}
	}

	// Build box inventory
	inventory := make(Inventory, len(boxes))
	i := 0
	for k, v := range boxes {
		inventory[i] = BoxCount{k, v}
		i++
	}

	// Sort the list
	sort.SliceStable(inventory, func(i, j int) bool {
		return inventory[i].Count > inventory[j].Count
	})
	
	// Calculate result
	result := 1
	for i := range 3 {
		fmt.Printf(color.YellowString("Crate %s appears %d times\n", inventory[i].ID, inventory[i].Count))
		val, _ := strconv.Atoi(inventory[i].ID)
		result *= val
	}

	// Print result
	fmt.Printf(color.GreenString("RESULT -- Multiply ID number of three most frequent crates: %d\n\n", result))
}

func day1ptTwo (filename string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 1 Part Two Answer using %s\n"), filename)

	// Read in data via channel using helper method dataChannel
	dc := make(chan string)
	go dataChannel(filename, dc)

	// Count boxes by ID 
	boxes := make(map[string]int)
	for i := range dc {
		if _, ok := boxes[i]; ok {
			boxes[i] +=1
		} else {
			boxes[i] = 1
		}
	}

	// Build box inventory
	inventory := make(Inventory, len(boxes))
	i := 0
	for k, v := range boxes {
		inventory[i] = BoxCount{k, v}
		i++
	}

	// Sort the list
	sort.SliceStable(inventory, func(i, j int) bool {
		return inventory[i].Count < inventory[j].Count
	})
	
	// Calculate result
	result := 1
	for i := range 3 {
		fmt.Printf(color.YellowString("Crate %s appears %d times\n", inventory[i].ID, inventory[i].Count))
		val, _ := strconv.Atoi(inventory[i].ID)
		result *= val
	}

	// Print result
	fmt.Printf(color.GreenString("RESULT -- Multiply ID number of three least frequent crates: %d\n", result))
}