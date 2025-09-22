package handler

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/calculator-app/backend/internal/service"
	calculatorv1 "github.com/calculator-app/backend/proto/calculator/v1"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestCalculatorHandler_Calculate(t *testing.T) {
	logger := zap.NewNop()
	svc := service.NewCalculatorService(logger)
	handler := NewCalculatorHandler(svc, logger, "test-version")

	tests := []struct {
		name      string
		operand1  float64
		operand2  float64
		operator  string
		expectErr bool
	}{
		{
			name:      "valid addition",
			operand1:  1.0,
			operand2:  2.0,
			operator:  "+",
			expectErr: false,
		},
		{
			name:      "valid division",
			operand1:  10.0,
			operand2:  2.0,
			operator:  "/",
			expectErr: false,
		},
		{
			name:      "division by zero",
			operand1:  1.0,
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := connect.NewRequest(&calculatorv1.CalculateRequest{
				Operand1: tt.operand1,
				Operand2: tt.operand2,
				Operator: tt.operator,
			})

			resp, err := handler.Calculate(context.Background(), req)

			assert.NoError(t, err) // Handler should not return errors, only embed them in response
			assert.NotNil(t, resp)
			assert.NotNil(t, resp.Msg.Metadata)
			assert.NotEmpty(t, resp.Msg.Metadata.RequestId)
			assert.True(t, resp.Msg.Metadata.DurationNs > 0)
			assert.True(t, resp.Msg.Metadata.Timestamp > 0)

			if tt.expectErr {
				assert.NotNil(t, resp.Msg.Error)
				assert.NotEmpty(t, *resp.Msg.Error)
			} else {
				assert.Nil(t, resp.Msg.Error)
				
				// Verify the calculation result
				switch tt.operator {
				case "+":
					assert.Equal(t, tt.operand1+tt.operand2, resp.Msg.Result)
				case "-":
					assert.Equal(t, tt.operand1-tt.operand2, resp.Msg.Result)
				case "*":
					assert.Equal(t, tt.operand1*tt.operand2, resp.Msg.Result)
				case "/":
					assert.Equal(t, tt.operand1/tt.operand2, resp.Msg.Result)
				}
			}
		})
	}
}

func TestCalculatorHandler_GetSupportedOperators(t *testing.T) {
	logger := zap.NewNop()
	svc := service.NewCalculatorService(logger)
	handler := NewCalculatorHandler(svc, logger, "test-version")

	req := connect.NewRequest(&calculatorv1.GetSupportedOperatorsRequest{})
	resp, err := handler.GetSupportedOperators(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Len(t, resp.Msg.Operators, 4)

	expectedOperators := map[string]bool{
		"+": false,
		"-": false,
		"*": false,
		"/": false,
	}

	for _, op := range resp.Msg.Operators {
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

func TestCalculatorHandler_Health(t *testing.T) {
	logger := zap.NewNop()
	svc := service.NewCalculatorService(logger)
	version := "1.2.3"
	handler := NewCalculatorHandler(svc, logger, version)

	req := connect.NewRequest(&calculatorv1.HealthRequest{})
	resp, err := handler.Health(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "ok", resp.Msg.Status)
	assert.Equal(t, version, resp.Msg.Version)
	assert.True(t, resp.Msg.UptimeSeconds >= 0)
	assert.NotNil(t, resp.Msg.Message)
	assert.Equal(t, "Service is healthy", *resp.Msg.Message)
}

func TestCalculatorHandler_RequestIDs(t *testing.T) {
	logger := zap.NewNop()
	svc := service.NewCalculatorService(logger)
	handler := NewCalculatorHandler(svc, logger, "test")

	// Make multiple requests and ensure request IDs are unique
	requestIDs := make(map[string]bool)
	
	for i := 0; i < 10; i++ {
		req := connect.NewRequest(&calculatorv1.CalculateRequest{
			Operand1: 1.0,
			Operand2: 2.0,
			Operator: "+",
		})

		resp, err := handler.Calculate(context.Background(), req)
		assert.NoError(t, err)
		
		requestID := resp.Msg.Metadata.RequestId
		assert.NotEmpty(t, requestID)
		assert.False(t, requestIDs[requestID], "Request ID should be unique: %s", requestID)
		requestIDs[requestID] = true
	}
}
