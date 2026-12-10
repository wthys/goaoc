package pathfinding

import (
	"container/heap"
	"slices"
)

type (
	// HeuristicFunc estimates the remaining cost from node to the nearest goal.
	// It must never overestimate (admissible) for the search to return optimal paths.
	// It is used by the ExitFunc-based methods of AStar.
	HeuristicFunc[T comparable] func(node T) int

	// GoalHeuristicFunc estimates the remaining cost from node to the goal node.
	// It must never overestimate (admissible) for the search to return optimal paths.
	// It is used by the node-goal methods of AStar.
	GoalHeuristicFunc[T comparable] func(node, goal T) int

	// IdFunc maps a node to an integer id.
	// The id must be unique per node and stable for the lifetime of the searcher.
	// Ids may be sparse or negative.
	IdFunc[T comparable] func(node T) int

	// AStar finds shortest paths from a fixed start node using the A* algorithm.
	// Every call runs an independent search, so calls share no state.
	// If no path exists, paths are nil and lengths are -1.
	AStar[T comparable] interface {
		// ShortestPath returns the shortest path from the start to the nearest node
		// satisfying goal. The path includes both ends. It returns nil if none exists.
		ShortestPath(goal ExitFunc[T]) []T

		// ShortestPathLength returns the cost of the shortest path from the start
		// to the nearest node satisfying goal. It returns -1 if none exists.
		ShortestPathLength(goal ExitFunc[T]) int

		// ShortestPathFunc calls complete once with the path found by ShortestPath.
		// It does not call complete if no path exists.
		ShortestPathFunc(goal ExitFunc[T], complete PathConsumer[T])

		// ShortestPathTo returns the shortest path from the start to the goal node.
		// The path includes both ends. It returns nil if none exists.
		ShortestPathTo(goal T) []T

		// ShortestPathLengthTo returns the cost of the shortest path from the start
		// to the goal node. It returns -1 if none exists.
		ShortestPathLengthTo(goal T) int

		// ShortestPathToFunc calls complete once with the path found by ShortestPathTo.
		// It does not call complete if no path exists.
		ShortestPathToFunc(goal T, complete PathConsumer[T])
	}

	// SimpleAStar is the default AStar implementation.
	// Create it with NewSimpleAStar.
	SimpleAStar[T comparable] struct {
		// Start is the node every search begins from.
		Start         T
		neighbours    NeejberFunc[T]
		weight        EdgeWeightFunc[T]
		heuristic     HeuristicFunc[T]
		goalHeuristic GoalHeuristicFunc[T]
		id            IdFunc[T]
	}

	astarItem struct {
		id   int
		g, f int
	}

	astarQueue []astarItem
)

// NewSimpleAStar creates an AStar searcher beginning at start.
//
// The neighbours and weight functions define the graph.
// Edge weights must not be negative.
//
// The heuristic is used by the ExitFunc-based methods.
// The goalHeuristic is used by the node-goal methods.
// A nil heuristic panics when its method family is called.
//
// The id function maps nodes to integer ids, which keeps queue items and path storage small.
// If id is nil, ids are assigned internally for each search.
func NewSimpleAStar[T comparable](
	start T,
	neighbours NeejberFunc[T],
	weight EdgeWeightFunc[T],
	heuristic HeuristicFunc[T],
	goalHeuristic GoalHeuristicFunc[T],
	id IdFunc[T],
) AStar[T] {
	return &SimpleAStar[T]{
		Start:         start,
		neighbours:    neighbours,
		weight:        weight,
		heuristic:     heuristic,
		goalHeuristic: goalHeuristic,
		id:            id,
	}
}

// ShortestPath implements AStar.
func (a *SimpleAStar[T]) ShortestPath(goal ExitFunc[T]) []T {
	path, _ := a.search(goal, a.heuristic)
	return path
}

// ShortestPathLength implements AStar.
func (a *SimpleAStar[T]) ShortestPathLength(goal ExitFunc[T]) int {
	_, length := a.search(goal, a.heuristic)
	return length
}

// ShortestPathFunc implements AStar.
func (a *SimpleAStar[T]) ShortestPathFunc(goal ExitFunc[T], complete PathConsumer[T]) {
	if path, _ := a.search(goal, a.heuristic); path != nil {
		complete(path)
	}
}

// ShortestPathTo implements AStar.
func (a *SimpleAStar[T]) ShortestPathTo(goal T) []T {
	path, _ := a.searchTo(goal)
	return path
}

// ShortestPathLengthTo implements AStar.
func (a *SimpleAStar[T]) ShortestPathLengthTo(goal T) int {
	_, length := a.searchTo(goal)
	return length
}

// ShortestPathToFunc implements AStar.
func (a *SimpleAStar[T]) ShortestPathToFunc(goal T, complete PathConsumer[T]) {
	if path, _ := a.searchTo(goal); path != nil {
		complete(path)
	}
}

func (a *SimpleAStar[T]) searchTo(goal T) ([]T, int) {
	return a.search(
		func(node T) bool { return node == goal },
		func(node T) int { return a.goalHeuristic(node, goal) },
	)
}

// idFunc returns the caller's mapping, or a fresh internal one for this search.
func (a *SimpleAStar[T]) idFunc() IdFunc[T] {
	if a.id != nil {
		return a.id
	}
	ids := map[T]int{}
	return func(node T) int {
		i, ok := ids[node]
		if !ok {
			i = len(ids)
			ids[node] = i
		}
		return i
	}
}

func (a *SimpleAStar[T]) search(goal ExitFunc[T], h HeuristicFunc[T]) ([]T, int) {
	id := a.idFunc()
	startID := id(a.Start)

	nodes := map[int]T{startID: a.Start} // id -> node
	dist := map[int]int{startID: 0}
	prev := map[int]int{} // id -> predecessor id; the start has no entry
	open := &astarQueue{{id: startID, g: 0, f: h(a.Start)}}

	for open.Len() > 0 {
		cur := heap.Pop(open).(astarItem)
		if cur.g > dist[cur.id] {
			continue // stale queue entry
		}
		node := nodes[cur.id]
		if goal(node) {
			return buildPath(prev, nodes, cur.id), cur.g
		}
		for _, next := range a.neighbours(node) {
			nextID := id(next)
			g := cur.g + a.weight(node, next)
			if d, seen := dist[nextID]; seen && g >= d {
				continue
			}
			nodes[nextID] = next
			dist[nextID] = g
			prev[nextID] = cur.id
			heap.Push(open, astarItem{id: nextID, g: g, f: g + h(next)})
		}
	}
	return nil, -1
}

func buildPath[T comparable](prev map[int]int, nodes map[int]T, end int) []T {
	path := []T{nodes[end]}
	for p, ok := prev[end]; ok; p, ok = prev[p] {
		path = append(path, nodes[p])
	}
	slices.Reverse(path)
	return path
}

func (q astarQueue) Len() int           { return len(q) }
func (q astarQueue) Less(i, j int) bool { return q[i].f < q[j].f }
func (q astarQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *astarQueue) Push(x any)        { *q = append(*q, x.(astarItem)) }
func (q *astarQueue) Pop() any {
	old := *q
	item := old[len(old)-1]
	*q = old[:len(old)-1]
	return item
}
