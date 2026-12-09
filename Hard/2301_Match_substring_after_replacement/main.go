// https://leetcode.com/problems/match-substring-after-replacement/
package main

func matchReplacement(s string, sub string, mappings [][]byte) bool {
	sub_re := make([]map[byte]struct{}, len(sub))
	{
		var cache [127][]byte
		for _, m := range mappings {
			cache[m[0]] = append(cache[m[0]], m[1])
		}
		for i := range sub {
			sub_re[i] = map[byte]struct{}{sub[i]: {}}
			for _, b := range cache[sub[i]] {
				sub_re[i][b] = struct{}{}
			}
		}
	}

outer:
	for i := 0; i <= len(s)-len(sub); i++ {
		for j := range sub {
			if _, found := sub_re[j][s[i+j]]; !found {
				continue outer
			}
		}
		return true
	}
	return false
}

func main() {}
