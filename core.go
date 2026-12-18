package main

import (
	"fmt"
	"math"
	"sort"
)

type Hostel struct {
	Name       string  `json:"name"`
	Beds       int     `json:"beds"`
	Price      float64 `json:"price"`
	Locker     bool    `json:"locker"`
	QuietFrom  int     `json:"quiet_from"`
	QuietTo    int     `json:"quiet_to"`
	Curfew     int     `json:"curfew"` // 0 = no curfew
	Rating     float64 `json:"rating"`
	DistanceKm float64 `json:"distance_km"`
	Kitchen    bool    `json:"kitchen"`
}

type Card struct {
	Name     string      `json:"name"`
	Score    float64     `json:"score"`
	Price    float64     `json:"price"`
	Headline string      `json:"headline"`
	Metrics  [][2]string `json:"metrics"`
	Flags    []string    `json:"flags"`
}

type Result struct {
	Agente    string      `json:"agente"`
	Cards     []Card      `json:"cards"`
	Checklist [][2]any    `json:"checklist"`
	Extra     [][2]string `json:"extra"`
	Summary   Summary     `json:"summary"`
}

type Summary struct {
	Count    int     `json:"count"`
	Best     string  `json:"best"`
	AvgScore float64 `json:"avg_score"`
}

var demoHostels = []Hostel{
	{Name: "Casa Amarela Hostel", Beds: 6, Price: 55, Locker: true, QuietFrom: 22, QuietTo: 7, Curfew: 0, Rating: 4.7, DistanceKm: 0.6, Kitchen: true},
	{Name: "Mega Dorm Central", Beds: 16, Price: 32, Locker: false, QuietFrom: 0, QuietTo: 6, Curfew: 0, Rating: 3.8, DistanceKm: 0.3, Kitchen: false},
	{Name: "Pousada do Farol", Beds: 4, Price: 80, Locker: true, QuietFrom: 21, QuietTo: 7, Curfew: 23, Rating: 4.9, DistanceKm: 1.5, Kitchen: true},
	{Name: "Backpackers Vila", Beds: 8, Price: 45, Locker: true, QuietFrom: 23, QuietTo: 8, Curfew: 0, Rating: 4.4, DistanceKm: 1.1, Kitchen: true},
	{Name: "Hostel Estrada Velha", Beds: 10, Price: 38, Locker: false, QuietFrom: 23, QuietTo: 5, Curfew: 22, Rating: 4.0, DistanceKm: 2.8, Kitchen: false},
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func clamp(v float64) float64  { return math.Max(0, math.Min(100, v)) }
func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// QuietLength handles windows that wrap past midnight (22 -> 7 = 9h).
func QuietLength(from, to int) int {
	d := (to - from) % 24
	if d < 0 {
		d += 24
	}
	if d == 0 {
		return 24
	}
	return d
}

func Score(h Hostel) float64 {
	s := h.Rating/5*35 + math.Max(0, float64(16-h.Beds)/12*20) +
		math.Min(float64(QuietLength(h.QuietFrom, h.QuietTo)), 9)/9*15 +
		math.Max(0, 7-h.DistanceKm/4*7)
	if h.Locker {
		s += 15
	}
	if h.Kitchen {
		s += 8
	}
	return round1(clamp(s))
}

func Flags(h Hostel) []string {
	f := []string{}
	if !h.Locker {
		f = append(f, "no_locker")
	}
	if h.Beds >= 12 {
		f = append(f, "big_dorm")
	}
	if h.Curfew > 0 && h.Curfew <= 23 {
		f = append(f, "early_curfew")
	}
	if QuietLength(h.QuietFrom, h.QuietTo) < 7 {
		f = append(f, "short_quiet")
	}
	return f
}

func Analyze(hostels []Hostel) (Result, error) {
	if len(hostels) == 0 {
		return Result{}, fmt.Errorf("no hostels")
	}
	cards := []Card{}
	cheapest, withLocker := hostels[0], 0
	for _, h := range hostels {
		if h.Price < cheapest.Price {
			cheapest = h
		}
		if h.Locker {
			withLocker++
		}
		curfew := "none"
		if h.Curfew > 0 {
			curfew = fmt.Sprintf("%02d:00", h.Curfew)
		}
		cards = append(cards, Card{
			Name: h.Name, Score: Score(h), Price: h.Price,
			Headline: fmt.Sprintf("%d-bed dorm · quiet %02d:00-%02d:00 · %v/night", h.Beds, h.QuietFrom, h.QuietTo, h.Price),
			Metrics: [][2]string{
				{"price", fmt.Sprint(h.Price)}, {"beds", fmt.Sprint(h.Beds)},
				{"locker", yesNo(h.Locker)},
				{"quiet", fmt.Sprintf("%02d:00-%02d:00", h.QuietFrom, h.QuietTo)},
				{"quiet_len", fmt.Sprintf("%dh", QuietLength(h.QuietFrom, h.QuietTo))},
				{"curfew", curfew}, {"rating", fmt.Sprint(h.Rating)},
				{"distance", fmt.Sprintf("%v km", h.DistanceKm)}, {"kitchen", yesNo(h.Kitchen)},
			},
			Flags: Flags(h),
		})
	}
	sort.Slice(cards, func(i, j int) bool { return cards[i].Score > cards[j].Score })
	sum := 0.0
	for _, c := range cards {
		sum += c.Score
	}
	return Result{
		Agente: "ara1820", Cards: cards, Checklist: [][2]any{},
		Extra: [][2]string{{"cheapest", cheapest.Name},
			{"with_locker", fmt.Sprintf("%d/%d", withLocker, len(hostels))}},
		Summary: Summary{Count: len(cards), Best: cards[0].Name, AvgScore: round1(sum / float64(len(cards)))},
	}, nil
}

func Demo() Result {
	r, _ := Analyze(demoHostels)
	return r
}
