// sun calculates the sunrise, sunset times, the current state (day/night) and polar conditions
package sun

import (
	"time"
	"math"
)

const (
	rad = math.Pi / 180
	daylightZenith = 90.833
)

var j2000 = time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)

// RiseSet returns local sunrise and sunset using the low-precision NOAA solar equations (good to
// about a minute)
func RiseSet(t time.Time, lat, lon float64, loc *time.Location) (rise, set time.Time, polar string, ok bool) {
	// anchor the solar calculations at local noon of the given day
	localNoon := time.Date(t.In(loc).Year(), t.In(loc).Month(), t.In(loc).Day(), 12, 0, 0, 0, loc)
	decl, eqt := sun(localNoon)

	cosH := (math.Cos(daylightZenith*rad) - math.Sin(lat*rad)*math.Sin(decl)) /
		(math.Cos(lat*rad) * math.Cos(decl))
	// polar conditions
	if cosH < -1 {
		return time.Time{}, time.Time{}, "day", false // sun always up
	}
	if cosH > 1 {
		return time.Time{}, time.Time{}, "night", false // sun always down
	}

	// half-day length in minutes -> duration.
	halfDay := time.Duration(math.Acos(cosH) / rad * 4 * float64(time.Minute))

	// solar noon in UTC, expressed as minutes after UTC midnight
	//
	// the local day may map to a different UTC day (e.g. UTC+13), so
	// build all three candidates and keep the one closest to local
	// noon; that is always the correct calendar day
	utcMidnight := localNoon.UTC().Truncate(24 * time.Hour)
	noonOff := time.Duration((720 - 4*lon - eqt) * float64(time.Minute))
	noon := nearest(localNoon,
		utcMidnight.Add(noonOff-24*time.Hour),
		utcMidnight.Add(noonOff),
		utcMidnight.Add(noonOff+24*time.Hour))

	return noon.Add(-halfDay), noon.Add(halfDay), "", true
}

// nearest returns the candidate closest to ref.
func nearest(ref, a, b, c time.Time) time.Time {
	best, bestD := a, absDur(a.Sub(ref))
	if d := absDur(b.Sub(ref)); d < bestD {
		best, bestD = b, d
	}
	if d := absDur(c.Sub(ref)); d < bestD {
		best = c
	}
	return best
}

func absDur(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

// sun returns the solar declination (radians) and the equation of time
// (minutes) for the given instant, from the NOAA low-precision series
func sun(t time.Time) (decl, eqt float64) {
	jc := float64(t.Unix()-j2000.Unix()) / (86400 * 36525) // centuries since J2000.0

	L := math.Mod(280.46646+36000.76983*jc, 360) // mean longitude, degrees
	if L < 0 {
		L += 360
	}
	M := 357.52911 + 35999.05029*jc // mean anomaly
	e := 0.016708634 - 0.000042037*jc // orbital eccentricity
	C := math.Sin(M*rad)*(1.914602-0.004817*jc) +
		math.Sin(2*M*rad)*0.019993 // equation of center

	lambda := L + C - 0.00569 // apparent longitude
	eps := 23.439291 - 0.0130042*jc // obliquity of the ecliptic

	decl = math.Asin(math.Sin(eps*rad) * math.Sin(lambda*rad))

	y := math.Tan(eps * rad / 2) * math.Tan(eps * rad / 2)
	eqt = (y*math.Sin(2*L*rad) - 2*e*math.Sin(M*rad)) / rad * 4
	return decl, eqt
}
