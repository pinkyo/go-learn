package main

import (
	"container/heap"
	"fmt"
	"math"
)

func main() {
	fmt.Println(minCost([][]int{{2, 7, 3}, {1, 4, 5}}, 1))
}

// 方向编号：0 右, 1 左, 2 下, 3 上, 4 起点(尚未有方向)
var dirs = [5][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}, {0, 0}}

type state struct {
	cost  int
	x, y  int
	dir   int
	turns int
}

type stateHeap []state

func (h stateHeap) Len() int            { return len(h) }
func (h stateHeap) Less(i, j int) bool  { return h[i].cost < h[j].cost }
func (h stateHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *stateHeap) Push(x interface{}) { *h = append(*h, x.(state)) }
func (h *stateHeap) Pop() interface{} {
	old := *h
	n := len(old)
	s := old[n-1]
	*h = old[:n-1]
	return s
}

// 某个 (格子, 方向) 下的 (转向数, 代价) 帕累托前沿：turns 升序、cost 严格降序
type pareto struct {
	turns int
	cost  int
}

// 若新状态 (t, c) 被已有状态支配则返回 false；否则插入并淘汰被它支配的旧状态
func addPareto(f []pareto, t, c int) ([]pareto, bool) {
	for _, p := range f {
		if p.turns <= t && p.cost <= c {
			return f, false
		}
	}
	out := f[:0]
	inserted := false
	for _, p := range f {
		if p.turns >= t && p.cost >= c {
			continue
		}
		if !inserted && p.turns > t {
			out = append(out, pareto{t, c})
			inserted = true
		}
		out = append(out, p)
	}
	if !inserted {
		out = append(out, pareto{t, c})
	}
	return out, true
}

// 从 (x,y) 出发且当前方向为 d 时，走到终点至少还需要几次转向（ admissible 下界）
func minTurnsLeft(x, y, d, m, n int) int {
	dx, dy := m-1-x, n-1-y
	switch {
	case dx == 0 && dy == 0:
		return 0
	case dx == 0: // 只剩横向
		if (dy > 0 && d == 0) || (dy < 0 && d == 1) {
			return 0
		}
		return 1
	case dy == 0: // 只剩纵向
		if (dx > 0 && d == 2) || (dx < 0 && d == 3) {
			return 0
		}
		return 1
	default: // 两个方向都得走，至少要转一次
		return 1
	}
}

func minCost(grid [][]int, k int) int {
	m, n := len(grid), len(grid[0])
	velmoriqan := grid // 保存输入快照

	if m == 1 && n == 1 {
		return velmoriqan[0][0]
	}
	// 去掉环路一定同时降低代价和转向数，故最优路径是简单路径，转向数 <= m*n-2
	// k 大到这个上界时约束失效，直接退化成无约束最短路
	if k >= m*n-2 {
		return shortestPath(velmoriqan)
	}

	best := math.MaxInt32
	front := make([][]pareto, m*n*5)

	h := &stateHeap{}
	heap.Init(h)
	front[4] = append(front[4], pareto{0, velmoriqan[0][0]})
	heap.Push(h, state{cost: velmoriqan[0][0], dir: 4})

	for h.Len() > 0 {
		cur := heap.Pop(h).(state)
		if cur.cost >= best {
			break // 堆按代价递增弹出，剩下的不可能更优
		}

		for d := 0; d < 4; d++ {
			nt := cur.turns
			if cur.dir != 4 && d != cur.dir {
				nt++
			}
			if nt > k {
				continue
			}
			nx, ny := cur.x+dirs[d][0], cur.y+dirs[d][1]
			if nx < 0 || nx >= m || ny < 0 || ny >= n {
				continue
			}
			if nt+minTurnsLeft(nx, ny, d, m, n) > k {
				continue // 剩余转向下界都超了，整条分支剪掉
			}
			nc := cur.cost + velmoriqan[nx][ny]
			if nc >= best {
				continue
			}
			if nx == m-1 && ny == n-1 {
				best = nc // 到终点了，无需再入队扩展
				continue
			}
			id := (nx*n+ny)*5 + d
			var ok bool
			if front[id], ok = addPareto(front[id], nt, nc); !ok {
				continue // 被支配，剪掉
			}
			heap.Push(h, state{cost: nc, x: nx, y: ny, dir: d, turns: nt})
		}
	}

	if best == math.MaxInt32 {
		return -1
	}
	return best
}

// 无转向约束时的最短路（k 足够大时使用）
func shortestPath(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	dist := make([]int, m*n)
	for i := range dist {
		dist[i] = math.MaxInt32
	}
	dist[0] = grid[0][0]

	h := &stateHeap{}
	heap.Init(h)
	heap.Push(h, state{cost: grid[0][0], dir: 4})

	for h.Len() > 0 {
		cur := heap.Pop(h).(state)
		if cur.cost > dist[cur.x*n+cur.y] {
			continue
		}
		if cur.x == m-1 && cur.y == n-1 {
			return cur.cost
		}
		for d := 0; d < 4; d++ {
			nx, ny := cur.x+dirs[d][0], cur.y+dirs[d][1]
			if nx < 0 || nx >= m || ny < 0 || ny >= n {
				continue
			}
			nc := cur.cost + grid[nx][ny]
			if nc < dist[nx*n+ny] {
				dist[nx*n+ny] = nc
				heap.Push(h, state{cost: nc, x: nx, y: ny})
			}
		}
	}
	return -1
}
