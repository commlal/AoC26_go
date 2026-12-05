package main

import (
	"fmt"
	//"strings"
	"github.com/fatih/color"
)


func main() {
	day4ptOne("test.txt")
	//day4ptTwo("test.txt")
}



func day4ptOne (filename string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 4 Part One Answer using %s\n"), filename)

	// Read in data via channel using helper method dataChannel
	dc := make(chan string)
	go dataChannel(filename, dc)
	
	total := 0
	for barcode := range(dc) {
		if is_simple_barcode(barcode){
			total += 1
		} else if len(barcode) == 2 {
			total += 2
		} 
	}
	fmt.Printf(color.GreenString("RESULT -- Number of instructions used: %d\n", total))
}

func day4ptTwo (filename string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 4 Part One Answer using %s\n"), filename)

}