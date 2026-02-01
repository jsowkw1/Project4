package worker

import (
	"fmt"
	"time"
)

type MatchUpdate struct {
	MatchID int
	Status  string
}

func StartMatchWorker(updates chan MatchUpdate) {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			update := MatchUpdate{
				MatchID: 1,
				Status:  "LIVE",
			}
			fmt.Println("Worker: match status updated")
			updates <- update
		}
	}()
}
