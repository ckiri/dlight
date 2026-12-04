// shared types of daylight and daylightd
package types

import (
	"fmt"
	"log/slog"
	"strings"
	"strconv"
)

type State string

const (
	Undef State = ""
	Day   State = "day"
	Night State = "night"
)

func (s State) LogValue() slog.Value {
	return slog.StringValue(string(s))
}

func (s State) String() string { return string(s) }

type Coordinates struct {
    Lat, Lon float64
    set       bool
}

func (c *Coordinates) String() string {
    if !c.set {
        return ""
    }
    return fmt.Sprintf("%.4f:%.4f", c.Lat, c.Lon)
}

func (c *Coordinates) Set(s string) error {
    latS, lonS, found := strings.Cut(s, ":")
    if !found {
        return fmt.Errorf("expected 'latitude:longitude', got %q", s)
    }
    lat, err := strconv.ParseFloat(latS, 64)
    if err != nil {
        return fmt.Errorf("invalid latitude %q", latS)
    }
    lon, err := strconv.ParseFloat(lonS, 64)
    if err != nil {
        return fmt.Errorf("invalid longitude %q", lonS)
    }
    if lat < -90 || lat > 90 {
        return fmt.Errorf("latitude %v out of range [-90, 90]", lat)
    }
    if lon < -180 || lon > 180 {
        return fmt.Errorf("longitude %v out of range [-180, 180]", lon)
    }
    c.Lat, c.Lon, c.set = lat, lon, true
    return nil
}

