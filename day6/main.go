package main

import (
	"fmt"
	"github.com/fatih/color"
)


func main() {
	//day6ptOne("data.txt")
	day6ptTwo("data.txt")
}

func day6ptOne (filename string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 6 Part One Answer using %s\n"), filename)

	lightMap := buildLightMap(filename)

	// Find corner and edge lights
	cornerList, edgeList := edgeAndCorners(lightMap)
	edges := findEdges(cornerList, edgeList)
	r := findMiddleLights(edges, lightMap)
	result := r.mp[len(r.mp)-1]
	fmt.Printf(color.GreenString("RESULT -- : %v\n\n", result))
}

func day6ptTwo (filename string) {
	fmt.Printf(color.CyanString("AoC26 -- Calculating Day 6 Part Two Answer using %s\n"), filename)

	lightMap := buildLightMap(filename)

	// Find corner and edge lights
	cornerList, edgeList := edgeAndCorners(lightMap)
	edges := findEdges(cornerList, edgeList)
	tl := [][]string{edges[0]}
	tl = buildTidyLights(tl, edges[1], lightMap)
	pins := findPinLights(tl)
	fmt.Printf("Pin Lights: %v\n", pins)

	//fmt.Printf(color.GreenString("RESULT -- : %d\n\n", result))
}