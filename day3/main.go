package main

import (
	"fmt"

	"github.com/fatih/color"
)

type tree struct {
	row	int
	col	int
}

type treeSquare struct{
	t1		tree
	t2		tree
	t3		tree
	t4		tree
	edge	int
}

func main() {
	//day3ptOne("test0.txt")
	//day3ptOne("test1.txt")
	//day3ptOne("test2.txt")
	day3ptOne("test5.txt")
	//day3ptTwo("test.txt")
}


func day3ptOne (filename string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 3 Part One Answer using %s\n"), filename)
	
	// Read data and build array of trees
	treeField := build_field(filename)
	result := []treeSquare{}
	
	// Iterate through rows then cells
	for i, row := range treeField {
		for j, cell := range row {
			if j == len(row) - 1 { // End of row
				break
			}
			if cell == "#" {
				fmt.Printf("DEBUG -- Tree found at (%v, %v)\n", i, j)
				ts := treeSquare{
					t1:	tree{
					row:	i,
					col:	j,
					},
				}
				ts_queue := find_pairs(ts, row)
				if len(ts_queue) == 0 {
					break
				}
				for _, ts := range(ts_queue){
					fmt.Printf("DEBUG -- Checking: %v\n", ts)
				}
			}
		}
	}
	fmt.Printf(color.GreenString("RESULT -- Number of tree squares found: %d\n", result))

}

func day3ptTwo (filename string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 3 Part One Answer using %s\n"), filename)

}