// https://leetcode.com/problems/traffic-signal-color/
package main

func trafficSignal(timer int) string {
	switch timer {
	case 0:
		return "Green"
	case 30:
		return "Orange"
	default:
		if timer > 30 && timer <= 90 {
			return "Red"
		}
		return "Invalid"
	}
}

func main() {}
