// Command aviation is an offline CLI for exploring commercial aircraft specs and calculating
// distances and reachability between airports.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/berkanktk/aviation-cli/internal/aviation"
)

var version = "dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "aviation:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	cmd, rest := args[0], args[1:]

	switch cmd {
	case "-h", "--help", "help":
		printUsage()
		return nil
	case "-v", "--version", "version":
		fmt.Println("aviation-cli " + version)
		return nil
	}

	switch cmd {
	case "aircraft":
		if err := aviation.LoadAircraft(); err != nil {
			return err
		}
		return cmdAircraft(rest)
	case "compare":
		if err := aviation.LoadAircraft(); err != nil {
			return err
		}
		return cmdCompare(rest)
	case "range":
		if err := aviation.LoadAircraft(); err != nil {
			return err
		}
		if err := aviation.LoadAirports(); err != nil {
			return err
		}
		return cmdRange(rest)
	case "airport":
		if err := aviation.LoadAirports(); err != nil {
			return err
		}
		return cmdAirport(rest)
	case "distance":
		if err := aviation.LoadAirports(); err != nil {
			return err
		}
		return cmdDistance(rest)
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func printUsage() {
	fmt.Print(`aviation-cli — offline aircraft specs, airport lookup, and distance calculator

Usage:
  aviation aircraft <model>              Show specs for an aircraft (e.g. "A350-900")
  aviation compare <model1> <model2>     Compare two aircraft side by side
  aviation range <model> [--from CODE]   Show an aircraft's range; with --from, list
                                          airports it could reach nonstop
  aviation airport <code>                Show airport info by IATA or ICAO code
  aviation distance <code1> <code2>      Great-circle distance between two airports
  aviation version                       Show CLI version
  aviation help                          Show this help

Examples:
  aviation aircraft "A350-900"
  aviation distance CPH JFK
  aviation airport CPH
  aviation compare "A320neo" "737 MAX 8"
  aviation range "787-9" --from CPH
`)
}

func cmdAircraft(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("aircraft requires a model, e.g. aviation aircraft \"A350-900\"")
	}
	query := strings.Join(args, " ")
	matches, err := resolveOne(query)
	if err != nil {
		return err
	}
	printAircraft(matches)
	return nil
}

func cmdCompare(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("compare requires exactly two models, e.g. aviation compare \"A320neo\" \"737 MAX 8\"")
	}
	a, err := resolveOne(args[0])
	if err != nil {
		return err
	}
	b, err := resolveOne(args[1])
	if err != nil {
		return err
	}
	printComparison(a, b)
	return nil
}

func cmdRange(args []string) error {
	fs := flag.NewFlagSet("range", flag.ContinueOnError)
	from := fs.String("from", "", "airport code (IATA/ICAO) to list reachable airports from")
	if err := fs.Parse(reorderFlagsFirst(args, map[string]bool{"from": true})); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("range requires a model, e.g. aviation range \"787-9\"")
	}
	model := strings.Join(fs.Args(), " ")
	ac, err := resolveOne(model)
	if err != nil {
		return err
	}

	if ac.Range.Kilometers == nil {
		fmt.Printf("%s has no published range figure in this dataset.\n", ac.FullName())
		return nil
	}
	fmt.Printf("%s range: %.0f km", ac.FullName(), *ac.Range.Kilometers)
	if ac.Range.NauticalMiles != nil {
		fmt.Printf(" (%.0f nm)", *ac.Range.NauticalMiles)
	}
	fmt.Println()

	if *from == "" {
		return nil
	}

	origin, ok := aviation.FindAirport(*from)
	if !ok {
		return fmt.Errorf("no airport with code %q", *from)
	}
	reachable := aviation.AirportsWithinKm(origin, *ac.Range.Kilometers)
	fmt.Printf("\n%d airport(s) reachable nonstop from %s (%s):\n", len(reachable), origin.Name, strings.ToUpper(*from))
	limit := 25
	for i, r := range reachable {
		if i >= limit {
			fmt.Printf("... and %d more\n", len(reachable)-limit)
			break
		}
		code := r.Airport.IATA
		if code == "" {
			code = r.Airport.ICAO
		}
		fmt.Printf("  %-4s %-30s %6.0f km\n", orNA(code), r.Airport.Name, r.DistanceKm)
	}
	return nil
}

func cmdAirport(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("airport requires a code, e.g. aviation airport CPH")
	}
	a, ok := aviation.FindAirport(args[0])
	if !ok {
		return fmt.Errorf("no airport with code %q", args[0])
	}
	printAirport(a)
	return nil
}

