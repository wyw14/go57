package metric

import "errors"

var ErrInvalid = errors.New("invalid histogram value")

func Validate(e MetricPoint) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority < 0 { return ErrInvalid }
	return nil
}
