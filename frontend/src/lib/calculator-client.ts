import { createPromiseClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { CalculatorService } from "../gen/calculator/v1/calculator_connect";

// Create the transport for Connect-Web
const transport = createConnectTransport({
  baseUrl: process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080",
  useBinaryFormat: false, // Use JSON for easier debugging
});

// Create the client
export const calculatorClient = createPromiseClient(CalculatorService, transport);

export type { 
  CalculateRequest, 
  CalculateResponse, 
  OperatorInfo,
  CalculationMetadata 
} from "../gen/calculator/v1/calculator_pb";
