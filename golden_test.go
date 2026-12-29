/*
 * noaa-go - a Go port of the KosherJava Zmanim solar-position calculators
 * Go port Copyright © 2026 Michael J. Radwin
 *
 * Licensed under the GNU Lesser General Public License, version 2.1.
 */

package noaa

import (
	"bufio"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The golden data in testdata/golden.txt was produced by running the original
// KosherJava Java code (NOAACalculator, MeeusCalculator, GeoLocation) under
// Java 21. Each Go result is required to match the Java double output to within
// a tight tolerance, confirming that the port is faithful to the source.

const (
	// riseSetTol is the tolerance in fractional hours for rise/set/noon/midnight
	// and azimuth-time results. 1e-7 hours is about 0.36 milliseconds.
	riseSetTol = 1e-7
	// angleTol is the tolerance in degrees for elevation, azimuth and geodesic
	// results.
	angleTol = 1e-7
)

func parseF(t *testing.T, s string) float64 {
	t.Helper()
	if s == "NaN" {
		return math.NaN()
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatalf("parsing %q: %v", s, err)
	}
	return f
}

// closeEnough reports whether got and want agree within tol, treating two NaNs
// as equal.
func closeEnough(got, want, tol float64) bool {
	if math.IsNaN(want) || math.IsNaN(got) {
		return math.IsNaN(want) && math.IsNaN(got)
	}
	return math.Abs(got-want) <= tol
}

// dateUTC builds a time.Time for the given calendar date at 00:00 UTC. Only the
// year/month/day are used by the date-based calculators.
func dateUTC(y, m, d int) time.Time {
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}

func calcFor(name string) Calculator {
	if name == "noaa" {
		return NewNOAACalculator()
	}
	return NewMeeusCalculator()
}

func TestGolden(t *testing.T) {
	f, err := os.Open("testdata/golden.txt")
	if err != nil {
		t.Fatalf("open golden: %v", err)
	}
	defer f.Close()

	var counts = map[string]int{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p := strings.Split(line, ",")
		switch p[0] {
		case "RS": // calc,loc,lat,lon,elev,zone,y,m,d,zenith,adjElev,sunrise,sunset
			calc := calcFor(p[1])
			lat := parseF(t, p[3])
			lon := parseF(t, p[4])
			elev := parseF(t, p[5])
			y, _ := strconv.Atoi(p[7])
			mo, _ := strconv.Atoi(p[8])
			d, _ := strconv.Atoi(p[9])
			zenith := parseF(t, p[10])
			adj := p[11] == "true"
			wantRise := parseF(t, p[12])
			wantSet := parseF(t, p[13])
			geo := &GeoLocation{Name: p[2], Latitude: lat, Longitude: lon, Elevation: elev, TimeZone: time.UTC}
			date := dateUTC(y, mo, d)
			gotRise := calc.GetUTCSunrise(date, geo, zenith, adj)
			gotSet := calc.GetUTCSunset(date, geo, zenith, adj)
			if !closeEnough(gotRise, wantRise, riseSetTol) {
				t.Errorf("%s sunrise %s %d-%02d-%02d z=%.4f adj=%v: got %.10f want %.10f", p[1], p[2], y, mo, d, zenith, adj, gotRise, wantRise)
			}
			if !closeEnough(gotSet, wantSet, riseSetTol) {
				t.Errorf("%s sunset %s %d-%02d-%02d z=%.4f adj=%v: got %.10f want %.10f", p[1], p[2], y, mo, d, zenith, adj, gotSet, wantSet)
			}
			counts["RS"]++

		case "HE": // calc,loc,lat,lon,elev,horizonRise,horizonSet,y,m,d,zenith,adjElev,sunrise,sunset
			calc := calcFor(p[1])
			geo, err := NewGeoLocationWithHorizon(p[2], parseF(t, p[3]), parseF(t, p[4]), parseF(t, p[5]),
				parseF(t, p[6]), parseF(t, p[7]), time.UTC)
			if err != nil {
				t.Fatalf("%s: %v", line, err)
			}
			y, _ := strconv.Atoi(p[8])
			mo, _ := strconv.Atoi(p[9])
			d, _ := strconv.Atoi(p[10])
			date := dateUTC(y, mo, d)
			zenith := parseF(t, p[11])
			adj := p[12] == "true"
			if got, want := calc.GetUTCSunrise(date, geo, zenith, adj), parseF(t, p[13]); !closeEnough(got, want, riseSetTol) {
				t.Errorf("sunrise %s: got %.10f want %.10f", line, got, want)
			}
			if got, want := calc.GetUTCSunset(date, geo, zenith, adj), parseF(t, p[14]); !closeEnough(got, want, riseSetTol) {
				t.Errorf("sunset %s: got %.10f want %.10f", line, got, want)
			}
			counts["HE"]++

		case "NM": // calc,loc,y,m,d,noon,midnight
			calc := calcFor(p[1])
			y, _ := strconv.Atoi(p[3])
			mo, _ := strconv.Atoi(p[4])
			d, _ := strconv.Atoi(p[5])
			wantNoon := parseF(t, p[6])
			wantMid := parseF(t, p[7])
			geo := geoForName(p[2])
			date := dateUTC(y, mo, d)
			if got := calc.GetUTCNoon(date, geo); !closeEnough(got, wantNoon, riseSetTol) {
				t.Errorf("%s noon %s %d-%02d-%02d: got %.10f want %.10f", p[1], p[2], y, mo, d, got, wantNoon)
			}
			if got := calc.GetUTCMidnight(date, geo); !closeEnough(got, wantMid, riseSetTol) {
				t.Errorf("%s midnight %s %d-%02d-%02d: got %.10f want %.10f", p[1], p[2], y, mo, d, got, wantMid)
			}
			counts["NM"]++

		case "EA": // calc,loc,epochSec,elevation,azimuth
			calc := calcFor(p[1])
			epoch, _ := strconv.ParseInt(p[3], 10, 64)
			wantElev := parseF(t, p[4])
			wantAz := parseF(t, p[5])
			geo := geoForName(p[2])
			inst := time.Unix(epoch, 0).UTC()
			if got := calc.GetSolarElevation(inst, geo); !closeEnough(got, wantElev, angleTol) {
				t.Errorf("%s elevation %s @%d: got %.10f want %.10f", p[1], p[2], epoch, got, wantElev)
			}
			if got := calc.GetSolarAzimuth(inst, geo); !closeEnough(got, wantAz, angleTol) {
				t.Errorf("%s azimuth %s @%d: got %.10f want %.10f", p[1], p[2], epoch, got, wantAz)
			}
			counts["EA"]++

		case "AZ": // calc,loc,y,m,d,az,time
			calc := calcFor(p[1])
			y, _ := strconv.Atoi(p[3])
			mo, _ := strconv.Atoi(p[4])
			d, _ := strconv.Atoi(p[5])
			az := parseF(t, p[6])
			want := parseF(t, p[7])
			geo := geoForName(p[2])
			got, err := calc.GetTimeAtAzimuth(dateUTC(y, mo, d), geo, az)
			if err != nil {
				t.Errorf("%s timeAtAzimuth %s: unexpected error %v", p[1], p[2], err)
			}
			if !closeEnough(got, want, riseSetTol) {
				t.Errorf("%s timeAtAzimuth %s %d-%02d-%02d az=%.0f: got %.10f want %.10f", p[1], p[2], y, mo, d, az, got, want)
			}
			counts["AZ"]++

		case "AR": // y,m,d,radius
			y, _ := strconv.Atoi(p[1])
			mo, _ := strconv.Atoi(p[2])
			d, _ := strconv.Atoi(p[3])
			want := parseF(t, p[4])
			calc := NewNOAACalculator()
			if got := calc.GetApparentSolarRadius(dateUTC(y, mo, d)); !closeEnough(got, want, angleTol) {
				t.Errorf("apparentSolarRadius %d-%02d-%02d: got %.10f want %.10f", y, mo, d, got, want)
			}
			counts["AR"]++

		case "GE": // name1,name2,dist,initBearing,finalBearing,rhumbBearing,rhumbDist
			a, b := geoPair(p[1], p[2])
			wantDist := parseF(t, p[3])
			wantInit := parseF(t, p[4])
			wantFinal := parseF(t, p[5])
			wantRhumbB := parseF(t, p[6])
			wantRhumbD := parseF(t, p[7])
			if got := a.GetGeodesicDistance(b); !closeEnough(got, wantDist, 1e-4) {
				t.Errorf("geodesicDistance %s->%s: got %.6f want %.6f", p[1], p[2], got, wantDist)
			}
			if got := a.GetGeodesicInitialBearing(b); !closeEnough(got, wantInit, angleTol) {
				t.Errorf("geodesicInitialBearing %s->%s: got %.10f want %.10f", p[1], p[2], got, wantInit)
			}
			if got := a.GetGeodesicFinalBearing(b); !closeEnough(got, wantFinal, angleTol) {
				t.Errorf("geodesicFinalBearing %s->%s: got %.10f want %.10f", p[1], p[2], got, wantFinal)
			}
			if got := a.GetRhumbLineBearing(b); !closeEnough(got, wantRhumbB, angleTol) {
				t.Errorf("rhumbLineBearing %s->%s: got %.10f want %.10f", p[1], p[2], got, wantRhumbB)
			}
			if got := a.GetRhumbLineDistance(b); !closeEnough(got, wantRhumbD, 1e-4) {
				t.Errorf("rhumbLineDistance %s->%s: got %.6f want %.6f", p[1], p[2], got, wantRhumbD)
			}
			counts["GE"]++

		case "LM": // loc,y,m,d,localMeanTimeOffsetMillis,antimeridianAdj
			y, _ := strconv.Atoi(p[2])
			mo, _ := strconv.Atoi(p[3])
			d, _ := strconv.Atoi(p[4])
			wantOffset, _ := strconv.ParseInt(p[5], 10, 64)
			wantAdj, _ := strconv.Atoi(p[6])
			geo := geoForName(p[1])
			inst := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, geo.TimeZone)
			if got := geo.GetLocalMeanTimeOffset(inst).Milliseconds(); got != wantOffset {
				t.Errorf("localMeanTimeOffset %s %d-%02d-%02d: got %d want %d", p[1], y, mo, d, got, wantOffset)
			}
			if got := geo.GetAntimeridianAdjustment(inst); got != wantAdj {
				t.Errorf("antimeridianAdjustment %s %d-%02d-%02d: got %d want %d", p[1], y, mo, d, got, wantAdj)
			}
			counts["LM"]++
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan: %v", err)
	}
	total := 0
	for _, c := range counts {
		total += c
	}
	if total == 0 {
		t.Fatal("no golden cases were exercised")
	}
	t.Logf("verified golden cases: %v (total %d)", counts, total)
}

// geoLocations mirrors the locations used by the Java Golden harness, keyed by
// name, so tests that reference a location by name can reconstruct it.
var geoLocations = map[string]*GeoLocation{
	"Lakewood":  mustGeo("Lakewood", 40.09789, -74.21764, 0, "America/New_York"),
	"Jerusalem": mustGeo("Jerusalem", 31.76904, 35.21633, 754, "Asia/Jerusalem"),
	"London":    mustGeo("London", 51.50853, -0.12574, 0, "Europe/London"),
	"Sydney":    mustGeo("Sydney", -33.86785, 151.20732, 0, "Australia/Sydney"),
	"Tromso":    mustGeo("Tromso", 69.67, 19.05, 0, "Europe/Oslo"),
	"Anchorage": mustGeo("Anchorage", 61.21806, -149.90028, 0, "America/Anchorage"),
	"Greenwich": mustGeo("Greenwich", 51.4772, 0.0, 0, "GMT"),
}

// geoPairs mirrors the location pairs used by the Java geodesic tests.
var geoPairs = map[string]*GeoLocation{
	"Lakewood":  mustGeo("Lakewood", 40.09789, -74.21764, 0, "GMT"),
	"Jerusalem": mustGeo("Jerusalem", 31.76904, 35.21633, 0, "GMT"),
	"London":    mustGeo("London", 51.50853, -0.12574, 0, "GMT"),
	"NewYork":   mustGeo("NewYork", 40.71427, -74.00597, 0, "GMT"),
	"Sydney":    mustGeo("Sydney", -33.86785, 151.20732, 0, "GMT"),
	"Tokyo":     mustGeo("Tokyo", 35.6895, 139.69171, 0, "GMT"),
}

func geoForName(name string) *GeoLocation {
	g, ok := geoLocations[name]
	if !ok {
		panic("unknown location " + name)
	}
	return g
}

func geoPair(a, b string) (*GeoLocation, *GeoLocation) {
	return geoPairs[a], geoPairs[b]
}

func mustGeo(name string, lat, lon, elev float64, tzid string) *GeoLocation {
	tz, err := time.LoadLocation(tzid)
	if err != nil {
		panic(err)
	}
	g, err := NewGeoLocation(name, lat, lon, elev, tz)
	if err != nil {
		panic(err)
	}
	return g
}
