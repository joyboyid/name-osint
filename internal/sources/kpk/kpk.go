package kpk

import (
	"context"
	"time"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
	"github.com/shiroe/osint/internal/sources/lhkpn"
	"github.com/shiroe/osint/internal/sources/putusanma"
)

// Catatan: API KPK tidak terdaftar di DAFTAR-API-LOKAL-INDONESIA (issue #29 ditutup tanpa endpoint).
// Modul ini memakai sumber resmi KPK yang tersedia:
//   - e-LHKPN via Kawalharta (data elhkpn.kpk.go.id)
//   - Berita/kasus via pencarian site:kpk.go.id

type Lookup struct {
	cfg      config.KPKConfig
	lhkpn    *lhkpn.Source
	berita   *BeritaClient
	putusan  *putusanma.Client
}

func New(cfg config.KPKConfig, lhkpnCfg config.LHKPNConfig, putusanCfg config.PutusanMAConfig, serperCfg config.SerperConfig) *Lookup {
	max := cfg.MaxResults
	if max <= 0 {
		max = 10
	}
	return &Lookup{
		cfg:     cfg,
		lhkpn:   lhkpn.New(lhkpnCfg, serperCfg),
		berita:  NewBeritaClient(serperCfg, max),
		putusan: putusanma.New(putusanCfg, serperCfg),
	}
}

func (l *Lookup) Search(ctx context.Context, query models.PersonQuery) (*models.KPKReport, error) {
	start := time.Now()
	report := &models.KPKReport{Query: query}

	max := l.cfg.MaxResults
	if max <= 0 {
		max = 10
	}

	if l.cfg.LHKPN && l.lhkpn.Available() {
		results, err := l.lhkpn.Search(ctx, query)
		if err != nil {
			return nil, err
		}
		report.LHKPN = results
	}

	if l.cfg.Berita {
		cases, err := l.berita.Search(ctx, query.Name)
		if err == nil {
			report.Cases = cases
		}
	}

	if l.cfg.Putusan && l.putusan != nil {
		putusan, err := l.putusan.Search(ctx, query.Name)
		if err == nil {
			report.Putusan = putusan
		}
	}

	report.Duration = time.Since(start)
	return report, nil
}

func (l *Lookup) Info() models.SourceInfo {
	return models.SourceInfo{
		Name:      "kpk",
		Enabled:   l.cfg.Enabled,
		Available: true,
		Note:      "KPK: LHKPN + berita kasus + putusan MA",
	}
}