package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"./leaderboard"
)

func main() {
	const (
		numShards   = 8
		topN        = 10
		numPlayers  = 50
		numUpdates  = 200
		updateDelay = 10 * time.Millisecond
	)

	lb := leaderboard.NewLeaderboard(numShards, topN)

	var wg sync.WaitGroup

	// Spawn concurrent score updates
	for i := 0; i < numPlayers; i++ {
		wg.Add(1)
		playerID := fmt.Sprintf("player%02d", i)
		go func(pid string) {
			defer wg.Done()
			for j := 0; j < numUpdates; j++ {
				score := rand.Intn(50000)
				lb.AddScore(pid, score)
				time.Sleep(updateDelay)
			}
		}(playerID)
	}

	// Spawn a goroutine to print live top-N periodically
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				top := lb.Top()
				fmt.Println("Top Scores:")
				for i, entry := range top {
					fmt.Printf("%2d: %s = %d\n", i+1, entry.PlayerID, entry.Score)
				}
				fmt.Println("-----")
			case <-done:
				return
			}
		}
	}()

	// Wait for all updates to finish
	wg.Wait()
	close(done)

	// Print final top-N
	fmt.Println("Final Top Scores:")
	top := lb.Top()
	for i, entry := range top {
		fmt.Printf("%2d: %s = %d\n", i+1, entry.PlayerID, entry.Score)
	}
}
