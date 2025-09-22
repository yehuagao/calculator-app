# Calculator App

A full-stack calculator application built with Go + ConnectRPC backend and Next.js frontend.

## Features

- ✅ Basic arithmetic operations (addition, subtraction, multiplication, division)
- ✅ Real-time calculation results via ConnectRPC
- ✅ Comprehensive error handling (division by zero, invalid inputs)
- ✅ Full test coverage for both frontend and backend
- ✅ Responsive UI design
- ✅ Production-ready with Docker support

## Tech Stack

### Backend
- **Language**: Go 1.21+
- **RPC Framework**: ConnectRPC
- **Protocol**: Protocol Buffers (protobuf)
- **Testing**: Go built-in testing + testify

### Frontend
- **Framework**: Next.js 14
- **Language**: TypeScript
- **UI Library**: Tailwind CSS
- **Testing**: Jest + React Testing Library
- **RPC Client**: Connect-Web

## Project Structure

```
calculator-app/
├── backend/                 # Go backend service
│   ├── cmd/                # Application entry points
│   ├── internal/           # Private application code
│   │   ├── handler/        # RPC handlers
│   │   └── service/        # Business logic
│   ├── proto/              # Protocol buffer definitions
│   └── pkg/                # Public packages
├── frontend/               # Next.js frontend
│   ├── src/                # Source code
│   │   ├── components/     # React components
│   │   ├── lib/            # Utility libraries
│   │   └── __tests__/      # Test files
│   └── public/             # Static assets
├── docs/                   # Documentation
└── .github/workflows/      # CI/CD workflows
```

## Quick Start

### Prerequisites
- Go 1.21+
- Node.js 18+
- Docker (optional)

### Running with Docker Compose

```bash
# Clone the repository
git clone <repository-url>
cd calculator-app

# Start all services
docker-compose up -d

# Access the application
open http://localhost:3000
```

### Running Manually

#### Backend
```bash
cd backend
go mod download
go run cmd/main.go
```

#### Frontend
```bash
cd frontend
npm install
npm run dev
```

## Testing

### Backend Tests
```bash
cd backend
go test ./... -v -cover
```

### Frontend Tests
```bash
cd frontend
npm test
npm run test:coverage
```

## API Documentation

The calculator service provides the following RPC methods:

### Calculate
Performs arithmetic calculations between two numbers.

**Request:**
```protobuf
message CalculateRequest {
  double operand1 = 1;      // First operand
  double operand2 = 2;      // Second operand
  string operator = 3;      // Operator: "+", "-", "*", "/"
}
```

**Response:**
```protobuf
message CalculateResponse {
  double result = 1;        // Calculation result
  optional string error = 2; // Error message if any
}
```

## Error Handling

The application handles various error scenarios:

- **Division by Zero**: Returns appropriate error message
- **Invalid Operators**: Validates supported operators
- **Network Errors**: Graceful handling of connection issues
- **Invalid Input**: Client-side and server-side validation

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
