package helper

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ConverTime, convert time from unit to another unit time
// unit value : nanoseconds, microseconds, milliseconds, seconds, minutes, hours, days, weeks
func ConvertTime(value float64, fromUnit, toUnit string) float64 {
	unitToSecond := map[string]float64{
		"nanoseconds":  1e-9,
		"microseconds": 1e-6,
		"milliseconds": 1e-3,
		"seconds":      1,
		"minutes":      60,
		"hours":        3600,
		"days":         86400,
		"weeks":        604800,
	}

	// Check if units are valid
	fromFactor, fromExists := unitToSecond[fromUnit]
	toFactor, toExists := unitToSecond[toUnit]

	if !fromExists || !toExists {
		return 0
	}

	// Convert the value
	valueInSeconds := value * fromFactor
	convertedValue := valueInSeconds / toFactor

	return convertedValue
}

func ConvertSecondToHumanTime(seconds int64) string {
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60
	secs := seconds % 60

	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, secs)
}

func RemoveUnitMeasurement(value string) (float64, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return 0, nil
	}

	parts := strings.Fields(value)
	if len(parts) != 2 {
		return 0, fmt.Errorf("invalid value format: %s", value)
	}

	numValue, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0, err
	}

	return numValue, nil
}

func DecimalRound(num float64) int {
	return int(num + math.Copysign(0.5, num))
}

func DecimalDigit(num float64, digits int) float64 {
	output := math.Pow(10, float64(digits))
	return float64(DecimalRound(num*output)) / output
}

func Capitalize(s string) string {
	s = strings.ToLower(s)
	var result string
	for i, v := range s {
		if i == 0 || s[i-1] == ' ' {
			result += strings.ToUpper(string(v))
		} else {
			result += string(v)
		}
	}
	return result
}
