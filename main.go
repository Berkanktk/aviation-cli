// Command aviation is an offline CLI for exploring commercial aircraft specs and calculating
// distances and reachability between airports.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/berkanktk/aviation-cli/internal/aviation"
	"github.com/berkanktk/aviation-cli/internal/ui"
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
	case "search":
		if err := aviation.LoadAircraft(); err != nil {
			return err
		}
		return cmdSearch(rest)
	case "compare":
		if err := aviation.LoadAircraft(); err != nil {
			return err
		}
		return cmdCompare(rest)
	case "manufacturers":
		if err := aviation.LoadAircraft(); err != nil {
			return err
		}
		printBarChart(ui.New(), aviation.CountByManufacturer())
		return nil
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
	case "stats":
		if err := aviation.LoadAircraft(); err != nil {
			return err
		}
		if err := aviation.LoadAirports(); err != nil {
			return err
		}
		return cmdStats(rest)
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func printUsage() {
	c := ui.New()
	fmt.Printf(`%s — offline aircraft specs, airport lookup, and distance calculator

Usage:
  aviation aircraft <model>              Show specs for an aircraft (e.g. "A350-900")
  aviation search <query>                List every aircraft matching a query
  aviation compare <model1> <model2>     Compare two aircraft side by side
  aviation manufacturers                 List manufacturers by aircraft count
  aviation range <model> [--from CODE]   Show an aircraft's range; with --from, list
                                          airports it could reach nonstop
  aviation airport <code>                Show airport info by IATA or ICAO code
  aviation distance <code1> <code2>      Great-circle distance between two airports
  aviation stats                         Dataset overview: aircraft and airport counts
  aviation version                       Show CLI version
  aviation help                          Show this help

Examples:
  aviation aircraft "A350-900"
  aviation search 737
  aviation distance CPH JFK
  aviation airport CPH
  aviation compare "A320neo" "737 MAX 8"
  aviation range "787-9" --from CPH
`, c.Bold("aviation-cli"))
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

func cmdSearch(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("search requires a query, e.g. aviation search 737")
	}
	query := strings.Join(args, " ")
	matches := aviation.FindAircraft(query)
	if len(matches) == 0 {
		fmt.Printf("No aircraft found matching %q\n", query)
		return nil
	}
	printAircraftTable(matches)
	c := ui.New()
	fmt.Printf("\n%s\n", c.Dim(fmt.Sprintf("%d result(s)", len(matches))))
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

	c := ui.New()
	if ac.Range.Kilometers == nil {
		fmt.Printf("%s has no published range figure in this dataset.\n", c.Bold(ac.FullName()))
		return nil
	}
	fmt.Printf("%s range: %s\n", c.Bold(ac.FullName()), c.BoldGreen(rangeStr(ac.Range)))

	if *from == "" {
		return nil
	}

	origin, ok := aviation.FindAirport(*from)
	if !ok {
		return fmt.Errorf("no airport with code %q", *from)
	}
	reachable := aviation.AirportsWithinKm(origin, *ac.Range.Kilometers)
	fmt.Printf("\n%s\n", c.Bold(fmt.Sprintf("%d airport(s) reachable nonstop from %s (%s)", len(reachable), origin.Name, strings.ToUpper(*from))))
	limit := 25
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	for i, r := range reachable {
		if i >= limit {
			fmt.Fprintf(tw, "%s\n", c.Dim(fmt.Sprintf("... and %d more", len(reachable)-limit)))
			break
		}
		code := r.Airport.IATA
		if code == "" {
			code = r.Airport.ICAO
		}
		fmt.Fprintf(tw, "  %s\t%s\t%s\n", c.Cyan(orNA(code)), r.Airport.Name, c.Dim(fmt.Sprintf("%.0f km", r.DistanceKm)))
	}
	tw.Flush()
	return nil
}

func cmdStats(_ []string) error {
	c := ui.New()
	fmt.Println(c.Bold("Aircraft"))
	fmt.Printf("  Total: %d\n", len(aviation.AllAircraft()))
	fmt.Println()
	fmt.Println(c.Bold("By manufacturer"))
	printBarChart(c, aviation.CountByManufacturer())

	fmt.Println()
	fmt.Println(c.Bold("Airports"))
	fmt.Printf("  Total: %d\n", aviation.TotalAirports())
	fmt.Println()
	fmt.Println(c.Bold("Top countries by airport count"))
	countries := aviation.CountByCountry()
	if len(countries) > 15 {
		countries = countries[:15]
	}
	printBarChart(c, countries)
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
	c := ui.New()
	fmt.Printf("%s %s %s %s %s\n",
		c.Bold(a.Name), c.Dim("("+orNA(a.IATA)+")"),
		c.Dim("->"),
		c.Bold(b.Name), c.Dim("("+orNA(b.IATA)+")"))
	fmt.Printf("%s\n", c.BoldGreen(fmt.Sprintf("%.0f km (%.0f nm)", km, nm)))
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
		return aviation.Aircraft{}, fmt.Errorf("%q matches multiple aircraft, be more specific (or run: aviation search %q):\n  %s", query, query, strings.Join(names, "\n  "))
	}
}

