package main

import (
	"fmt"
	"github.com/fatih/color"
)


func main() {
	day5ptOne(data)
	//day5ptTwo("test.txt")
}

func day5ptOne (buttonString string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 5 Part One Answer using %s\n"), buttonString)
	results := []result{}
	resultSet := make(map[string][]string)
	buttons := parseButtons(buttonString) // Create list of available buttons
	buttonCombos := buttonCombos(buttons)
	for _, combo := range(buttonCombos) {
		display := "0"
		for _, button := range(combo) {
			display = pressButton(button, display)
		}
		results = append(results, result{
			buttonCombos:	combo,
			display:		display,
		})
		resultSet[display] = combo
	}
	finalTotal := calculateTotal(resultSet)
	fmt.Printf(color.GreenString("RESULT -- Sum of all possible three button combos: %d\n\n", finalTotal))
}

func day5ptTwo (filename string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 5 Part Two Answer using %s\n"), filename)
	
	//fmt.Printf(color.GreenString("RESULT -- : %d\n\n", result))
}