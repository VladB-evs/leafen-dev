package app

import (
	"strconv"
)

func pageMetadataOptionalStringHash(value *string) string {
	if value == nil {
		return "n;"
	}
	return "v" + strconv.Itoa(len(*value)) + ":" + *value + ";"
}
func pageMetadataOptionalIntHash(value *int) string {
	if value == nil {
		return "n;"
	}
	encoded := strconv.Itoa(*value)
	return "v" + strconv.Itoa(len(encoded)) + ":" + encoded + ";"
}
func pageMetadataOptionalFloatHash(value *float64) string {
	if value == nil {
		return "n;"
	}
	encoded := strconv.FormatFloat(*value, 'g', -1, 64)
	return "v" + strconv.Itoa(len(encoded)) + ":" + encoded + ";"
}
func pageMetadataOptionalBoolHash(value *bool) string {
	if value == nil {
		return "n;"
	}
	return "v" + strconv.FormatBool(*value) + ";"
}
