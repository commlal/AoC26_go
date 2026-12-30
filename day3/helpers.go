package main

import (
	"os"
	"bufio"
	"log"
	"strings"

)

func build_field(filename string) [][]string {
	treeField := [][]string{}
	file, err := os.Open(filename)
	if err != nil {
        log.Fatal(err)
    }
    fileScanner := bufio.NewScanner(file)
    fileScanner.Split(bufio.ScanLines)
    for fileScanner.Scan() {
		line := []string{}
        line = strings.Split(fileScanner.Text(),"")
		treeField = append(treeField, line)
    }
	return treeField
}

func find_grid_pairs (ts treeSquare, treeLine []string) ([]treeSquare) {
	ts_set := []treeSquare{}
	for i:=ts.t1.col+1; i<len(treeLine);i++ {
		if treeLine[i] == "#" {
			edge := i - ts.t1.col
			tree := treeSquare{
				t1:		ts.t1,
				t2:		tree{
						row:	ts.t1.row,
						col:	i,
				},
				t3:		tree{
						row:	ts.t1.row + edge,
						col:	ts.t1.col,
				},
				t4:		tree{
						row:	ts.t1.row + edge,
						col:	ts.t1.col + edge,
				},
			}
			ts_set = append(ts_set, tree)
		}
	}
	return ts_set
}

func is_grid_square (ts treeSquare, tf [][]string) bool {
	if ts.t3.row > len(tf)-1 {
		return false
	} else if tf[ts.t3.row][ts.t3.col] != "#" || tf[ts.t4.row][ts.t4.col] != "#" {
		return false
	}
	return true
}

func find_ofset_pairs (ts treeSquare, treeLine []string, max_offset int) ([]treeSquare) {
	ts_set := []treeSquare{}
	
	return ts_set
}