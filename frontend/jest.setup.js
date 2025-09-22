import '@testing-library/jest-dom'

// Mock window.fetch for API calls
global.fetch = jest.fn()

// Mock environment variables
process.env.NEXT_PUBLIC_API_URL = 'http://localhost:8080'
