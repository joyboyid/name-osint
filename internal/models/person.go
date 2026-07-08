package models

type PersonQuery struct {
	Name    string
	City    string
	Company string
	Country string
}

func (q PersonQuery) BuildSearchTerms() string {
	terms := q.Name
	if q.City != "" {
		terms += " " + q.City
	}
	if q.Company != "" {
		terms += " " + q.Company
	}
	if q.Country != "" {
		terms += " " + q.Country
	}
	return terms
}