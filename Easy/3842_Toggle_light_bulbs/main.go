// https://leetcode.com/problems/toggle-light-bulbs/
package main

func toggleLightBulbs(bulbs []int) []int {
	var cache [101]bool
	for _, bulb := range bulbs {
		cache[bulb] = !cache[bulb]
	}
	bulbs = bulbs[:0]
	for i := range cache {
		if cache[i] {
			bulbs = append(bulbs, i)
		}
	}
	return bulbs
}

func main() {}
