package aviation

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/berkanktk/aviation-cli/internal/data"
)

// Airport is a single airport record.
type Airport struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	City      string  `json:"city"`
	Country   string  `json:"country"`
	IATA      string  `json:"iata"`
	ICAO      string  `json:"icao"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

var (
	allAirports []Airport
	byIATA      map[string]Airport
	byICAO      map[string]Airport
)

// LoadAirports parses the embedded airport dataset once and builds code indexes.
func LoadAirports() error {
	if allAirports != nil {
		return nil
	}
	var raw []Airport
	if err := json.Unmarshal(data.AirportsJSON, &raw); err != nil {
		return fmt.Errorf("parsing embedded airports dataset: %w", err)
	}
	byIATA = make(map[string]Airport, len(raw))
	byICAO = make(map[string]Airport, len(raw))
	for i, a := range raw {
		if a.IATA == "\\N" {
			raw[i].IATA = ""
		}
		if a.ICAO == "\\N" {
			raw[i].ICAO = ""
		}
		a = raw[i]
		if a.IATA != "" {
			byIATA[strings.ToUpper(a.IATA)] = a
		}
		if a.ICAO != "" {
			byICAO[strings.ToUpper(a.ICAO)] = a
		}
	}
	allAirports = raw
	return nil
}

// FindAirport looks up an airport by IATA (3-letter) or ICAO (4-letter) code, case-insensitive.
func FindAirport(code string) (Airport, bool) {
	c := strings.ToUpper(strings.TrimSpace(code))
	if a, ok := byIATA[c]; ok {
		return a, true
	}
	if a, ok := byICAO[c]; ok {
		return a, true
	}
	return Airport{}, false
}

// earthRadiusKm is the mean Earth radius used for great-circle distance calculations.
const earthRadiusKm = 6371.0

// DistanceKm returns the great-circle distance between two airports in kilometres, using the
// haversine formula.
func DistanceKm(a, b Airport) float64 {
	lat1, lon1 := degToRad(a.Latitude), degToRad(a.Longitude)
	lat2, lon2 := degToRad(b.Latitude), degToRad(b.Longitude)

	dLat := lat2 - lat1
	dLon := lon2 - lon1

	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(h), math.Sqrt(1-h))
	return earthRadiusKm * c
}

func degToRad(deg float64) float64 {
	return deg * math.Pi / 180
}

// AirportsWithinKm returns every airport (other than origin) within maxKm of origin, sorted by
// ascending distance.
func AirportsWithinKm(origin Airport, maxKm float64) []AirportDistance {
	var out []AirportDistance
	for _, a := range allAirports {
		if a.IATA == origin.IATA && a.ICAO == origin.ICAO && a.Name == origin.Name {
			continue
		}
		d := DistanceKm(origin, a)
		if d <= maxKm {
			out = append(out, AirportDistance{Airport: a, DistanceKm: d})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DistanceKm < out[j].DistanceKm })
	return out
}

// AirportDistance pairs an airport with its distance from some origin.
type AirportDistance struct {
	Airport    Airport
	DistanceKm float64
}

// TotalAirports returns the number of airports in the dataset.
func TotalAirports() int {
	return len(allAirports)
}

// CountByCountry returns how many airports each country has in the dataset, ranked by count
// descending.
func CountByCountry() []CountEntry {
	counts := map[string]int{}
	for _, a := range allAirports {
		if a.Country == "" {
			continue
		}
		counts[a.Country]++
	}
	return sortCounts(counts)
}
