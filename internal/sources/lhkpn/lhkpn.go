package lhkpn

import (
	"context"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
)

type Source struct {
	cfg        config.LHKPNConfig
	kawalharta *KawalhartaClient
	client     *Client
}

func New(cfg config.LHKPNConfig, _ config.SerperConfig) *Source {
	return &Source{
		cfg:        cfg,
		kawalharta: NewKawalhartaClient(),
		client:     NewClient(),
	}
}

func (s *Source) Name() string { return "lhkpn" }

func (s *Source) Available() bool { return true }

func (s *Source) Info() models.SourceInfo {
	return models.SourceInfo{
		Name:      s.Name(),
		Enabled:   s.cfg.Enabled,
		Available: true,
		Note:      "LHKPN KPK via Kawalharta (data resmi e-LHKPN)",
	}
}

func (s *Source) Search(ctx context.Context, query models.PersonQuery) ([]models.Result, error) {
	if !s.cfg.Enabled {
		return nil, nil
	}

	var results []models.Result

	if s.cfg.RecaptchaToken != "" {
		body, err := s.client.Search(ctx, query.Name, query.Company, "", s.cfg.RecaptchaToken)
		if err == nil {
			results = append(results, s.fromDirect(body)...)
		}
	}

	if len(results) == 0 {
		kh, err := s.kawalharta.Search(ctx, query.Name, query.Company)
		if err != nil {
			return nil, err
		}
		results = append(results, kh...)
	}

	max := s.cfg.MaxResults
	if max <= 0 {
		max = 10
	}
	if len(results) > max {
		results = results[:max]
	}

	return results, nil
}

func (s *Source) fromDirect(body string) []models.Result {
	infos := parseTableRows(body)
	out := make([]models.Result, 0, len(infos))
	for _, info := range infos {
		out = append(out, infoToResult(info, "lhkpn-kpk"))
	}
	return out
}