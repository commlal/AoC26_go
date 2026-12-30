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
}

func main() {
	//day3ptOne("data.txt")
	day3ptTwo("test.txt")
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
				ts := treeSquare{
					t1:	tree{
					row:	i,
					col:	j,
					},
				}
				ts_queue := find_grid_pairs(ts, row)
				if len(ts_queue) == 0 {
					break
				}
				for _, tree := range(ts_queue){
					if is_grid_square(tree, treeField) {
						result = append(result, tree)
					}
				}

			}
		}
	}
	fmt.Printf(color.GreenString("RESULT -- Number of tree squares found: %d\n", len(result)))

}

func day3ptTwo (filename string) {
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
				ts := treeSquare{
					t1:	tree{
					row:	i,
					col:	j,
					},
				}
				fmt.Printf("DEBUG -- Tree found at %v\n", ts.t1)
			}
		}
	}
	fmt.Printf(color.GreenString("RESULT -- Number of tree squares found: %d\n", len(result)))
}