package search

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/shiroe/osint/internal/config"
	"github.com/shiroe/osint/internal/models"
	"github.com/shiroe/osint/internal/sources"
	"github.com/shiroe/osint/internal/sources/duckduckgo"
	"github.com/shiroe/osint/internal/sources/google"
	"github.com/shiroe/osint/internal/sources/lhkpn"
	"github.com/shiroe/osint/internal/sources/rss"
	"github.com/shiroe/osint/internal/sources/searxng"
	"github.com/shiroe/osint/internal/sources/serper"
)

var softSources = map[string]bool{
	"rss":        true,
	"duckduckgo": true,
	"lhkpn":      true,
	"searxng":    true,
}

type Orchestrator struct {
	sources []sources.Source
	scorer  *Scorer
	timeout time.Duration
}

func NewOrchestrator(cfg *config.Config) *Orchestrator {
	var srcs []sources.Source

	if cfg.Sources.Serper.Enabled {
		srcs = append(srcs, serper.New(cfg.Sources.Serper))
	}
	if cfg.Sources.Google.Enabled {
		srcs = append(srcs, google.New(cfg.Sources.Google))
	}
	if cfg.Sources.RSS.Enabled {
		srcs = append(srcs, rss.New(cfg.Sources.RSS))
	}
	if cfg.Sources.DuckDuckGo.Enabled {
		srcs = append(srcs, duckduckgo.New(cfg.Sources.DuckDuckGo))
	}
	if cfg.Sources.SearXNG.Enabled {
		srcs = append(srcs, searxng.New(cfg.Sources.SearXNG))
	}
	if cfg.Sources.LHKPN.Enabled {
		srcs = append(srcs, lhkpn.New(cfg.Sources.LHKPN, cfg.Sources.Serper))
	}

	return &Orchestrator{
		sources: srcs,
		scorer:  NewScorer(cfg.Search.MinScore),
		timeout: cfg.Search.Timeout,
	}
}

func (o *Orchestrator) Sources() []models.SourceInfo {
	infos := make([]models.SourceInfo, 0, len(o.sources))
	for _, s := range o.sources {
		infos = append(infos, s.Info())
	}
	return infos
}

func (o *Orchestrator) Search(ctx context.Context, query models.PersonQuery) (*models.SearchReport, error) {
	start := time.Now()

	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()

	var all []models.Result
	var sourcesHit []string

	g, gctx := errgroup.WithContext(ctx)

	type sourceResult struct {
		name    string
		results []models.Result
	}

	ch := make(chan sourceResult, len(o.sources))

	for _, src := range o.sources {
		src := src
		if !src.Available() {
			continue
		}
		g.Go(func() error {
			results, err := src.Search(gctx, query)
			if err != nil {
				if softSources[src.Name()] {
					ch <- sourceResult{name: src.Name(), results: nil}
					return nil
				}
				return fmt.Errorf("%s: %w", src.Name(), err)
			}
			ch <- sourceResult{name: src.Name(), results: results}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		close(ch)
		return nil, err
	}
	close(ch)

	for sr := range ch {
		if len(sr.results) > 0 {
			sourcesHit = append(sourcesHit, sr.name)
		}
		all = append(all, sr.results...)
	}

	all = Deduplicate(all)
	all = o.scorer.Score(query, all)

	lowConf := 0
	for _, r := range all {
		if r.LowConf {
			lowConf++
		}
	}

	return &models.SearchReport{
		Query:      query,
		Results:    all,
		SourcesHit: sourcesHit,
		Duration:   time.Since(start),
		TotalFound: len(all),
		LowConf:    lowConf,
	}, nil
}