package leaderboard

import (
	"container/heap"
)

// ScoreEntry represents a score and its associated player.
type ScoreEntry struct {
	PlayerID string
	Score    int
}

// TopNMinHeap is a min-heap that stores the top-N high scores with player IDs.
type TopNMinHeap struct {
	scores []ScoreEntry
	maxN   int
}

// Len implements heap.Interface
func (h TopNMinHeap) Len() int { return len(h.scores) }

// Less implements heap.Interface (min-heap)
func (h TopNMinHeap) Less(i, j int) bool { return h.scores[i].Score < h.scores[j].Score }

// Swap implements heap.Interface
func (h TopNMinHeap) Swap(i, j int) {
	h.scores[i], h.scores[j] = h.scores[j], h.scores[i]
}

// Push implements heap.Interface
func (h *TopNMinHeap) Push(x any) {
	h.scores = append(h.scores, x.(ScoreEntry))
}

// Pop implements heap.Interface
func (h *TopNMinHeap) Pop() any {
	old := h.scores
	n := len(old)
	x := old[n-1]
	h.scores = old[:n-1]
	return x
}

// NewTopNMinHeap creates a TopNMinHeap with a specified maximum size.
func NewTopNMinHeap(maxN int) *TopNMinHeap {
	return &TopNMinHeap{
		scores: make([]ScoreEntry, 0, maxN),
		maxN:   maxN,
	}
}

// Add inserts a new score into the heap, maintaining the top-N property.
func (h *TopNMinHeap) Add(playerID string, score int) {
	entry := ScoreEntry{PlayerID: playerID, Score: score}
	if h.Len() < h.maxN {
		heap.Push(h, entry)
	} else if score > h.scores[0].Score {
		h.scores[0] = entry
		heap.Fix(h, 0)
	}
}
