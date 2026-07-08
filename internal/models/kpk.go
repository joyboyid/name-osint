package models

import "time"

type KPKReport struct {
	Query    PersonQuery
	LHKPN    []Result
	Cases    []Result
	Putusan  []PutusanInfo
	Duration time.Duration
}