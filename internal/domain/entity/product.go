package entity

import "time"

type Product struct {
	ID          string
	Name        string
	Code        string
	Description string

	CreatedAt time.Time
	UpdatedAt time.Time
}
