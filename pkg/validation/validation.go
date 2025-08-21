package validation

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrMissingParameters = errors.New("required parameters are missing")
	ErrInvalidValue      = errors.New("invalid value provided")
	ErrLengthMismatch    = errors.New("arrays must have the same length")
)

type ValidationError struct {
	Field   string
	Value   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation failed for field '%s': %s", e.Field, e.Message)
}

func ValidateLabelsAndValues(labelsStr, valuesStr string) ([]string, []string, error) {
	if labelsStr == "" || valuesStr == "" {
		return nil, nil, ErrMissingParameters
	}

	labels := strings.Split(labelsStr, ",")
	valueStrs := strings.Split(valuesStr, ",")

	if len(labels) != len(valueStrs) {
		return nil, nil, ErrLengthMismatch
	}

	// Trim whitespace
	for i := range labels {
		labels[i] = strings.TrimSpace(labels[i])
	}
	for i := range valueStrs {
		valueStrs[i] = strings.TrimSpace(valueStrs[i])
	}

	return labels, valueStrs, nil
}

func ValidateXYValues(xValuesStr, yValuesStr string) ([]string, []string, error) {
	if xValuesStr == "" || yValuesStr == "" {
		return nil, nil, fmt.Errorf("x_values and y_values query parameters are required")
	}

	xValues := strings.Split(xValuesStr, ",")
	yValues := strings.Split(yValuesStr, ",")

	if len(xValues) != len(yValues) {
		return nil, nil, ErrLengthMismatch
	}

	// Trim whitespace
	for i := range xValues {
		xValues[i] = strings.TrimSpace(xValues[i])
	}
	for i := range yValues {
		yValues[i] = strings.TrimSpace(yValues[i])
	}

	return xValues, yValues, nil
}

func ParseFloat(value string) (float64, error) {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0, ValidationError{
			Field:   "numeric_value",
			Value:   value,
			Message: "must be a valid number",
		}
	}
	return parsed, nil
}

func ValidateImageDimensions(width, height, maxWidth, maxHeight int) error {
	if width <= 0 || width > maxWidth {
		return ValidationError{
			Field:   "width",
			Value:   strconv.Itoa(width),
			Message: fmt.Sprintf("must be between 1 and %d pixels", maxWidth),
		}
	}

	if height <= 0 || height > maxHeight {
		return ValidationError{
			Field:   "height",
			Value:   strconv.Itoa(height),
			Message: fmt.Sprintf("must be between 1 and %d pixels", maxHeight),
		}
	}

	return nil
}