package main

import (
	"os"
	"github.com/fatih/color"
	"bufio"
	"fmt"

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