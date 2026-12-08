package main

import (
	"strings"
	"strconv"
	"regexp"
)

type result struct {
	buttonCombos	[]string
	display			string
}

const test = "[9] [*9] [/2] [1->9] [oct] [bksp]"
const data = "[/3] [7] [*9] [0->1] [9] [*6] [bksp] [1->9] [oct]"

func parseButtons(b string) []string {
	c, _ := regexp.Compile(`[^a-zA-Z0-9\/>\*\-]+`)
	cb := strings.TrimRight(strings.TrimLeft(c.ReplaceAllString(b, " "), " "), " ")
	bl := strings.Split(cb, " ")
	return bl 
}

func buttonCombos(buttons []string) [][]string {
	combos := [][]string{}
	firstButton := []string{}
	for _, button := range(buttons) {
		if len(button) == 1 || (strings.Contains(button, "->") && button[0] == 48) { // Adds a single digit to end of display
			firstButton = append(firstButton, button)
		}
	}
	for _, fb := range(firstButton) {
		combos = append(combos, []string{fb})
		for _, sb := range(buttons) {
			combos = append(combos, []string{fb, sb})
			for _, tb := range(buttons) {
				combos = append(combos, []string{fb, sb, tb})
			} 
		}
	}
	return combos
}

func pressButton(button string, display string) string {
	if len(button) == 1 { // Adds a single digit to end of display
		return pressDigit(button, display)
	}
	if strings.Contains(button, "->") { // Substitutes B for A in the string
		return rotDigits(button, display)
	}
	if strings.Contains(button, "*") { // Multiplies the value on the display
		return multipDisplay(button, display)
	}
	if strings.Contains(button, "/") {
		return divDisplay(button, display)
	}
	if strings.Contains(button, "oct") {
		return octDisplay(display)
	}
	if strings.Contains(button, "bksp") {
		return bkspDisplay(display)
	}
	return display
}

func pressDigit(d, display string) string {
	if display == "0" {
		return d
	} else {
		return display + d
	}
	return display
}

func rotDigits(button, display string) string {
	return strings.ReplaceAll(display, string(button[0]), string(button[3]))
}

func multipDisplay(button, display string) string {
	idis, _ := strconv.Atoi(display) 
	mul, _ := strconv.Atoi(string(button[1]))
	return strconv.Itoa(idis * mul)
}

func divDisplay(button, display string) string {
	idis, _ := strconv.Atoi(display) 
	div, _ := strconv.Atoi(string(button[1]))
	return strconv.Itoa(idis / div)
}

func octDisplay(display string) string {
	idis, _ := strconv.Atoi(display) 
	return strconv.FormatInt(int64(idis), 8)
}

func bkspDisplay(display string) string {
	if len(display) == 1 {
		return "0"
	}
	return display[:len(display)-1]
}

func calculateTotal(results map[string][]string) int {
	sum := 0
	for k := range(results) {
		display, _ := strconv.Atoi(k)
		sum += display
	}
	return sum
}
