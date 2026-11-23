package main

import (
	"container/heap"
	"fmt"
)

func main() {
	n := 4
	edges := [][]int{{0, 1, 2}, {1, 0, 1}, {1, 2, 1}, {2, 3, 1}, {3, 2, 1}}
	requiredSignals := []int{3, 1, 2, 1}

	fmt.Println(earliestActivationTimes(n, edges, requiredSignals))
}

func earliestActivationTimes(n int, edges [][]int, requiredSignals []int) []int64 {
	ans := make([]int64, n)
	for i := 0; i < n; i++ {
		ans[i] = -1
	}
	signalMap := make(map[int][][]int)
	for _, edge := range edges {
		signalMap[edge[0]] = append(signalMap[edge[0]], edge)
	}
	requiredSignals[0] = 0
	queue := make(priorityQueue, 0)
	queue = append(queue, []int{0, 0})
	heap.Init(&queue)
	for len(queue) > 0 {
		cur := heap.Pop(&queue).([]int)
		if ans[cur[0]] != -1 {
			continue
		}
		requiredSignals[cur[0]]--
		if requiredSignals[cur[0]] <= 0 {
			ans[cur[0]] = int64(cur[1])
		} else {
			continue
		}
		if _, ok := signalMap[cur[0]]; ok {
			for _, edge := range signalMap[cur[0]] {
				if ans[edge[1]] == -1 {
					heap.Push(&queue, []int{edge[1], cur[1] + edge[2]})
				}
			}
		}
	}
	return ans
}

type priorityQueue [][]int

func (pq priorityQueue) Len() int { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool {
	return pq[i][1] < pq[j][1]
}

func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *priorityQueue) Push(x any) {
	*pq = append(*pq, x.([]int))
}

func (pq *priorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*pq = old[0 : n-1]
	return item
}
