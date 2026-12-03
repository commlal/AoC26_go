package main

import (
	"fmt"
	"log"
	"os"
	"github.com/fatih/color"
	"strings"
)


func main() {
	//day2ptOne("data.txt")
	day2ptTwo("test.txt")
}

func day2ptOne (filename string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 2 Part One Answer using %s\n"), filename)

	// Read in data
    data, err := os.ReadFile(filename)
    if err != nil {
        log.Fatal(err)
    }
	program := strings.Split(string(data), "")
	
	pos_lookup := map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
	}
	pos_matrix := [][]int{
		{6,1,2,3,4,5},
		{5,6,1,2,3,4},
		{4,5,6,1,2,3},
		{3,4,5,6,1,2},
		{2,3,4,5,6,1},
		{1,2,3,4,5,6},
	}

	position := 0
	distance := 0
	for i := range(program) {
		destination := pos_lookup[program[i]]
		distance += pos_matrix[position][destination]
		position = destination
	}
	fmt.Printf(color.GreenString("RESULT -- Distance traveled by robot: %d\n", distance))
}


func day2ptTwo (filename string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 1 Part One Answer using %s\n"), filename)
	// Read in data
    data, err := os.ReadFile(filename)
    if err != nil {
        log.Fatal(err)
    }

	// Process data
	program := strings.Split(string(data), "")
	instruction_count := instruction_count(program)

	distance := 0
	optimal_route := []string{"r", "v", "b", "g", "y", "o"}
	for _, j := range(optimal_route){
		if instruction_count[j] != 0 {
			distance += (instruction_count[j] * 6) - 1
		} 
	}
	fmt.Printf(color.GreenString("RESULT -- Distance traveled by robot: %d\n", distance))
}
