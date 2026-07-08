package models

import "time"

type UsernameMatch struct {
	Site     string
	URL      string
	Status   string
	FullName string
	Details  string
	Tags     []string
}

type UsernameReport struct {
	Username string
	Matches  []UsernameMatch
	Total    int
	Duration time.Duration
	Source   string
}