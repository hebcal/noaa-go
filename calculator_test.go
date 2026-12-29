/*
 * noaa-go - a Go port of the KosherJava Zmanim solar-position calculators
 * Go port Copyright © 2026 Michael J. Radwin
 *
 * Licensed under the GNU Lesser General Public License, version 2.1.
 */

package noaa

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestCalculatorNames(t *testing.T) {
	if got := NewNOAACalculator().GetCalculatorName(); got != "US National Oceanic and Atmospheric Administration Algorithm" {
		t.Errorf("NOAA name = %q", got)
	}
	if got := NewMeeusCalculator().GetCalculatorName(); got != "Jean Meeus Higher-Accuracy (VSOP87) Algorithm" {
		t.Errorf("Meeus name = %q", got)
	}
}

func TestNewGeoLocationValidation(t *testing.T) {
	tests := []struct {
		name           string
		lat, lon, elev float64
		wantErr        bool
		wantField      string
	}{
		{"ok", 40, -74, 0, false, ""},
		{"lat too high", 91, 0, 0, true, "latitude"},
		{"lat too low", -91, 0, 0, true, "latitude"},
		{"lat NaN", math.NaN(), 0, 0, true, "latitude"},
		{"lon too high", 0, 181, 0, true, "longitude"},
		{"lon too low", 0, -181, 0, true, "longitude"},
		{"elev negative", 0, 0, -1, true, "elevation"},
		{"elev NaN", 0, 0, math.NaN(), true, "elevation"},
		{"elev inf", 0, 0, math.Inf(1), true, "elevation"},
		{"boundary lat/lon ok", 90, 180, 5, false, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewGeoLocation(tc.name, tc.lat, tc.lon, tc.elev, time.UTC)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				var ive *InvalidValueError
				if !errors.As(err, &ive) {
					t.Fatalf("expected *InvalidValueError, got %T", err)
				}
				if ive.Field != tc.wantField {
					t.Errorf("field = %q, want %q", ive.Field, tc.wantField)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestHorizonElevation(t *testing.T) {
	g, err := NewGeoLocationWithHorizon("Jerusalem", 31.76904, 35.21633, 754, 1000, 300, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if got := g.GetSunriseElevation(); got != 0 { // horizon higher than the observer
		t.Errorf("GetSunriseElevation = %v, want 0", got)
	}
	if got := g.GetSunsetElevation(); got != 454 {
		t.Errorf("GetSunsetElevation = %v, want 454", got)
	}

	for _, bad := range []float64{-1, math.NaN(), math.Inf(1)} {
		for field, h := range map[string][2]float64{
			"horizonElevationAtSunrise": {bad, 0},
			"horizonElevationAtSunset":  {0, bad},
		} {
			_, err := NewGeoLocationWithHorizon("x", 0, 0, 0, h[0], h[1], time.UTC)
			var ive *InvalidValueError
			if !errors.As(err, &ive) || ive.Field != field {
				t.Errorf("%s=%v: got error %v", field, bad, err)
			}
		}
	}
}

func TestGreenwichDefault(t *testing.T) {
	g := NewGeoLocationGreenwich()
	if g.Latitude != 51.4772 || g.Longitude != 0 {
		t.Errorf("unexpected Greenwich coords: %v, %v", g.Latitude, g.Longitude)
	}
}

func TestSetSolarRadius(t *testing.T) {
	c := NewNOAACalculator()
	if !c.IsUseApparentSolarRadius() {
		t.Fatal("expected apparent solar radius on by default")
	}
	if err := c.SetSolarRadius(15.0 / 60.0); err != nil {
		t.Fatalf("SetSolarRadius: %v", err)
	}
	if c.IsUseApparentSolarRadius() {
		t.Error("SetSolarRadius should disable apparent solar radius mode")
	}
	if got := c.GetSolarRadius(); math.Abs(got-15.0/60.0) > 1e-12 {
		t.Errorf("GetSolarRadius = %v", got)
	}
	// negative / NaN should error
	if err := c.SetSolarRadius(-1); err == nil {
		t.Error("expected error for negative solar radius")
	}
	if err := c.SetSolarRadius(math.NaN()); err == nil {
		t.Error("expected error for NaN solar radius")
	}
}

// TestFixedSolarRadiusAffectsSunrise verifies the fixed solar radius path
// (useApparentSolarRadius = false) produces a slightly different sunrise than the
// default date-based apparent radius.
func TestFixedSolarRadiusAffectsSunrise(t *testing.T) {
	geo := mustGeo("Lakewood", 40.09789, -74.21764, 0, "UTC")
	date := dateUTC(2025, 1, 3) // near perihelion, where apparent radius differs most from 16'

	apparent := NewNOAACalculator()
	fixed := NewNOAACalculator()
	if err := fixed.SetSolarRadius(16.0 / 60.0); err != nil {
		t.Fatal(err)
	}

	a := apparent.GetUTCSunrise(date, geo, GeometricZenith, false)
	f := fixed.GetUTCSunrise(date, geo, GeometricZenith, false)
	if a == f {
		t.Error("expected apparent vs fixed solar radius to differ at perihelion")
	}
	// but only by a tiny amount (seconds)
	if math.Abs(a-f) > 1.0/60.0 { // > 1 minute would be wrong
		t.Errorf("apparent vs fixed sunrise differ too much: %v vs %v", a, f)
	}
}

func TestApparentSolarRadiusZeroDate(t *testing.T) {
	c := NewNOAACalculator()
	if got := c.GetApparentSolarRadius(time.Time{}); math.Abs(got-16.0/60.0) > 1e-12 {
		t.Errorf("zero-date apparent solar radius = %v, want %v", got, 16.0/60.0)
	}
	// Feb 29 should reuse the Feb 28 value.
	feb28 := c.GetApparentSolarRadius(dateUTC(2024, 2, 28))
	feb29 := c.GetApparentSolarRadius(dateUTC(2024, 2, 29))
	if feb28 != feb29 {
		t.Errorf("Feb 29 (%v) should reuse Feb 28 value (%v)", feb29, feb28)
	}
}

func TestTimeAtAzimuthInvalid(t *testing.T) {
	geo := mustGeo("Lakewood", 40.09789, -74.21764, 0, "UTC")
	for _, calc := range []Calculator{NewNOAACalculator(), NewMeeusCalculator()} {
		if _, err := calc.GetTimeAtAzimuth(dateUTC(2025, 6, 21), geo, 123); err == nil {
			t.Errorf("%s: expected error for azimuth 123", calc.GetCalculatorName())
		}
		if _, err := calc.GetTimeAtAzimuth(dateUTC(2025, 6, 21), geo, 90); err != nil {
			t.Errorf("%s: unexpected error for azimuth 90: %v", calc.GetCalculatorName(), err)
		}
	}
}

// TestSunriseBeforeSunset is a sanity check independent of the golden data.
func TestSunriseBeforeSunset(t *testing.T) {
	geo := mustGeo("Lakewood", 40.09789, -74.21764, 0, "UTC")
	for _, calc := range []Calculator{NewNOAACalculator(), NewMeeusCalculator()} {
		date := dateUTC(2025, 3, 20) // near equinox
		rise := calc.GetUTCSunrise(date, geo, GeometricZenith, false)
		set := calc.GetUTCSunset(date, geo, GeometricZenith, false)
		if rise >= set {
			t.Errorf("%s: sunrise %v not before sunset %v", calc.GetCalculatorName(), rise, set)
		}
		// Near the equinox at 40°N the day length should be about 12 hours.
		if dayLen := set - rise; dayLen < 11.8 || dayLen > 12.4 {
			t.Errorf("%s: equinox day length %v hours out of expected range", calc.GetCalculatorName(), dayLen)
		}
	}
}

// TestNOAAvsMeeusAgree confirms the two algorithms agree to within a couple of
// minutes for a mid-latitude sunrise/sunset, a good cross-check that neither has
// a gross error.
func TestNOAAvsMeeusAgree(t *testing.T) {
	geo := mustGeo("Lakewood", 40.09789, -74.21764, 0, "UTC")
	date := dateUTC(2025, 6, 21)
	noaa := NewNOAACalculator()
	meeus := NewMeeusCalculator()
	for _, ev := range []string{"rise", "set"} {
		var n, m float64
		if ev == "rise" {
			n = noaa.GetUTCSunrise(date, geo, GeometricZenith, false)
			m = meeus.GetUTCSunrise(date, geo, GeometricZenith, false)
		} else {
			n = noaa.GetUTCSunset(date, geo, GeometricZenith, false)
			m = meeus.GetUTCSunset(date, geo, GeometricZenith, false)
		}
		if diff := math.Abs(n-m) * 60; diff > 2 { // minutes
			t.Errorf("%s: NOAA %v and Meeus %v differ by %.2f minutes", ev, n, m, diff)
		}
	}
}

func TestDeltaTToggle(t *testing.T) {
	geo := mustGeo("Lakewood", 40.09789, -74.21764, 0, "UTC")
	date := dateUTC(2025, 6, 21)
	withDT := NewMeeusCalculator()
	withoutDT := NewMeeusCalculator()
	withoutDT.SetApplyDeltaT(false)
	if !withDT.IsApplyDeltaT() || withoutDT.IsApplyDeltaT() {
		t.Fatal("SetApplyDeltaT/IsApplyDeltaT not wired correctly")
	}
	a := withDT.GetUTCSunrise(date, geo, GeometricZenith, false)
	b := withoutDT.GetUTCSunrise(date, geo, GeometricZenith, false)
	if a == b {
		t.Error("expected deltaT to change the sunrise time")
	}
}

// TestElevationAffectsSunrise confirms that adjusting for a positive elevation
// makes sunrise earlier and sunset later.
func TestElevationAffectsSunrise(t *testing.T) {
	geo := mustGeo("Jerusalem", 31.76904, 35.21633, 754, "UTC")
	date := dateUTC(2025, 6, 21)
	c := NewNOAACalculator()
	riseSea := c.GetUTCSunrise(date, geo, GeometricZenith, false)
	riseElev := c.GetUTCSunrise(date, geo, GeometricZenith, true)
	if !(riseElev < riseSea) {
		t.Errorf("elevation should make sunrise earlier: sea %v elev %v", riseSea, riseElev)
	}
	setSea := c.GetUTCSunset(date, geo, GeometricZenith, false)
	setElev := c.GetUTCSunset(date, geo, GeometricZenith, true)
	if !(setElev > setSea) {
		t.Errorf("elevation should make sunset later: sea %v elev %v", setSea, setElev)
	}
}

func TestJulianDay(t *testing.T) {
	// J2000.0 epoch: 2000-01-01 corresponds to JD 2451544.5 at 0h.
	if got := JulianDay(dateUTC(2000, 1, 1)); math.Abs(got-2451544.5) > 1e-9 {
		t.Errorf("JulianDay(2000-01-01) = %v, want 2451544.5", got)
	}
	if got := JulianCenturiesFromJulianDay(JulianDayJan1_2000); got != 0 {
		t.Errorf("JulianCenturiesFromJulianDay(J2000) = %v, want 0", got)
	}
}
