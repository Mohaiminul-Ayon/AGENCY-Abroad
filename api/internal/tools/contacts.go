package tools

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"sync"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/homepage"
	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/sources/orcid"
)

// findContacts looks up how to reach each candidate (PRD F17): links the researcher put on
// ORCID, and an email from their homepage, kept only when that page is on their university's
// own domain (rule 7: emails only from official university pages). Lookups that fail are
// counted, not fatal: the professor then just has fewer contact routes.
func (s *Service) findContacts(ctx context.Context, cands []candidate) map[string]contactInfo {
	out := make(map[string]contactInfo, len(cands))
	if len(cands) == 0 {
		return out
	}
	ctx, cancel := context.WithTimeout(ctx, contactBudget)
	defer cancel()

	// One OpenAlex request gives every candidate institution's official domain.
	var instIDs []string
	for _, c := range cands {
		for _, i := range c.Institutions {
			if i.ID != "" {
				instIDs = append(instIDs, i.ID)
			}
		}
	}
	instSites := map[string]string{}
	if homes, err := s.scholar.InstitutionHomepages(ctx, instIDs); err != nil {
		slog.WarnContext(ctx, "institution homepages", "err", err) // no official domains → no emails this run
	} else {
		for id, h := range homes {
			if u, err := url.Parse(h); err == nil {
				instSites[id] = homepage.Site(u.Hostname())
			}
		}
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, contactWorkers)
	for _, c := range cands {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			info := s.contactsFor(ctx, c, instSites)
			mu.Lock()
			out[c.ID] = info
			mu.Unlock()
		}()
	}
	wg.Wait()
	return out
}

func (s *Service) contactsFor(ctx context.Context, c candidate, instSites map[string]string) contactInfo {
	var info contactInfo
	home := ""
	if c.Homepage != nil {
		home = *c.Homepage
	}
	if s.profiles != nil && c.ORCID != "" {
		urls, err := s.profiles.ResearcherURLs(ctx, c.ORCID)
		if err != nil {
			slog.WarnContext(ctx, "orcid links", "orcid", c.ORCID, "err", err)
			info.failed = true
		}
		info.links = contactLinks(urls, home, orcid.ProfileURL(c.ORCID))
	}
	page := home
	for _, l := range info.links {
		if page == "" && l.Kind == "website" {
			page = l.URL
		}
	}
	if s.pages == nil || page == "" {
		return info
	}
	official := map[string]bool{}
	for _, i := range c.Institutions {
		if site := instSites[i.ID]; site != "" {
			official[site] = true
		}
	}
	if len(official) == 0 {
		return info // can't tell whether the page is the university's: no email
	}
	p, err := s.pages.Fetch(ctx, page)
	if err != nil {
		slog.WarnContext(ctx, "fetch homepage", "url", page, "err", err)
		info.failed = info.failed || !errors.Is(err, homepage.ErrDisallowed)
		return info
	}
	u, err := url.Parse(p.URL)
	if err != nil || !official[homepage.Site(u.Hostname())] {
		return info
	}
	if e := homepage.PickEmail(homepage.Emails(p.HTML), c.Name, u.Hostname()); e != "" {
		info.email, info.emailSource = &e, &p.URL
	}
	return info
}

// contactLinks keeps the ORCID links that are a way to reach someone (websites, LinkedIn),
// cleaned, deduplicated and without the homepage already shown.
func contactLinks(urls []orcid.Link, home, source string) []Link {
	links := []Link{}
	seen := map[string]bool{sameURL(home): home != ""}
	for _, l := range urls {
		u := homepage.CleanURL(l.URL)
		kind := homepage.LinkKind(u)
		if u == "" || kind == "" || seen[sameURL(u)] || len(links) == maxLinks {
			continue
		}
		seen[sameURL(u)] = true
		links = append(links, Link{Kind: kind, URL: u, SourceURL: source})
	}
	return links
}

// sameURL compares links loosely: scheme, "www." and a trailing slash don't matter.
func sameURL(u string) string {
	u = strings.ToLower(u)
	u = strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://")
	return strings.TrimSuffix(strings.TrimPrefix(u, "www."), "/")
}
