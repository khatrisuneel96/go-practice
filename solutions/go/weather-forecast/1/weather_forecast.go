// Package weather provides simple weather forecast formatting.
package weather 

var (
	// CurrentCondition stores the current weather condition for a location.
	CurrentCondition string
	// CurrentLocation stores the location being forecasted.
	CurrentLocation  string
)

// Forecast updates the current location and condition and returns a formatted summary.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
