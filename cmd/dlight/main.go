// Command daylight computes sunrise and sunset times for a given location and
// prints them to standart output
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	_ "time/tzdata" // import for selfcontained binary; can be removed

	"daylight/internal/sun"
	"daylight/internal/types"
	"daylight/internal/version"
)

type output int

const (
	timeFmt = "15:04"
	human   output = iota
	machine
)

type Results struct {
	Rise time.Time    `json:"sunrise_time"`
	Set time.Time     `json:"sunset_time"`
	State types.State `json:"current_state"`
}

func main() {
	coord := types.Coordinates{}
	
	flag.Var(&coord, "location", "coordinates as 'latitude:longitude' (required)")

	tz := flag.String("time-zone", "", "IANA time zone name, e.g. Europe/Berlin")
	state := flag.Bool("state", false, "print the current state (day/night)")
	rise := flag.Bool("sunrise", false, "print the current sunrise time")
	set := flag.Bool("sunset", false, "print the current sunset time")
	jsonOut := flag.Bool("json", false, "output everything as JSON")
	verbose := flag.Bool("verbose", false, "enable logging")
	v := flag.Bool("v", false, "print version")

	flag.Parse()

	if *v {
		fmt.Printf("daylight v%s\n", version.Version)
		os.Exit(0)
	}

	log.SetOutput(io.Discard)
	if *verbose {
		log.SetOutput(os.Stderr)
	}
	
	// if there is no time zone given: default to the systems time zone
	loc := time.Local
	if *tz != "" {
		var err error
		loc, err = time.LoadLocation(*tz)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid/unknown time zone: %s\n", err)
			os.Exit(1)
		}
	}
	
	// if json output is not selected default to human ouput
	outputType := human
	if *jsonOut {
		outputType = machine
	}

	res := Results{}
	res.Evaluate(time.Now(), coord, loc)

	switch {
	case *state:
		fmt.Printf("%s\n", res.State)
	case *rise:
		fmt.Printf("%s\n", res.Rise.Format(timeFmt))
	case *set:
		fmt.Printf("%s\n", res.Set.Format(timeFmt))
	default:
		res.Dump(outputType)
	}
	os.Exit(0)
}

// Evalute sets the results
func (r *Results) Evaluate(now time.Time, coord types.Coordinates, loc *time.Location) {
	rise, set, polarStr, ok := sun.RiseSet(now, coord.Lat, coord.Lon, loc)
	r.Rise = rise.In(loc)
	r.Set = set.In(loc)
	polar := types.State(polarStr)
	if !ok {
		log.Printf("polar condition: %s, no transition today", polar)
		r.State = polar
		return
	}

	switch {
	case now.Before(rise):
		r.State = types.Night
	case now.Before(set):
		r.State = types.Day
	default:
		r.State = types.Night
	}
}

// Dump outputs the data to stdout in different formats
func (r Results) Dump(o output) {
	switch o {
		case machine:
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(r); err != nil {
				log.Fatal(err)
			}
		default:
			fmt.Printf("%-10s%s\n", "sunrise:",  r.Rise.Format(timeFmt))
			fmt.Printf("%-10s%s\n", "sunset:",  r.Set.Format(timeFmt))
			fmt.Printf("%-10s%s\n", "state:",  r.State)
	}
}
