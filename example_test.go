/*
 * noaa-go - a Go port of the KosherJava Zmanim solar-position calculators
 * Go port Copyright © 2026 Michael J. Radwin
 *
 * Licensed under the GNU Lesser General Public License, version 2.1.
 */

package noaa_test

import (
	"fmt"
	"time"

	noaa "github.com/hebcal/noaa-go"
)

// ExampleNOAACalculator demonstrates calculating sunrise, solar noon and sunset
// for Lakewood, NJ. UTC times are returned in 24-hour decimal format
// (5.75 == 05:45:00).
func ExampleNOAACalculator() {
	geo, err := noaa.NewGeoLocation("Lakewood, NJ", 40.09789, -74.21764, 0, time.UTC)
	if err != nil {
		panic(err)
	}
	calc := noaa.NewNOAACalculator()
	date := time.Date(2025, time.June, 21, 0, 0, 0, 0, time.UTC)

	sunrise := calc.GetUTCSunrise(date, geo, noaa.GeometricZenith, true)
	noon := calc.GetUTCNoon(date, geo)
	sunset := calc.GetUTCSunset(date, geo, noaa.GeometricZenith, true)

	fmt.Printf("sunrise %.4f  noon %.4f  sunset %.4f UTC\n", sunrise, noon, sunset)
	// Output: sunrise 9.4664  noon 16.9798  sunset 0.4931 UTC
}
