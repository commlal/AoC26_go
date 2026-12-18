package main

import (
	"testing"
	"fmt"
)

type testStruct struct {
	button 		string
	display 	string
	expected	string
	}

func TestDisplayCheck(t *testing.T) {
	lightMap := buildLightMap("test2.txt")
	fmt.Printf("Lightmap: %v\n", lightMap)
	cornerList, edgeList := edgeAndCorners(lightMap)
	fmt.Printf("edgeList: %v\n", edgeList)
	fmt.Printf("cornerList: %v\n", cornerList)
}


