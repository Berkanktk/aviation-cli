// Package aviation loads and queries the embedded aircraft and airport datasets.
package aviation

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/berkanktk/aviation-cli/internal/data"
)

// Engines describes an aircraft's engine configuration.
type Engines struct {
	Count        int    `json:"count"`
	Type         string `json:"type"`
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	Name         string `json:"name"`
	Thrust       string `json:"thrust"`
}

// Dimensions holds an aircraft's physical measurements in metres.
type Dimensions struct {
	LengthM    *float64 `json:"length_m"`
	WingspanM  *float64 `json:"wingspan_m"`
	TailHeight *float64 `json:"tail_height_m"`
}

// Range holds an aircraft's operational range.
type Range struct {
	NauticalMiles *float64 `json:"nautical_miles"`
	Kilometers    *float64 `json:"kilometers"`
}

// Speed holds an aircraft's typical cruise speed.
type Speed struct {
	Knots *float64 `json:"knots"`
	KmH   *float64 `json:"km_h"`
}

// Aircraft is a single commercial aircraft specification.
type Aircraft struct {
	Manufacturer      string     `json:"manufacturer"`
	Model             string     `json:"model"`
	ICAO              string     `json:"icao"`
	AircraftClass     string     `json:"aircraft_class"`
	Engines           Engines    `json:"engines"`
	PassengerCapacity *int       `json:"passenger_capacity"`
	Dimensions        Dimensions `json:"dimensions"`
	Range             Range      `json:"range"`
	MaxSpeed          Speed      `json:"max_speed"`
	Source            string     `json:"source"`
}

// FullName returns "<manufacturer> <model>", e.g. "AIRBUS A350-900".
func (a Aircraft) FullName() string {
	return strings.TrimSpace(a.Manufacturer + " " + a.Model)
}

type aircraftDataset struct {
	Metadata struct {
		TotalAircraft int `json:"total_aircraft"`
	} `json:"metadata"`
	Aircraft []Aircraft `json:"aircraft"`
}

var allAircraft []Aircraft

// LoadAircraft parses the embedded aircraft dataset once.
func LoadAircraft() error {
	if allAircraft != nil {
		return nil
	}
	var d aircraftDataset
	if err := json.Unmarshal(data.AircraftJSON, &d); err != nil {
		return fmt.Errorf("parsing embedded aircraft dataset: %w", err)
	}
	allAircraft = d.Aircraft
	return nil
}

// AllAircraft returns every aircraft in the dataset.
func AllAircraft() []Aircraft {
	return allAircraft
}

// FindAircraft looks up aircraft matching the query against model, ICAO code, and full name
// (case-insensitive). It returns an exact match immediately if one exists; otherwise it returns
// every substring match, letting the caller disambiguate.
func FindAircraft(query string) []Aircraft {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}

	var exact, partial []Aircraft
	for _, a := range allAircraft {
		model := strings.ToLower(a.Model)
		full := strings.ToLower(a.FullName())
		icao := strings.ToLower(a.ICAO)
		if model == q || full == q || icao == q {
			exact = append(exact, a)
			continue
		}
		if strings.Contains(model, q) || strings.Contains(full, q) || icao == q {
			partial = append(partial, a)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	sort.Slice(partial, func(i, j int) bool { return partial[i].FullName() < partial[j].FullName() })
	return partial
}

// CountEntry is a single labeled count, e.g. a manufacturer name and how many aircraft it makes.
type CountEntry struct {
	Name  string
	Count int
}

// CountByManufacturer returns how many aircraft each manufacturer has in the dataset, ranked by
// count descending.
func CountByManufacturer() []CountEntry {
	counts := map[string]int{}
	for _, a := range allAircraft {
		counts[a.Manufacturer]++
	}
	return sortCounts(counts)
}

func sortCounts(counts map[string]int) []CountEntry {
	out := make([]CountEntry, 0, len(counts))
	for k, v := range counts {
		out = append(out, CountEntry{Name: k, Count: v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out
}
