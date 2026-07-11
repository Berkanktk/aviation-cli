// Package data embeds the aircraft and airport datasets shipped with the CLI binary.
package data

import _ "embed"

//go:embed aircraft.json
var AircraftJSON []byte

//go:embed airports.json
var AirportsJSON []byte
