package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go57/metric"
	"example.com/go57/aggregator"
)

func main() {
	v := metric.MetricPoint{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := aggregator.Process(context.Background(), []metric.MetricPoint{v}, func(got metric.MetricPoint) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
