package lib

type S struct {
	weight int
	dir    int
}

func (s S) Less(other S) bool {
	return s.weight < other.weight
}

type DijkstraGraph struct {
	edges [][]S
	cnt   int
}

func NewDijkstraGraph(size int) *DijkstraGraph {
	return &DijkstraGraph{
		make([][]S, size),
		0,
	}
}

// Add directed edge to graph
func (dg *DijkstraGraph) AddEdge(a, b, weight int) {
	dg.edges[a] = append(dg.edges[a], S{weight, b})
	dg.cnt++
}

func (dg *DijkstraGraph) AddUndirectedEdge(a, b, weight int) {
	dg.edges[a] = append(dg.edges[a], S{weight, b})
	dg.edges[b] = append(dg.edges[b], S{weight, a})
	dg.cnt++
}

func (dg *DijkstraGraph) Solve(start int) []int {
	dist := make([]int, len(dg.edges))
	for i := range dist {
		dist[i] = 1 << 62
	}

	pq := NewPriorityQueue[S](len(dg.edges) + dg.cnt)
	dist[start] = 0
	pq.Push(S{0, start})
	for pq.Len() > 0 {
		s := pq.Pop()
		if s.weight > dist[s.dir] {
			continue
		}
		for _, nxt := range dg.edges[s.dir] {
			if dist[nxt.dir] <= s.weight+nxt.weight {
				continue
			}
			dist[nxt.dir] = s.weight + nxt.weight
			pq.Push(S{s.weight + nxt.weight, nxt.dir})
		}
	}
	return dist
}

type SCCGraph struct {
}
