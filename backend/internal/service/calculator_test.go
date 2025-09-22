package service

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestCalculatorService_Calculate(t *testing.T) {
	logger := zap.NewNop() // Use no-op logger for tests
	service := NewCalculatorService(logger)

	tests := []struct {
		name      string
		operand1  float64
		operand2  float64
		operator  string
		expectErr bool
		expected  float64
	}{
		{
			name:      "addition",
			operand1:  2.0,
			operand2:  3.0,
			operator:  "+",
			expectErr: false,
			expected:  5.0,
		},
		{
			name:      "subtraction",
			operand1:  10.0,
			operand2:  4.0,
			operator:  "-",
			expectErr: false,
			expected:  6.0,
		},
		{
			name:      "multiplication",
			operand1:  6.0,
			operand2:  7.0,
			operator:  "*",
			expectErr: false,
			expected:  42.0,
		},
		{
			name:      "division",
			operand1:  15.0,
			operand2:  3.0,
			operator:  "/",
			expectErr: false,
			expected:  5.0,
		},
		{
			name:      "division by zero",
			operand1:  10.0,
			operand2:  0.0,
			operator:  "/",
			expectErr: true,
		},
		{
			name:      "invalid operator",
			operand1:  1.0,
			operand2:  2.0,
			operator:  "%",
			expectErr: true,
		},
		{
			name:      "NaN operand",
			operand1:  math.NaN(),
			operand2:  2.0,
			operator:  "+",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			requestID := "test-" + tt.name

			result := service.Calculate(ctx, tt.operand1, tt.operand2, tt.operator, requestID)

			assert.Equal(t, requestID, result.RequestID)
			assert.True(t, result.Duration > 0)

			if tt.expectErr {
				assert.NotEmpty(t, result.Error)
			} else {
				assert.Empty(t, result.Error)
				assert.Equal(t, tt.expected, result.Result)
			}
		})
	}
}

func TestCalculatorService_GetUptime(t *testing.T) {
	logger := zap.NewNop()
	service := NewCalculatorService(logger)
	
	// Service should have some uptime immediately after creation
	uptime := service.GetUptime()
	assert.True(t, uptime >= 0)
	
	// Wait a bit and check uptime increased
	time.Sleep(10 * time.Millisecond)
	uptime2 := service.GetUptime()
	assert.True(t, uptime2 > uptime)
}

func TestCalculatorService_GetSupportedOperators(t *testing.T) {
	logger := zap.NewNop()
	service := NewCalculatorService(logger)
	
	operators := service.GetSupportedOperators()
	
	assert.Len(t, operators, 4)
	
	expectedOperators := map[string]bool{
		"+": false,
		"-": false,
		"*": false,
		"/": false,
	}
	
	for _, op := range operators {
		assert.NotEmpty(t, op.Symbol)
		assert.NotEmpty(t, op.Name)
		assert.NotEmpty(t, op.Description)
		
		_, exists := expectedOperators[op.Symbol]
		assert.True(t, exists, "Unexpected operator: %s", op.Symbol)
		expectedOperators[op.Symbol] = true
	}
	
	// Ensure all expected operators were found
	for symbol, found := range expectedOperators {
		assert.True(t, found, "Missing operator: %s", symbol)
	}
}

func TestCalculatorService_CalculatePrecision(t *testing.T) {
	logger := zap.NewNop()
	service := NewCalculatorService(logger)
	ctx := context.Background()

	// Test floating point precision
	result := service.Calculate(ctx, 0.1, 0.2, "+", "precision-test")
	
	assert.Empty(t, result.Error)
	// Note: Due to floating point precision, 0.1 + 0.2 = 0.30000000000000004
	assert.InDelta(t, 0.3, result.Result, 1e-10)
}

func TestCalculatorService_LargeNumbers(t *testing.T) {
	logger := zap.NewNop()
	service := NewCalculatorService(logger)
	ctx := context.Background()

	// Test with large numbers
	large1 := 1e15
	large2 := 2e15
	
	result := service.Calculate(ctx, large1, large2, "+", "large-test")
	
	assert.Empty(t, result.Error)
	assert.Equal(t, 3e15, result.Result)
}

func TestCalculatorService_NegativeNumbers(t *testing.T) {
	logger := zap.NewNop()
	service := NewCalculatorService(logger)
	ctx := context.Background()

	tests := []struct {
		name     string
		operand1 float64
		operand2 float64
		operator string
		expected float64
	}{
		{"negative addition", -5.0, -3.0, "+", -8.0},
		{"negative subtraction", -10.0, -4.0, "-", -6.0},
		{"negative multiplication", -6.0, -7.0, "*", 42.0},
		{"negative division", -15.0, -3.0, "/", 5.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.Calculate(ctx, tt.operand1, tt.operand2, tt.operator, tt.name)
			
			assert.Empty(t, result.Error)
			assert.Equal(t, tt.expected, result.Result)
		})
	}
}
