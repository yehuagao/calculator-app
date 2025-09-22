package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"connectrpc.com/connect"
	calculatorv1 "github.com/calculator-app/backend/proto/calculator/v1"
	"github.com/calculator-app/backend/internal/service"
	"go.uber.org/zap"
)

// CalculatorHandler handles calculator RPC requests
type CalculatorHandler struct {
	service *service.CalculatorService
	logger  *zap.Logger
	version string
}

// NewCalculatorHandler creates a new calculator handler
func NewCalculatorHandler(service *service.CalculatorService, logger *zap.Logger, version string) *CalculatorHandler {
	return &CalculatorHandler{
		service: service,
		logger:  logger,
		version: version,
	}
}

// Calculate handles calculation requests
func (h *CalculatorHandler) Calculate(
	ctx context.Context,
	req *connect.Request[calculatorv1.CalculateRequest],
) (*connect.Response[calculatorv1.CalculateResponse], error) {
	requestID := h.generateRequestID()

	h.logger.Info("Received calculate request",
		zap.String("request_id", requestID),
		zap.Float64("operand1", req.Msg.Operand1),
		zap.Float64("operand2", req.Msg.Operand2),
		zap.String("operator", req.Msg.Operator),
	)

	// Perform calculation using service
	result := h.service.Calculate(ctx, req.Msg.Operand1, req.Msg.Operand2, req.Msg.Operator, requestID)

	// Build response
	response := &calculatorv1.CalculateResponse{
		Metadata: &calculatorv1.CalculationMetadata{
			Timestamp: time.Now().Unix(),
			RequestId: requestID,
			DurationNs: result.Duration.Nanoseconds(),
		},
	}

	if result.Error != "" {
		response.Error = &result.Error
		h.logger.Error("Calculation failed",
			zap.String("request_id", requestID),
			zap.String("error", result.Error),
		)
	} else {
		response.Result = result.Result
		h.logger.Info("Calculation successful",
			zap.String("request_id", requestID),
			zap.Float64("result", result.Result),
		)
	}

	return connect.NewResponse(response), nil
}

// GetSupportedOperators returns the list of supported operators
func (h *CalculatorHandler) GetSupportedOperators(
	ctx context.Context,
	req *connect.Request[calculatorv1.GetSupportedOperatorsRequest],
) (*connect.Response[calculatorv1.GetSupportedOperatorsResponse], error) {
	h.logger.Info("Received get supported operators request")

	operators := h.service.GetSupportedOperators()
	protoOperators := make([]*calculatorv1.OperatorInfo, len(operators))
	
	for i, op := range operators {
		protoOperators[i] = &calculatorv1.OperatorInfo{
			Symbol:      op.Symbol,
			Name:        op.Name,
			Description: op.Description,
		}
	}

	response := &calculatorv1.GetSupportedOperatorsResponse{
		Operators: protoOperators,
	}

	return connect.NewResponse(response), nil
}

// Health handles health check requests
func (h *CalculatorHandler) Health(
	ctx context.Context,
	req *connect.Request[calculatorv1.HealthRequest],
) (*connect.Response[calculatorv1.HealthResponse], error) {
	h.logger.Debug("Received health check request")

	uptime := h.service.GetUptime()
	
	response := &calculatorv1.HealthResponse{
		Status:        "ok",
		Version:       h.version,
		UptimeSeconds: int64(uptime.Seconds()),
		Message:       func() *string { msg := "Service is healthy"; return &msg }(),
	}

	return connect.NewResponse(response), nil
}

// generateRequestID generates a random request ID for tracing
func (h *CalculatorHandler) generateRequestID() string {
	bytes := make([]byte, 8)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to timestamp-based ID if random generation fails
		return fmt.Sprintf("req_%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}
