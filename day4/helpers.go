package main

import (
	"os"
	"github.com/fatih/color"
	"bufio"
	"strings"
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

func is_empty_barcode (barcode string) bool {
	if !strings.ContainsAny(barcode, "roygbv") {
		return true
	}
	return false
}

func is_simple_barcode (barcode string) bool {
	index := strings.IndexAny(barcode, "roygbv")
	if index == -1 { // All "?"
		return true
	}	
	// Check for single char or dupes of single char
	for i := range(barcode){

		if (barcode[index] != barcode[i]) && (barcode[i] != 63) {
			return false
		}
	}
	return true
}