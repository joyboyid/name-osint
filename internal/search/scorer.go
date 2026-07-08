package search

import (
	"strings"

	"github.com/shiroe/osint/internal/models"
)

type Scorer struct {
	minScore float64
}

func NewScorer(minScore float64) *Scorer {
	return &Scorer{minScore: minScore}
}

func (s *Scorer) Score(query models.PersonQuery, results []models.Result) []models.Result {
	nameLower := strings.ToLower(query.Name)
	cityLower := strings.ToLower(query.City)
	companyLower := strings.ToLower(query.Company)

	for i := range results {
		r := &results[i]
		r.Score = 0
		r.MatchedOn = nil

		titleLower := strings.ToLower(r.Title)
		snippetLower := strings.ToLower(r.Snippet)
		combined := titleLower + " " + snippetLower

		if strings.Contains(titleLower, nameLower) {
			r.Score += 0.40
			r.MatchedOn = append(r.MatchedOn, "name:title")
		} else if strings.Contains(snippetLower, nameLower) {
			r.Score += 0.20
			r.MatchedOn = append(r.MatchedOn, "name:snippet")
		}

		if cityLower != "" && strings.Contains(combined, cityLower) {
			r.Score += 0.15
			r.MatchedOn = append(r.MatchedOn, "city")
		}

		if companyLower != "" && strings.Contains(combined, companyLower) {
			r.Score += 0.15
			r.MatchedOn = append(r.MatchedOn, "company")
		}

		switch r.Platform {
		case "lhkpn":
			r.Score += 0.20
			r.MatchedOn = append(r.MatchedOn, "lhkpn")
			if r.LHKPN != nil && r.LHKPN.TotalWealth != "" {
				r.Score += 0.10
				r.MatchedOn = append(r.MatchedOn, "wealth")
			}
		case "linkedin", "github", "gitlab":
			r.Score += 0.10
		case "news":
			r.Score += 0.05
		}

		if r.Score > 1.0 {
			r.Score = 1.0
		}

		r.LowConf = r.Score < s.minScore
	}

	return sortByScore(results)
}

func sortByScore(results []models.Result) []models.Result {
	sorted := make([]models.Result, len(results))
	copy(sorted, results)

	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Score > sorted[i].Score {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	return sorted
}