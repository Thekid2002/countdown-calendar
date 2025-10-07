package main

import "time"

type Event struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Time     time.Time `json:"time"`
	Favorite bool      `json:"favorite"`
}
