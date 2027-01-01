package ingest

import "liveresults/internal/publicdata"

type quotaYear struct {
	Total      int64
	ByCategory map[string]int64
}

type houseQuota map[int]quotaYear

func (q houseQuota) add(y int, category string, cents int64) {
	t := q[y]
	if t.ByCategory == nil {
		t.ByCategory = map[string]int64{}
	}
	t.Total += cents
	t.ByCategory[categoryName(category)] += cents
	q[y] = t
}

func (q houseQuota) latest() int {
	last := 0
	for y := range q {
		last = max(last, y)
	}
	return last
}

func (q houseQuota) snapshot() quotaSnapshot {
	y := q.latest()
	if y == 0 {
		return quotaSnapshot{}
	}
	total := q[y].Total
	return quotaSnapshot{Year: y, Total: &total, ByCategory: q[y].ByCategory, Years: q}
}

func (s quotaSnapshot) quota() houseQuota {
	if len(s.Years) > 0 {
		return s.Years
	}
	if s.Year == 0 || s.Total == nil {
		return houseQuota{}
	}
	return houseQuota{s.Year: {Total: *s.Total, ByCategory: s.ByCategory}}
}

func commonQuotaYear(houses ...houseQuota) int {
	best := 0
	for y := range houses[0] {
		shared := true
		for _, q := range houses[1:] {
			_, ok := q[y]
			shared = shared && ok
		}
		if shared {
			best = max(best, y)
		}
	}
	return best
}

func quotaTotals(current int, deputies, senators houseQuota) publicdata.QuotaTotals {
	out := publicdata.QuotaTotals{Year: current, ByCategory: map[string]int64{}}
	deputyYear, senatorYear := deputies.latest(), senators.latest()
	if y := commonQuotaYear(deputies, senators); y != 0 {
		deputyYear, senatorYear = y, y
	}
	if y := max(deputyYear, senatorYear); y != 0 {
		out.Year = y
	}
	if t, ok := deputies[deputyYear]; ok {
		out.FederalDeputies = &t.Total
		mergeCategories(&out, t.ByCategory)
	}
	if t, ok := senators[senatorYear]; ok {
		out.Senators = &t.Total
		mergeCategories(&out, t.ByCategory)
	}
	return out
}
