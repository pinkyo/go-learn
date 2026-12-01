package main

func main() {
}

func assignUmbrella(rain []int) []string {
	ans := make([]string, len(rain))
	aliceCnt, bobCnt := 0, 0
	for i, isRain := range rain {
		if isRain == 0 {
			ans[i] = "None"
			continue
		}
		if i+1 < len(rain) && isRain == rain[i+1] && aliceCnt <= bobCnt {
			ans[i] = "Alice"
			aliceCnt++
		} else {
			ans[i] = "Bob"
			bobCnt++
		}
	}
	return ans
}
