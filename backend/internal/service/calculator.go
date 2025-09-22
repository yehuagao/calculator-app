package service

import (
	"context"
	"fmt"
	"time"

	"github.com/calculator-app/backend/pkg/validation"
	"go.uber.org/zap"
)

// CalculatorService provides calculator operations
type CalculatorService struct {
	logger    *zap.Logger
	startTime time.Time
}

// NewCalculatorService creates a new calculator service
func NewCalculatorService(logger *zap.Logger) *CalculatorService {
	return &CalculatorService{
		logger:    logger,
		startTime: time.Now(),
	}
}

// CalculateResult represents the result of a calculation
type CalculateResult struct {
	Result    float64
	Error     string
	RequestID string
	Duration  time.Duration
}

// Calculate performs arithmetic calculation
func (s *CalculatorService) Calculate(ctx context.Context, operand1, operand2 float64, operator, requestID string) CalculateResult {
	start := time.Now()
	
	s.logger.Info("Performing calculation",
		zap.Float64("operand1", operand1),
		zap.Float64("operand2", operand2),
		zap.String("operator", operator),
		zap.String("request_id", requestID),
	)

	// Validate input
	if err := validation.ValidateCalculateRequest(operand1, operand2, operator); err != nil {
		s.logger.Error("Validation failed",
			zap.Error(err),
			zap.String("request_id", requestID),
		)
		return CalculateResult{
			Error:     err.Error(),
			RequestID: requestID,
			Duration:  time.Since(start),
		}
	}

	// Perform calculation
	var result float64
	switch operator {
	case "+":
		result = operand1 + operand2
	case "-":
		result = operand1 - operand2
	case "*":
		result = operand1 * operand2
	case "/":
		result = operand1 / operand2
	default:
		// This should not happen due to validation, but handle it anyway
		err := fmt.Errorf("unsupported operator: %s", operator)
		s.logger.Error("Unsupported operator",
			zap.Error(err),
			zap.String("request_id", requestID),
		)
		return CalculateResult{
			Error:     err.Error(),
			RequestID: requestID,
			Duration:  time.Since(start),
		}
	}

	duration := time.Since(start)
	s.logger.Info("Calculation completed",
		zap.Float64("result", result),
		zap.Duration("duration", duration),
		zap.String("request_id", requestID),
	)

	return CalculateResult{
		Result:    result,
		RequestID: requestID,
		Duration:  duration,
	}
}

// GetUptime returns the service uptime
func (s *CalculatorService) GetUptime() time.Duration {
	return time.Since(s.startTime)
}

// GetSupportedOperators returns information about supported operators
func (s *CalculatorService) GetSupportedOperators() []OperatorInfo {
	return []OperatorInfo{
		{Symbol: "+", Name: "Addition", Description: "Adds two numbers"},
		{Symbol: "-", Name: "Subtraction", Description: "Subtracts the second number from the first"},
		{Symbol: "*", Name: "Multiplication", Description: "Multiplies two numbers"},
		{Symbol: "/", Name: "Division", Description: "Divides the first number by the second"},
	}
}

// OperatorInfo describes a mathematical operator
type OperatorInfo struct {
	Symbol      string
	Name        string
	Description string
}
