package campaign

import (
	"strings"

	"github.com/nisamaasoglu/bidly/internal/openrtb"
)

type Campaign struct {
	ID         string   `json:"id"`
	CreativeID string   `json:"creative_id"`
	MaxCPM     float64  `json:"max_cpm"`
	Countries  []string `json:"countries,omitempty"`
	OS         []string `json:"os,omitempty"`
	AdMarkup   string   `json:"adm"`
}

func (c Campaign) Matches(req *openrtb.BidRequest) bool {
	if len(c.Countries) > 0 {
		if req.Device == nil || req.Device.Geo == nil || !contains(c.Countries, req.Device.Geo.Country) {
			return false
		}
	}
	if len(c.OS) > 0 {
		if req.Device == nil || !contains(c.OS, req.Device.OS) {
			return false
		}
	}
	return true
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if strings.EqualFold(item, v) {
			return true
		}
	}
	return false
}

type Store struct {
	campaigns []Campaign
}

func NewStore(cs []Campaign) *Store {
	return &Store{campaigns: cs}
}

func (s *Store) Best(req *openrtb.BidRequest, floor float64) (Campaign, bool) {
	var best Campaign
	found := false
	for _, c := range s.campaigns {
		if c.MaxCPM < floor || !c.Matches(req) {
			continue
		}
		if !found || c.MaxCPM > best.MaxCPM {
			best = c
			found = true
		}
	}
	return best, found
}

func Default() []Campaign {
	return []Campaign{
		{ID: "cmp-tr-android", CreativeID: "cr-101", MaxCPM: 1.80, Countries: []string{"TUR"}, OS: []string{"android"}, AdMarkup: "<div>Play Puzzle Quest</div>"},
		{ID: "cmp-de-ios", CreativeID: "cr-202", MaxCPM: 2.40, Countries: []string{"DEU"}, OS: []string{"ios"}, AdMarkup: "<div>Try Word Rush</div>"},
		{ID: "cmp-global", CreativeID: "cr-303", MaxCPM: 0.90, AdMarkup: "<div>Install Merge Garden</div>"},
	}
}
