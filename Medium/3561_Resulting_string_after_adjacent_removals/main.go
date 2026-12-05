// https://leetcode.com/problems/resulting-string-after-adjacent-removals/
package main

func resultingString(s string) string {
	res := make([]byte, 0, len(s))

	is_adj := func(a, b byte) bool {
		diff := int(a) - int(b)
		return diff == 1 || diff == 25 || diff == -1 || diff == -25
	}

	for i := range s {
		if n := len(res); n > 0 && is_adj(res[n-1], s[i]) {
			res = res[:n-1]
			continue
		}
		res = append(res, s[i])
	}
	return string(res)
}

func main() {}
