package domain

import "time"

type Notification struct {
	ID        string
	Type      string
	Subject   string
	Body      string
	Metadata  map[string]string
	CreatedAt time.Time
}
