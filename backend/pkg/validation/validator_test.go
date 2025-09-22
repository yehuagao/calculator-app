package validation

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateCalculateRequest(t *testing.T) {
	tests := []struct {
		name      string
		operand1  float64
		operand2  float64
		operator  string
		expectErr error
	}{
		{
			name:      "valid addition",
			operand1:  1.0,
			operand2:  2.0,
			operator:  "+",
			expectErr: nil,
		},
		{
			name:      "valid subtraction",
			operand1:  5.0,
			operand2:  3.0,
			operator:  "-",
			expectErr: nil,
		},
		{
			name:      "valid multiplication",
			operand1:  4.0,
			operand2:  7.0,
			operator:  "*",
			expectErr: nil,
		},
		{
			name:      "valid division",
			operand1:  10.0,
			operand2:  5.0,
			operator:  "/",
			expectErr: nil,
		},
		{
			name:      "invalid operator",
			operand1:  1.0,
			operand2:  2.0,
			operator:  "%",
			expectErr: ErrInvalidOperator,
		},
		{
			name:      "division by zero",
			operand1:  1.0,
			operand2:  0.0,
			operator:  "/",
			expectErr: ErrDivisionByZero,
		},
		{
			name:      "operand1 is NaN",
			operand1:  math.NaN(),
			operand2:  2.0,
			operator:  "+",
			expectErr: ErrInvalidOperand,
		},
		{
			name:      "operand2 is NaN",
			operand1:  1.0,
			operand2:  math.NaN(),
			operator:  "+",
			expectErr: ErrInvalidOperand,
		},
		{
			name:      "operand1 is positive infinity",
			operand1:  math.Inf(1),
			operand2:  2.0,
			operator:  "+",
			expectErr: ErrInvalidOperand,
		},
		{
			name:      "operand2 is negative infinity",
			operand1:  1.0,
			operand2:  math.Inf(-1),
			operator:  "+",
			expectErr: ErrInvalidOperand,
		},
		{
			name:      "empty operator",
			operand1:  1.0,
			operand2:  2.0,
			operator:  "",
			expectErr: ErrInvalidOperator,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCalculateRequest(tt.operand1, tt.operand2, tt.operator)
			if tt.expectErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestIsValidOperator(t *testing.T) {
	tests := []struct {
		operator string
		expected bool
	}{
		{"+", true},
		{"-", true},
		{"*", true},
		{"/", true},
		{"%", false},
		{"^", false},
		{"", false},
		{"add", false},
	}

	for _, tt := range tests {
		t.Run(tt.operator, func(t *testing.T) {
			result := IsValidOperator(tt.operator)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetSupportedOperators(t *testing.T) {
	operators := GetSupportedOperators()
	expected := []string{"+", "-", "*", "/"}
	
	assert.Equal(t, expected, operators)
	assert.Len(t, operators, 4)
}
