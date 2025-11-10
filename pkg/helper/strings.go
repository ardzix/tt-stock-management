package helper

import (
	"reflect"
	"strings"
)

// isValidColumn are checker for column are valid attribute of model
func IsValidColumn(col string, model interface{}) bool {
	// Get the type of the struct
	t := reflect.TypeOf(model)

	// Iterate over the struct fields
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Check if the field name matches the provided column name
		if field.Name == col {
			return true
		}

		// Check if the struct tag (e.g., json tag) matches the provided column name
		jsonTag := field.Tag.Get("json")
		if jsonTag != "" && strings.Split(jsonTag, ",")[0] == col {
			return true
		}
	}
	return false
}

// checkColumnType are checker for column type in model
func CheckColumnType(col string, model interface{}, colType string) bool {
	// Get the type of the struct
	t := reflect.TypeOf(model)

	// Iterate over the struct fields
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Check if the field name matches the provided column name
		if field.Name == col {
			return field.Type.Name() == colType
		}

		// Check if the struct tag (e.g., json tag) matches the provided column name
		jsonTag := field.Tag.Get("json")
		if jsonTag != "" && strings.Split(jsonTag, ",")[0] == col {
			return field.Type.Name() == colType
		}
	}
	return false
}

// lowerValues are convert values to lower string
func LowerValues(values []string) []string {
	for i, v := range values {
		values[i] = strings.ToLower(v)
	}
	return values
}
