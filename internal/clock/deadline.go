package clock

import "time"

type Deadline struct{ At time.Time }

func NewDeadline(c Clock, duration time.Duration) Deadline {
	return Deadline{At: c.Now().Add(duration)}
}
func (d Deadline) Expired(c Clock) bool { return !c.Now().Before(d.At) }
func (d Deadline) Remaining(c Clock) time.Duration {
	remaining := time.Until(d.At)
	if c != nil {
		remaining = d.At.Sub(c.Now())
	}
	if remaining < 0 {
		return 0
	}
	return remaining
}
func (d Deadline) Extend(c Clock, duration time.Duration) Deadline {
	base := d.At
	if base.Before(c.Now()) {
		base = c.Now()
	}
	return Deadline{At: base.Add(duration)}
}
func (d Deadline) Before(other Deadline) bool { return d.At.Before(other.At) }
func (d Deadline) After(other Deadline) bool  { return d.At.After(other.At) }
func (d Deadline) Equal(other Deadline) bool  { return d.At.Equal(other.At) }
func (d Deadline) String() string             { return d.At.UTC().Format(time.RFC3339) }

func NextMinute(c Clock) time.Time { now := c.Now(); return now.Truncate(time.Minute).Add(time.Minute) }
func StartOfDay(c Clock) time.Time {
	value := c.Now()
	y, m, d := value.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, value.Location())
}
func SameUTCDate(left, right time.Time) bool {
	ly, lm, ld := left.UTC().Date()
	ry, rm, rd := right.UTC().Date()
	return ly == ry && lm == rm && ld == rd
}