func cmdDistance(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("distance requires exactly two airport codes, e.g. aviation distance CPH JFK")
	}
	a, ok := aviation.FindAirport(args[0])
	if !ok {
		return fmt.Errorf("no airport with code %q", args[0])
	}
	b, ok := aviation.FindAirport(args[1])
	if !ok {
		return fmt.Errorf("no airport with code %q", args[1])
	}
	km := aviation.DistanceKm(a, b)
	nm := km / 1.852
	fmt.Printf("%s (%s) -> %s (%s)\n", a.Name, args[0], b.Name, args[1])
	fmt.Printf("%.0f km (%.0f nm)\n", km, nm)
	return nil
}

// resolveOne finds exactly one aircraft matching query, returning a helpful error listing
// candidates if the query is ambiguous or matches nothing.
func resolveOne(query string) (aviation.Aircraft, error) {
	matches := aviation.FindAircraft(query)
	switch len(matches) {
	case 0:
		return aviation.Aircraft{}, fmt.Errorf("no aircraft matching %q", query)
	case 1:
		return matches[0], nil
	default:
		var names []string
		for _, m := range matches {
			names = append(names, m.FullName())
		}
		return aviation.Aircraft{}, fmt.Errorf("%q matches multiple aircraft, be more specific:\n  %s", query, strings.Join(names, "\n  "))
	}
}

func printAircraft(a aviation.Aircraft) {
	fmt.Printf("%s (%s)\n", a.FullName(), a.ICAO)
	fmt.Printf("Class:     %s\n", orNA(a.AircraftClass))
	fmt.Printf("Engines:   %d x %s\n", a.Engines.Count, orNA(a.Engines.Type))
	fmt.Printf("Capacity:  %s passengers\n", intOrNA(a.PassengerCapacity))
	fmt.Printf("Range:     %s\n", rangeStr(a.Range))
	fmt.Printf("Cruise:    %s\n", speedStr(a.MaxSpeed))
	if a.Source != "" {
		fmt.Printf("Source:    %s\n", a.Source)
	}
}

func printComparison(a, b aviation.Aircraft) {
	rows := [][3]string{
		{"", a.FullName(), b.FullName()},
		{"Class", orNA(a.AircraftClass), orNA(b.AircraftClass)},
		{"Engines", fmt.Sprintf("%d x %s", a.Engines.Count, orNA(a.Engines.Type)), fmt.Sprintf("%d x %s", b.Engines.Count, orNA(b.Engines.Type))},
		{"Capacity", intOrNA(a.PassengerCapacity), intOrNA(b.PassengerCapacity)},
		{"Range", rangeStr(a.Range), rangeStr(b.Range)},
		{"Cruise speed", speedStr(a.MaxSpeed), speedStr(b.MaxSpeed)},
	}
	w2 := len(rows[0][1])
	for _, r := range rows {
		if len(r[2]) > w2 {
			w2 = len(r[2])
		}
	}
	for _, r := range rows {
		fmt.Printf("%-14s %-*s %s\n", r[0], w2+2, r[1], r[2])
	}
}

func printAirport(a aviation.Airport) {
	fmt.Printf("%s (%s/%s)\n", a.Name, orNA(a.IATA), orNA(a.ICAO))
	fmt.Printf("City:      %s\n", a.City)
	fmt.Printf("Country:   %s\n", a.Country)
	fmt.Printf("Location:  %.4f, %.4f\n", a.Latitude, a.Longitude)
}

func rangeStr(r aviation.Range) string {
	if r.Kilometers == nil {
		return "n/a"
	}
	s := fmt.Sprintf("%.0f km", *r.Kilometers)
	if r.NauticalMiles != nil {
		s += fmt.Sprintf(" (%.0f nm)", *r.NauticalMiles)
	}
	return s
}

func speedStr(s aviation.Speed) string {
	if s.KmH == nil {
		return "n/a"
	}
	out := fmt.Sprintf("%.0f km/h", *s.KmH)
	if s.Knots != nil {
		out += fmt.Sprintf(" (%.0f kt)", *s.Knots)
	}
	return out
}

func orNA(s string) string {
	if s == "" {
		return "n/a"
	}
	return s
}

func intOrNA(i *int) string {
	if i == nil {
		return "n/a"
	}
	return fmt.Sprintf("%d", *i)
}

// reorderFlagsFirst moves recognized `--name value` / `--name=value` pairs to the front of args
// so they parse correctly with flag.FlagSet regardless of where the user typed them — Go's flag
// package otherwise stops at the first positional argument.
func reorderFlagsFirst(args []string, valueFlags map[string]bool) []string {
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, _, hasEq := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		if strings.HasPrefix(a, "--") && valueFlags[name] {
			flags = append(flags, a)
			if !hasEq && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positional = append(positional, a)
	}
	return append(flags, positional...)
}
