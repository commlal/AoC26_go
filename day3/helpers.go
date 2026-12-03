package main

import (
	"os"
	"github.com/fatih/color"
	"bufio"
	"fmt"
	"log"
	"strings"

)

func dataChannel(filename string, c chan string) {
	f, err := os.Open(filename)
	if err != nil {
        fmt.Printf(color.RedString("ERROR -- Unable to read file %v\n ERROR -- %v\n", filename, err))
    }
	defer f.Close()
	s := bufio.NewScanner(f)
	
	for s.Scan() {
		c <- s.Text()
	}
	close(c)
	return
}

func instruction_count(program []string) map[string]int {
	instruction_count := make(map[string]int)
	for _, i := range(program) {
		instruction_count[i] += 1
	}
	return instruction_count
}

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

func find_pairs (ts treeSquare, treeLine []string) ([]treeSquare) {
	ts_queue := []treeSquare{}
	for i:=ts.t1.col+1; i<len(treeLine);i++ {
		if treeLine[i] == "#" {
			ts_queue = append(ts_queue, treeSquare{
				t1:		ts.t1,
				t2:		tree{
						row:	ts.t1.row,
						col:	i,
				},
				edge:	i - ts.t1.col,
			})
		}
	}
	return ts_queue
}