func printAircraft(a aviation.Aircraft) {
	c := ui.New()
	fmt.Printf("%s %s\n", c.Bold(a.FullName()), c.Dim("("+a.ICAO+")"))
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintf(tw, "%s\t%s\n", c.Dim("Class:"), c.Badge(orNA(a.AircraftClass)))
	fmt.Fprintf(tw, "%s\t%d x %s\n", c.Dim("Engines:"), a.Engines.Count, orNA(a.Engines.Type))
	fmt.Fprintf(tw, "%s\t%s passengers\n", c.Dim("Capacity:"), intOrNA(a.PassengerCapacity))
	fmt.Fprintf(tw, "%s\t%s\n", c.Dim("Range:"), c.BoldGreen(rangeStr(a.Range)))
	fmt.Fprintf(tw, "%s\t%s\n", c.Dim("Cruise:"), speedStr(a.MaxSpeed))
	if a.Source != "" {
		fmt.Fprintf(tw, "%s\t%s\n", c.Dim("Source:"), c.Dim(a.Source))
	}
	tw.Flush()
}

func printAircraftTable(aircraft []aviation.Aircraft) {
	c := ui.New()
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	for _, a := range aircraft {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s passengers\t%s\n",
			c.Badge(a.Manufacturer), c.Bold(a.Model), c.Dim(a.ICAO), intOrNA(a.PassengerCapacity), rangeStr(a.Range))
	}
	tw.Flush()
}

// comparisonRow holds both the plain (uncolored) text used to compute column widths and the
// styled text actually printed — needed because printComparison colors only the winning side
// per metric, so a column's ANSI overhead isn't constant across rows and text/tabwriter's
// width math (which counts escape codes as visible characters) would misalign it.
type comparisonRow struct {
	label           string
	aPlain, aStyled string
	bPlain, bStyled string
}

func printComparison(a, b aviation.Aircraft) {
	c := ui.New()
	classA, classB := orNA(a.AircraftClass), orNA(b.AircraftClass)
	engA := fmt.Sprintf("%d x %s", a.Engines.Count, orNA(a.Engines.Type))
	engB := fmt.Sprintf("%d x %s", b.Engines.Count, orNA(b.Engines.Type))
	capA, capB := intOrNA(a.PassengerCapacity), intOrNA(b.PassengerCapacity)
	rangeA, rangeB := rangeStr(a.Range), rangeStr(b.Range)
	speedA, speedB := speedStr(a.MaxSpeed), speedStr(b.MaxSpeed)
	capAStyled, capBStyled := highlightInt(c, a.PassengerCapacity, b.PassengerCapacity, capA, capB)
	rangeAStyled, rangeBStyled := highlightFloat(c, a.Range.Kilometers, b.Range.Kilometers, rangeA, rangeB)
	speedAStyled, speedBStyled := highlightFloat(c, a.MaxSpeed.KmH, b.MaxSpeed.KmH, speedA, speedB)

	rows := []comparisonRow{
		{"", a.FullName(), c.Bold(a.FullName()), b.FullName(), c.Bold(b.FullName())},
		{"Class", classA, c.Badge(classA), classB, c.Badge(classB)},
		{"Engines", engA, engA, engB, engB},
		{"Capacity", capA, capAStyled, capB, capBStyled},
		{"Range", rangeA, rangeAStyled, rangeB, rangeBStyled},
		{"Cruise speed", speedA, speedAStyled, speedB, speedBStyled},
	}

	labelW, aW := 0, 0
	for _, r := range rows {
		labelW = max(labelW, len(r.label))
		aW = max(aW, len(r.aPlain))
	}

	for _, r := range rows {
		fmt.Printf("%s%s  %s%s  %s\n",
			c.Dim(r.label), strings.Repeat(" ", labelW-len(r.label)),
			r.aStyled, strings.Repeat(" ", aW-len(r.aPlain)),
			r.bStyled)
	}
}

// highlightInt bolds+greens whichever of two optional int values is larger, leaving both plain
// if either is missing or they're equal.
func highlightInt(c ui.Colorizer, aVal, bVal *int, aStr, bStr string) (string, string) {
	if aVal == nil || bVal == nil || *aVal == *bVal {
		return aStr, bStr
	}
	if *aVal > *bVal {
		return c.BoldGreen(aStr), bStr
	}
	return aStr, c.BoldGreen(bStr)
}

// highlightFloat bolds+greens whichever of two optional float64 values is larger, leaving both
// plain if either is missing or they're equal.
func highlightFloat(c ui.Colorizer, aVal, bVal *float64, aStr, bStr string) (string, string) {
	if aVal == nil || bVal == nil || *aVal == *bVal {
		return aStr, bStr
	}
	if *aVal > *bVal {
		return c.BoldGreen(aStr), bStr
	}
	return aStr, c.BoldGreen(bStr)
}

func printAirport(a aviation.Airport) {
	c := ui.New()
	fmt.Printf("%s %s\n", c.Bold(a.Name), c.Dim(fmt.Sprintf("(%s/%s)", orNA(a.IATA), orNA(a.ICAO))))
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintf(tw, "%s\t%s\n", c.Dim("City:"), a.City)
	fmt.Fprintf(tw, "%s\t%s\n", c.Dim("Country:"), c.Badge(a.Country))
	fmt.Fprintf(tw, "%s\t%.4f, %.4f\n", c.Dim("Location:"), a.Latitude, a.Longitude)
	tw.Flush()
}

// printBarChart renders labeled counts as a horizontal bar chart, longest bar first.
func printBarChart(c ui.Colorizer, entries []aviation.CountEntry) {
	if len(entries) == 0 {
		return
	}
	max := entries[0].Count
	const barWidth = 30
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	for _, e := range entries {
		barLen := 0
		if max > 0 {
			barLen = e.Count * barWidth / max
		}
		if barLen == 0 && e.Count > 0 {
			barLen = 1
		}
		bar := c.Cyan(strings.Repeat("█", barLen))
		fmt.Fprintf(tw, "  %s\t%s\t%d\n", c.Badge(e.Name), bar, e.Count)
	}
	tw.Flush()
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
