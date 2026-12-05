package main

import (
	"container/heap"
	"fmt"
	"math"
)

func main() {
	n := 3
	edges := [][]int{{0, 1, 1}, {1, 2, 1}, {0, 2, 3}}
	labels := "aab"
	k := 1
	fmt.Println(shortestPath(n, edges, labels, k))
}

type edge struct {
	to, w int
}

// 状态: (节点, 当前连续同标签的节点数)，标签可由节点直接推出，无需入状态
type state struct {
	node, cnt, d int
}

type minHeap []state

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].d < h[j].d }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(state)) }
func (h *minHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

func shortestPath(n int, edges [][]int, labels string, k int) int {
	if n == 0 || k <= 0 {
		return -1
	}
	if k > n {
		k = n
	}

	g := make([][]edge, n)
	for _, e := range edges {
		g[e[0]] = append(g[e[0]], edge{to: e[1], w: e[2]})
	}

	// dist[node][cnt]: 到达 node 且末尾连续同标签节点数为 cnt 时的最短距离
	dist := make([][]int, n)
	for i := range dist {
		dist[i] = make([]int, k+1)
		for j := range dist[i] {
			dist[i][j] = math.MaxInt
		}
	}
	dist[0][1] = 0

	h := &minHeap{{node: 0, cnt: 1, d: 0}}
	heap.Init(h)

	for h.Len() > 0 {
		cur := heap.Pop(h).(state)
		if cur.d > dist[cur.node][cur.cnt] {
			continue
		}
		for _, e := range g[cur.node] {
			cnt := 1
			if labels[e.to] == labels[cur.node] {
				cnt = cur.cnt + 1
			}
			if cnt > k {
				continue
			}
			nd := cur.d + e.w
			if nd < dist[e.to][cnt] {
				dist[e.to][cnt] = nd
				heap.Push(h, state{node: e.to, cnt: cnt, d: nd})
			}
		}
	}

	ans := math.MaxInt
	for c := 1; c <= k; c++ {
		if dist[n-1][c] < ans {
			ans = dist[n-1][c]
		}
	}
	if ans == math.MaxInt {
		return -1
	}
	return ans
}
