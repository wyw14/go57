package aggregator

import (
	"context"
	"example.com/go57/metric"
)

func Process(ctx context.Context, values []metric.MetricPoint, deliver func(metric.MetricPoint) error) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		select { case <-ctx.Done(): return ctx.Err(); default: }
		if _, ok := seen[value.ID]; ok { continue }
		seen[value.ID] = struct{}{}
		if err := metric.Validate(value); err != nil { return err }
		if err := deliver(value.Clone()); err != nil { return err }
	}
	return nil
}
