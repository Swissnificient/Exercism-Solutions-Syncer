// Package weather provides tools to calculate weather forecast to and from 
// weather.
package weather 

var (
    // CurrentCondition stores the current weather condition in Goblinocus as a string type
    // it can be used to compare or reference weather conditions.
	CurrentCondition string 

    // CurrentLocation stores the current location in Goblinocus.
	CurrentLocation  string
)
// Forecast returns the string value of containing the current location
// current weather condiion and the current condition.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
