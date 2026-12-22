package smnapi

import (
	"context"
	"sort"
	"strings"
)

// Place is the normalized view of a location regardless of which endpoint
// returned it (search, favorites, locations/coord, last_location/save).
type Place struct {
	ID         int
	Name       string
	Province   string
	Department string
	AreaID     int
	Station    *Station
}

// Place normalizes a search/favorite Location.
func (l Location) Place() Place {
	return Place{
		ID:       l.LocationSMNAPIID,
		Name:     l.LocationName,
		Province: l.LocationProvince,
		AreaID:   l.AreaSMNAPIID,
	}
}

// Place normalizes a LocationDetail (locations/coord, last_location/save).
func (d LocationDetail) Place() Place {
	p := Place{
		ID:         d.ID,
		Name:       d.Name,
		Province:   d.Province,
		Department: d.Department,
		AreaID:     d.Ref.AreaID,
	}
	if d.Ref.Station != nil {
		st := *d.Ref.Station
		p.Station = &st
	}
	return p
}

// NormalizeLocation returns the normalized Place of a Location.
func NormalizeLocation(l Location) Place { return l.Place() }

// NormalizeLocationDetail returns the normalized Place of a LocationDetail.
func NormalizeLocationDetail(d LocationDetail) Place { return d.Place() }

// BaseName removes a trailing parenthesised department, e.g.
// "San Carlos de Bariloche (Bariloche)" -> "San Carlos de Bariloche".
func BaseName(name string) string {
	s := strings.TrimSpace(name)
	if strings.HasSuffix(s, ")") {
		if i := strings.LastIndex(s, "("); i >= 0 {
			return strings.TrimSpace(s[:i])
		}
	}
	return s
}

// IsStation reports whether a result name looks like a weather station or a
// landmark instead of a locality.
func IsStation(name string) bool {
	low := strings.ToLower(name)
	for _, marker := range StationMarkers {
		if strings.Contains(low, marker) {
			return true
		}
	}
	return false
}

// RankLocations sorts search results by relevance. The API returns results in
// arbitrary order, often mixing a province capital with a hamlet or a weather
// station of the same name. The input slice is not modified.
func RankLocations(results []Location, query string) []Location {
	q := strings.ToLower(strings.TrimSpace(query))
	qNorm := strings.ReplaceAll(q, " ", "")

	score := func(l Location) int {
		name := l.LocationName
		base := strings.ToLower(BaseName(name))
		province := strings.ToLower(l.LocationProvince)
		s := 0
		switch {
		case q != "" && base == q:
			s += 100
		case q != "" && strings.Contains(base, q):
			s += 40
		case q != "" && strings.Contains(q, base):
			s += 30
		}
		if q != "" && qNorm == strings.ReplaceAll(base, " ", "") {
			s += 20
		}
		// "Ciudad Autónoma de Buenos Aires" beats "Aldea Buenos Aires Chico":
		// the query ends the base name.
		if q != "" && strings.HasSuffix(base, q) && base != q {
			s += 10
		}
		if province == q && q != "" {
			s += 15
		}
		if IsStation(name) {
			s -= 25
		}
		// Prefer names without a department suffix (usually the main city).
		if !strings.Contains(name, "(") {
			s += 5
		}
		return s
	}

	out := make([]Location, len(results))
	copy(out, results)
	sort.SliceStable(out, func(i, j int) bool {
		return score(out[i]) > score(out[j])
	})
	return out
}

// SortFrames returns image URLs sorted chronologically. The final path
// segment contains the capture timestamp (e.g. ..._20261222_203125Z.png), so
// lexicographic order on the file name works. The query string (presigned
// signature) is ignored for ordering.
func SortFrames(urls []string) []string {
	out := make([]string, len(urls))
	copy(out, urls)
	sort.SliceStable(out, func(i, j int) bool {
		return frameName(out[i]) < frameName(out[j])
	})
	return out
}

// LatestFrame returns the most recent frame URL, or "" when there are none.
func LatestFrame(urls []string) string {
	if len(urls) == 0 {
		return ""
	}
	sorted := SortFrames(urls)
	return sorted[len(sorted)-1]
}

func frameName(u string) string {
	if i := strings.IndexAny(u, "?#"); i >= 0 {
		u = u[:i]
	}
	if i := strings.LastIndex(u, "/"); i >= 0 {
		return u[i+1:]
	}
	return u
}

// ApplyAlias resolves known aliases (case-insensitive) such as
// "Capital Federal" -> "Ciudad Autónoma de Buenos Aires".
func ApplyAlias(text string) string {
	key := strings.ToLower(strings.TrimSpace(text))
	if v, ok := LocationAliases[key]; ok {
		return v
	}
	return strings.TrimSpace(text)
}

// ResolveLocation searches a place by free text (applying aliases and ranking)
// and returns the best match, or nil when nothing matches.
func (c *Client) ResolveLocation(ctx context.Context, text string) (*Location, error) {
	cleaned := ApplyAlias(text)
	results, err := c.SearchLocations(ctx, cleaned)
	if err != nil {
		return nil, err
	}
	ranked := RankLocations(results, cleaned)
	if len(ranked) == 0 {
		return nil, nil
	}
	best := ranked[0]
	return &best, nil
}

// ResolvedToday pairs the best matching location with its current conditions.
type ResolvedToday struct {
	Location Location
	Today    *Today
}

// ResolveWithToday resolves a place and tries GET forecast/today/{id} on each
// ranked candidate until one returns data.
func (c *Client) ResolveWithToday(ctx context.Context, text string) (*ResolvedToday, error) {
	cleaned := ApplyAlias(text)
	results, err := c.SearchLocations(ctx, cleaned)
	if err != nil {
		return nil, err
	}
	for _, candidate := range RankLocations(results, cleaned) {
		today, err := c.Today(ctx, candidate.LocationSMNAPIID)
		if err != nil {
			return nil, err
		}
		if today != nil {
			return &ResolvedToday{Location: candidate, Today: today}, nil
		}
	}
	return nil, nil
}
