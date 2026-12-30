package main

import (
	"os"
	//"github.com/fatih/color"
	"bufio"
	"fmt"
	"strings"
	//"strconv"
	"slices"
	"sort"
)

func dataChannel(filename string, c chan string) {
	f, err := os.Open(filename)
	if err != nil {
        fmt.Printf("ERROR -- Unable to read file %v\n ERROR -- %v\n", filename, err)
    }
	defer f.Close()
	s := bufio.NewScanner(f)
	
	for s.Scan() {
		c <- s.Text()
	}
	close(c)
	return
}

func buildLightMap(filename string) map[string][]string{
	// Load data from file
	dc := make(chan string)
	go dataChannel(filename, dc)

	// Create light connection map
	lightMap := make(map[string][]string)
	for i := range(dc) {
		lightID, lightConnections := buildLight(i)
		lightMap[lightID] = lightConnections
	}
	lightMap = expandLightMap(lightMap)
	return lightMap
}

func buildLight(light string) (string, []string) {
	lightConnections := []string{}
	con := strings.Split(light, "-")
	ll := strings.Split(con[1], ",")
	for _, light := range(ll) {
		lightConnections = append(lightConnections, light)
	}
	return con[0], lightConnections
}

func expandLightMap(lightMap map[string][]string) map[string][]string {
	for k, v := range(lightMap){
		for _, light := range(v) {
			if _, ok := lightMap[light]; !ok {
				lightMap[light] = []string{k} 
			} else {
				if !slices.Contains(lightMap[light], k) {
					lightMap[light] = append(lightMap[light], k)
					sort.Strings(lightMap[light])
				}
			}
		}
	}
	return lightMap
}

func edgeAndCorners(lightMap map[string][]string) (map[string][]string, map[string][]string){
	cornerList := make(map[string][]string)
	edgeList := make(map[string][]string)
	for k, v := range(lightMap) {
		l := len(v)
		switch l {
		case 2:
			cornerList[k] = v
		case 3:
			edgeList[k] = v
		}
	}
	return cornerList, edgeList
}

func findEdges(cornerList, edgeList map[string][]string) [][]string {
	edges := [][]string{}
	for k, v := range(cornerList) {	// Because fucking maps, thats why
		edge1 := nextEdgeLight([]string{k, v[0]}, cornerList, edgeList)
		edge2 := nextEdgeLight([]string{k, v[1]}, cornerList, edgeList)
		edges = append(edges, edge1, edge2) 
		break // Only need one corner and its edges
	}
	return edges
}

func nextEdgeLight(edge []string, cornerList, edgeList map[string][]string) []string {
	currentLight := edge[len(edge)-1]
	previousLight := edge[len(edge)-2]
	for _, nextLight := range(edgeList[currentLight]) { 
		if nextLight != previousLight {
			if len(cornerList[nextLight]) != 0 {
				edge = append(edge, nextLight)
				return edge
			} else if len(edgeList[nextLight]) != 0 {
				edge = append(edge, nextLight)
				return nextEdgeLight(edge, cornerList, edgeList)
			}
		}
	}
	return []string{}
} 

type columns struct {
	mp		[]string
	lc		[]string
	rc		[]string
	limit	int
}

func findMiddleLights(edges [][]string, lightMap map[string][]string) columns {
	r := columns {
		mp: 	[]string{edges[0][len(edges[0])/2]},
		lc: 	[]string{edges[0][len(edges[0])/2 - 1]},
		rc: 	[]string{edges[0][len(edges[0])/2 + 1]},
		limit: 	len(edges[1])/2, 
	}

	//Find next numbers as easy here !in edge[0]
	for _, light := range(lightMap[r.mp[0]]){
		if !slices.Contains(edges[0], light) {
			r.mp = append(r.mp, light)
		}
	}
	for _, light := range(lightMap[r.lc[0]]){
		if !slices.Contains(edges[0], light) {
			r.lc = append(r.lc, light)
		}
	}
	for _, light := range(lightMap[r.rc[0]]){
		if !slices.Contains(edges[0], light) {
			r.rc = append(r.rc, light)
		}
	}

	r = findNextStep(r, lightMap)
	
	return r
}

func findNextStep(r columns, lightMap map[string][]string) columns {
	r.limit -= 1 // Track where in the line, can return once reached mp midpoint
	if r.limit == 0 { 
		return r // returns r 
	}
	lc := r.lc[len(r.lc)-1]
	mp := r.mp[len(r.mp)-1]
	pmp := r.mp[len(r.mp)-2]
	rc := r.rc[len(r.rc)-1]

	// Find next middle line light
	for _, light := range(lightMap[mp]) { 
		if light != lc && light != rc && light != pmp {
			r.mp = append(r.mp, light)
			break
		}
	}
	
	// Find next lc light
	nx := lightMap[r.mp[len(r.mp)-1]]
	for _, light := range(lightMap[lc]) {
		if light != mp && slices.Contains(nx, light) {
			r.lc = append(r.lc, light)
		}
	}

	// Find next rc light
	for _, light := range(lightMap[rc]) {
		if light != mp && slices.Contains(nx, light) {
			r.rc = append(r.rc, light)
		}
	}
	
	return findNextStep(r, lightMap)
}

func buildTidyLights(tidyLights [][]string, edge []string, lightMap map[string][]string) [][]string{
	nr := []string{edge[len(tidyLights)]}
	i := 1
	for i < len(edge) {
		n := []string{tidyLights[len(tidyLights)-1][i-1], tidyLights[len(tidyLights)-1][i]}
		pr := tidyLights[len(tidyLights)-1][i]
		for _, light := range(lightMap[nr[len(nr)-1]]) {
			if slices.Contains(lightMap[pr], light) && !slices.Contains(n, light) {
				nr = append(nr, light)
				break
			}
		}
		i++
	}
	tidyLights = append(tidyLights, nr)
	if len(tidyLights) == len(edge) {
		return tidyLights
	}
	return buildTidyLights(tidyLights, edge, lightMap)
}

func printLights(tl [][]string) {
	for _, lr := range(tl) {
		for j, l := range(lr) {
			if j == len(lr) - 1 {
				fmt.Printf("--%s\n", l)
			} else {
				fmt.Printf("--%s--", l)
			}
		}
		
	}
}

type Coord struct {
	Name	string
	x		int
	y		int
}

func findPinLights (tl [][]string) []Coord{
	cl := []string{"1", "2", "3", "2026", "1145"}
	found := []Coord{}
	for _, c := range(cl) {
		coord := Coord{Name: c}
		for i, lr := range(tl) {	
			if slices.Contains(lr, c) {
				coord.x = i
				coord.y = slices.Index(lr, c)
			}
		}
		found = append(found, coord)
	}
	return found
}