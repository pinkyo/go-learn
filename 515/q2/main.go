package main

func main() {
}

func minPenalty(period int, lights []int, arrivalTime []int) int {
	for i, t := range arrivalTime {
		arrivalTime[i] = t % period
	}
	maxLights := 0
	for _, light := range lights {
		if light > maxLights {
			maxLights = light
		}
	}
	ans := 0
	for _, t := range arrivalTime {
		if t >= maxLights {
			if ans < period-t {
				ans = period - t
			}
		}
	}

	return ans
}
