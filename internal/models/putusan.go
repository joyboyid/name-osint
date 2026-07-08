package models

import "time"

type PutusanInfo struct {
	Title      string
	CaseNumber string
	Court      string
	URL        string
	Snippet    string
	Date       string
	Source     string
}

type PutusanReport struct {
	Query    PersonQuery
	Results  []PutusanInfo
	Duration time.Duration
}

type KPKStatItem struct {
	Label    string
	Value    string
	URL      string
	Category string
}

type KPKStatReport struct {
	Highlights []KPKStatItem
	Categories []KPKStatItem
	SourceURL  string
	FetchedAt  time.Time
}