package validation

import (
	"errors"
	"math"
)

var (
	ErrInvalidOperator = errors.New("invalid operator")
	ErrDivisionByZero  = errors.New("division by zero")
	ErrInvalidOperand  = errors.New("invalid operand")
)

// ValidateCalculateRequest validates a calculation request
func ValidateCalculateRequest(operand1, operand2 float64, operator string) error {
	// Check for invalid operands (NaN, Inf)
	if math.IsNaN(operand1) || math.IsInf(operand1, 0) {
		return ErrInvalidOperand
	}
	if math.IsNaN(operand2) || math.IsInf(operand2, 0) {
		return ErrInvalidOperand
	}

	// Validate operator
	switch operator {
	case "+", "-", "*", "/":
		// Valid operators
	default:
		return ErrInvalidOperator
	}

	// Check for division by zero
	if operator == "/" && operand2 == 0 {
		return ErrDivisionByZero
	}

	return nil
}

// IsValidOperator checks if an operator is supported
func IsValidOperator(operator string) bool {
	switch operator {
	case "+", "-", "*", "/":
		return true
	default:
		return false
	}
}

// GetSupportedOperators returns a list of supported operators
func GetSupportedOperators() []string {
	return []string{"+", "-", "*", "/"}
}
