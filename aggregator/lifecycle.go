package aggregator

import (
	"time"
	"example.com/go57/series"
)

func Expire(store *series.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
