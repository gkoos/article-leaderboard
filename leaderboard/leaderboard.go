package leaderboard

import (
	"hash/fnv"
	"sync"
)

// Shard represents a portion of the leaderboard
// It maintains a top-N min-heap of high scores
type shard struct {
	mu   sync.RWMutex
	topN *TopNMinHeap
}

type Leaderboard struct {
	shards []*shard
	n      int // global top-N size
}

// AddScore adds a new score to the shard's top-N heap.
func (s *shard) AddScore(playerID string, score int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.topN.Add(playerID, score)
}

// Top returns a snapshot of the top-N scores for this shard.
func (s *shard) Top() []ScoreEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Return a copy to avoid exposing internal slice
	top := make([]ScoreEntry, len(s.topN.scores))
	copy(top, s.topN.scores)
	return top
}

// NewLeaderboard creates a sharded leaderboard with `numShards` shards and global top-N size `n`.
func NewLeaderboard(numShards, n int) *Leaderboard {
	lb := &Leaderboard{
		shards: make([]*shard, numShards),
		n:      n,
	}

	for i := 0; i < numShards; i++ {
		lb.shards[i] = &shard{
			topN: NewTopNMinHeap(n),
		}
	}

	return lb
}

// getShard returns the shard for a given playerID.
func (lb *Leaderboard) getShard(playerID string) *shard {
	h := fnv.New32a()
	h.Write([]byte(playerID))
	idx := int(h.Sum32()) % len(lb.shards)
	return lb.shards[idx]
}

// AddScore adds a new score to the appropriate shard.
func (lb *Leaderboard) AddScore(playerID string, score int) {
	s := lb.getShard(playerID)
	s.AddScore(playerID, score)
}

// Top returns the global top-N across all shards.
func (lb *Leaderboard) Top() []ScoreEntry {
	// Temporary heap to compute global top-N
	globalHeap := NewTopNMinHeap(lb.n)

	for _, s := range lb.shards {
		shardTop := s.Top() // thread-safe snapshot
		for _, entry := range shardTop {
			globalHeap.Add(entry.PlayerID, entry.Score)
		}
	}

	// Copy to slice
	top := make([]ScoreEntry, len(globalHeap.scores))
	copy(top, globalHeap.scores)

	// Sort descending (highest score first)
	for i, j := 0, len(top)-1; i < j; i, j = i+1, j-1 {
		top[i], top[j] = top[j], top[i]
	}

	return top
}
