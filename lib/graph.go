package lib

type csr[T any] struct {
	start []int
	elist []T
}

type Pair[S, T any] struct {
	first  S
	second T
}

func (p *Pair[S, T]) Unpack() (S, T) {
	return p.first, p.second
}

func newcsr[T any](n int, edges []Pair[int, T]) *csr[T] {
	start := make([]int, n+1)
	elist := make([]T, len(edges))
	for _, e := range edges {
		start[e.first+1]++
	}
	for i := 1; i < len(start); i++ {
		start[i] += start[i-1]
	}
	counter := make([]int, n+1)
	copy(counter, start)
	for _, e := range edges {
		elist[counter[e.first]] = e.second
		counter[e.first]++
	}
	return &csr[T]{start, elist}
}

func (g *csr[T]) edges(u int) []T {
	return g.elist[g.start[u]:g.start[u+1]]
}

type S[T Ordered] struct {
	weight T
	dir    int
}

func (s S[T]) Less(other S[T]) bool {
	return s.weight < other.weight
}

type DijkstraGraph[T Ordered] struct {
	edges []Pair[int, S[T]]
	n     int
}

func NewDijkstraGraph[T Ordered](n, m int) *DijkstraGraph[T] {
	return &DijkstraGraph[T]{
		make([]Pair[int, S[T]], 0, m),
		n,
	}
}

// Amortized O(1) Add directed edge to graph
func (dg *DijkstraGraph[T]) AddEdge(a, b int, weight T) {
	dg.edges = append(dg.edges, Pair[int, S[T]]{a, S[T]{weight, b}})
}

func (dg *DijkstraGraph[T]) AddUndirectedEdge(a, b int, weight T) {
	dg.edges = append(dg.edges, Pair[int, S[T]]{a, S[T]{weight, b}})
	dg.edges = append(dg.edges, Pair[int, S[T]]{b, S[T]{weight, a}})
}

// O((N+M)log(N)) for getting shortest path using dijkstra
func (dg *DijkstraGraph[T]) Solve(start int) []T {
	dist := make([]T, dg.n)
	for i := range dist {
		dist[i] = -1
	}

	csr := newcsr(dg.n, dg.edges)

	pq := NewPriorityQueue[S[T]](dg.n)
	dist[start] = 0
	pq.Push(S[T]{0, start})
	for pq.Len() > 0 {
		s := pq.Pop()
		if s.weight > dist[s.dir] {
			continue
		}
		for _, nxt := range csr.edges(s.dir) {
			if dist[nxt.dir] <= s.weight+nxt.weight && dist[nxt.dir] != -1 {
				continue
			}
			dist[nxt.dir] = s.weight + nxt.weight
			pq.Push(S[T]{s.weight + nxt.weight, nxt.dir})
		}
	}
	return dist
}

// O((N+M)log(N)) for getting shortest path using dijkstra
func (dg *DijkstraGraph[T]) SolveWithPrev(start int) ([]T, []int) {
	dist := make([]T, dg.n)
	prev := make([]int, dg.n)
	for i := range dist {
		dist[i] = -1
		prev[i] = -1
	}

	csr := newcsr(dg.n, dg.edges)

	pq := NewPriorityQueue[S[T]](dg.n)
	dist[start] = 0
	pq.Push(S[T]{0, start})
	for pq.Len() > 0 {
		s := pq.Pop()
		if s.weight > dist[s.dir] {
			continue
		}
		for _, nxt := range csr.edges(s.dir) {
			if dist[nxt.dir] <= s.weight+nxt.weight && dist[nxt.dir] != -1 {
				continue
			}
			dist[nxt.dir] = s.weight + nxt.weight
			prev[nxt.dir] = s.dir
			pq.Push(S[T]{s.weight + nxt.weight, nxt.dir})
		}
	}
	return dist, prev
}

type SCCGraph struct {
	n     int
	edges []Pair[int, int]
}

/*
N: Number of vertex
M: Number of Edges
*/
func NewSCCGraph(N int, M ...int) *SCCGraph {
	cap := 64
	if len(M) != 0 {
		cap = M[0]
	}
	return &SCCGraph{
		N, make([]Pair[int, int], 0, cap),
	}
}

// O(1) if M is set else amortized O(1)
func (scc *SCCGraph) AddEdge(a, b int) {
	scc.edges = append(scc.edges, Pair[int, int]{a, b})
}

// O(N+M) SCC Decomposition
func (scc *SCCGraph) Decomposition() *Pair[int, []int] {
	g := newcsr(scc.n, scc.edges)
	now_ord, group_num := 0, 0
	vis := make([]int, 0, scc.n)
	low := make([]int, scc.n)
	ord := make([]int, scc.n)
	for i := range ord {
		ord[i] = -1
	}
	ids := make([]int, scc.n)
	var dfs func(v int)
	dfs = func(v int) {
		ord[v] = now_ord
		now_ord++
		low[v] = ord[v]
		vis = append(vis, v)
		for _, to := range g.edges(v) {
			if ord[to] == -1 {
				dfs(to)
				low[v] = min(low[v], low[to])
			} else {
				low[v] = min(low[v], ord[to])
			}
		}
		if low[v] == ord[v] {
			for {
				u := vis[len(vis)-1]
				vis = vis[:(len(vis) - 1)]
				ord[u] = scc.n
				ids[u] = group_num
				if u == v {
					break
				}
			}
			group_num++
		}
	}
	for i := range ord {
		if ord[i] == -1 {
			dfs(i)
		}
	}
	for i := range ids {
		ids[i] = group_num - 1 - ids[i]
	}
	return &Pair[int, []int]{group_num, ids}
}

func (scc *SCCGraph) NewGraph() [][]int {
	group_num, ids := scc.Decomposition().Unpack()
	counts := make([]int, group_num)
	for _, x := range ids {
		counts[x]++
	}
	groups := make([][]int, group_num)
	for i := range groups {
		groups[i] = make([]int, 0, counts[i])
	}
	for i := range ids {
		groups[ids[i]] = append(groups[ids[i]], i)
	}
	return groups
}
