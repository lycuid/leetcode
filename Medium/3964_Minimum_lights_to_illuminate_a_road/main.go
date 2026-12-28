// https://leetcode.com/problems/minimum-lights-to-illuminate-a-road/
package main

func minLights(lights []int) (res int) {
	var run int
	for i := range lights {
		if run--; lights[i] != 0 {
			run = max(run, lights[i])
		}
		lights[i] = run
	}
	lights = append(lights, 0)
	for i := len(lights) - 2; i >= 0; i-- {
		if lights[i] >= 0 || lights[i+1] > 0 {
			lights[i] = max(lights[i], lights[i+1]-1)
			continue
		}
		res += ((-lights[i] - 1) / 3) + 1
		i -= -lights[i]
	}
	return res
}

func main() {}
