package domain

import "time"

type Discount struct {
	ProductID string
	Percent   string // decimal percentage e.g. "10.5" for 10.5%
	StartDate time.Time
	EndDate   time.Time
	CreatedAt time.Time
}

func (d *Discount) IsValidAt(t time.Time) bool {
	return !t.Before(d.StartDate) && t.Before(d.EndDate)
}
