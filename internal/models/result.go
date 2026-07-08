package models

import "time"

type Result struct {
	Title       string
	URL         string
	Snippet     string
	Source      string
	Platform    string
	PublishedAt *time.Time
	Score       float64
	MatchedOn   []string
	LowConf     bool
	LHKPN       *LHKPNInfo
}

type SearchReport struct {
	Query      PersonQuery
	Results    []Result
	SourcesHit []string
	Duration   time.Duration
	TotalFound int
	LowConf    int
}