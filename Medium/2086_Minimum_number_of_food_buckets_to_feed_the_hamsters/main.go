// https://leetcode.com/problems/minimum-number-of-food-buckets-to-feed-the-hamsters/
package main

func minimumBuckets(hamsters string) (res int) {
	cache := append([]byte{'H'}, append([]byte(hamsters), 'H')...)
	for i := 1; i < len(cache)-1; i++ {
		if cache[i] == 'H' {
			if cache[i-1] == ' ' {
				continue
			}
			if cache[i+1] == '.' {
				cache[i+1] = ' '
			} else if cache[i-1] == '.' {
				cache[i-1] = ' '
			} else {
				return -1
			}
			res++
		}
	}
	return res
}

func main() {}
