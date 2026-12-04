// Command daylightd is a daemon that runs commands at dawn and dusk
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	_ "time/tzdata" // import for selfcontained binary; can be removed

	"daylight/internal/sun"
	"daylight/internal/types"
	"daylight/internal/version"
)

const (
	maxSleep = 15 * time.Minute      // Max. threshold for the sleep timer
	scriptTimeout = 30 * time.Second // Timeout for commands run by the daemon
)

type Offsets struct {
	rise, set time.Duration
}

func main() {
	coord := types.Coordinates{} // location coordinates 
	offst := Offsets{}           // offsets for sunrise and sunset

	flag.Var(&coord, "location", "coordinates as 'latitude:longitude' (required)")
	flag.DurationVar(&offst.rise, "sunrise-offset", 0, "offset the sunrise time in minutes")
	flag.DurationVar(&offst.set, "sunset-offset", 0, "offset the sunset time in minutes")

	tz := flag.String("time-zone", "", "IANA time zone name, e.g. Europe/Berlin")
	com := flag.String("command", "", "command to run at dusk and dawn")
	rCom := flag.String("sunrise-command", "", "command to run at sunrise")
	sCom := flag.String("sunset-command", "", "command to run at sunset")
	atStart := flag.Bool("at-start", false, "run commands on start not waiting for the first transition")
	verbose := flag.Bool("verbose", false, "enable debug logging")
	v := flag.Bool("v", false, "print version")

	flag.Parse()

	if *v {
		fmt.Printf("daylightd v%s\n", version.Version)
		os.Exit(0)
	}
	
	if *verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}

	// offsets outside the given range make no sense
	// TODO: dynamic ranges depending on the current day and night length make more sense
	if offst.rise > time.Duration(12 * time.Hour) { 
		fmt.Fprintf(os.Stderr, "sunrise offset %s out of range [-12h, 12h]\n", offst.rise)
		os.Exit(1)
	}
	if offst.set < time.Duration(-12 * time.Hour) {
		fmt.Fprintf(os.Stderr, "sunrise offset %s out of range [-12h, 12h]\n", offst.set)
		os.Exit(1)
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
	
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	have := types.Undef // current state: Day, Night or Undef until first successful run
	for {
		now := time.Now()
		want, next := evaluate(now, loc, coord, offst)

		var commands []string
		commands = append(commands, *com)
		if want == types.Day {
			commands = append(commands, *rCom)
		} else {
			commands = append(commands, *sCom)
		}

		if want != have || *atStart {
			failed := false
			for _, c := range commands {
				if c == "" {
					continue
				}
				if err := apply(ctx, c); err != nil {
					slog.Error("command failed",
						"command", c,
						"error", err)
					failed = true
				} else {
					slog.Info("ran command",
						slog.String("command", c))
				}
			}

			if !failed {
				have = want
			}
			*atStart = false
		}

		d := maxSleep
		if !next.IsZero() {
			if t := time.Until(next); t > 0 && t < d {
				d = t
			}
		}
		select {
		case <-ctx.Done():
			slog.Info("shutting down")
			return
		case <-time.After(d):
		}
	}
}

// evaluate returns the active state and the instant of the next sunrise/sunset
// transition.
func evaluate(now time.Time, loc *time.Location, coord types.Coordinates, offst Offsets) (types.State, time.Time) {
	rise, set, polarStr, ok := sun.RiseSet(now, coord.Lat, coord.Lon, loc)
	rise = rise.In(loc)
	set = set.In(loc)
	polar := types.State(polarStr)
	if !ok {
		slog.Warn("no transition, polar condition",
			slog.String("polar",  string(polar)))
		if polar == types.Day {
			return types.Day, time.Time{}
		}
		return types.Night, time.Time{}
	}

	slog.Info("calculated times for given location",
		slog.Float64("latitude", coord.Lat),
		slog.Float64("longitude", coord.Lon),
		slog.Time("sunrise", rise),
		slog.Time("sunset", set))

	// apply offset to transition times
	rise = rise.Add(offst.rise)
	set = set.Add(offst.set)
	slog.Debug("applied transition offsets",
		slog.Duration("sunrise_offset", offst.rise),
		slog.Time("sunrise", rise),
		slog.Duration("sunset_offset", offst.set),	
		slog.Time("sunset", set))

	switch {
	case now.Before(rise):
		slog.Debug("before sunrise",
			slog.String("state", string(types.Night)),
			slog.Time("sunrise", rise) )
		return types.Night, rise
	case now.Before(set):
		slog.Debug("before sunset",
			slog.String("state", string(types.Day)),
			slog.Time("sunset", set))
		return types.Day, set
	default: // after sunset
		slog.Debug("after sunset, no transition today",
			slog.String("state", string(types.Night)))
		return types.Night, time.Time{}
	}
}

// apply a command through `sh -c` with a timeout.
func apply(ctx context.Context, command string) error {
	cctx, cancel := context.WithTimeout(ctx, scriptTimeout)
	defer cancel()
	out, err := exec.CommandContext(cctx, "sh", "-c", command).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", command, err, bytes.TrimSpace(out))
	}
	return nil
}
