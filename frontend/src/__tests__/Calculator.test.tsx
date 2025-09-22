import '@testing-library/jest-dom'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import Calculator from '../components/Calculator'
import { calculatorClient } from '../lib/calculator-client'
import { CalculateResponse } from '../gen/calculator/v1/calculator_pb'

// Mock the calculator client
jest.mock('../lib/calculator-client', () => ({
  calculatorClient: {
    calculate: jest.fn(),
  },
}))

const mockCalculatorClient = calculatorClient as jest.Mocked<typeof calculatorClient>

describe('Calculator Component', () => {
  beforeEach(() => {
    jest.clearAllMocks()
  })

  test('renders calculator with initial display of 0', () => {
    render(<Calculator />)
    
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('0')
    expect(screen.getByText('Clear')).toBeInTheDocument()
  })

  test('displays numbers when number buttons are clicked', async () => {
    const user = userEvent.setup()
    render(<Calculator />)
    
    await user.click(screen.getByText('7'))
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('7')
    
    await user.click(screen.getByText('8'))
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('78')
  })

  test('handles basic addition calculation', async () => {
    const user = userEvent.setup()
    const mockResponse = new CalculateResponse({
      result: 15,
      error: undefined,
    })
    
    mockCalculatorClient.calculate.mockResolvedValue(mockResponse)
    
    render(<Calculator />)
    
    // Enter 7 + 8 =
    await user.click(screen.getByText('7'))
    await user.click(screen.getByText('+'))
    await user.click(screen.getByText('8'))
    await user.click(screen.getByText('='))
    
    await waitFor(() => {
      expect(mockCalculatorClient.calculate).toHaveBeenCalledWith(
        expect.objectContaining({
          operand1: 7,
          operand2: 8,
          operator: '+',
        })
      )
    })
    
    await waitFor(() => {
      expect(screen.getByTestId('calculator-display')).toHaveTextContent('15')
    })
  })

  test('handles division by zero error', async () => {
    const user = userEvent.setup()
    const mockResponse = new CalculateResponse({
      result: 0,
      error: 'division by zero',
    })
    
    mockCalculatorClient.calculate.mockResolvedValue(mockResponse)
    
    render(<Calculator />)
    
    // Enter 5 ÷ 0 =
    await user.click(screen.getByText('5'))
    await user.click(screen.getByText('÷'))
    await user.click(screen.getByText('0'))
    await user.click(screen.getByText('='))
    
    await waitFor(() => {
      expect(screen.getByText('division by zero')).toBeInTheDocument()
    })
  })

  test('handles network error', async () => {
    const user = userEvent.setup()
    
    mockCalculatorClient.calculate.mockRejectedValue(new Error('Network error'))
    
    render(<Calculator />)
    
    // Enter 5 + 3 =
    await user.click(screen.getByText('5'))
    await user.click(screen.getByText('+'))
    await user.click(screen.getByText('3'))
    await user.click(screen.getByText('='))
    
    await waitFor(() => {
      expect(screen.getByText('Network error')).toBeInTheDocument()
    })
  })

  test('clears calculator when Clear button is clicked', async () => {
    const user = userEvent.setup()
    render(<Calculator />)
    
    // Enter some numbers first
    await user.click(screen.getByText('1'))
    await user.click(screen.getByText('2'))
    await user.click(screen.getByText('3'))
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('123')
    
    // Click Clear
    await user.click(screen.getByText('Clear'))
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('0')
  })

  test('handles decimal point input', async () => {
    const user = userEvent.setup()
    render(<Calculator />)
    
    await user.click(screen.getByText('3'))
    await user.click(screen.getByText('.'))
    await user.click(screen.getByText('1'))
    await user.click(screen.getByText('4'))
    
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('3.14')
  })

  test('shows loading state during calculation', async () => {
    const user = userEvent.setup()
    
    // Create a promise that we can control
    let resolvePromise: (value: CalculateResponse) => void
    const promise = new Promise<CalculateResponse>((resolve) => {
      resolvePromise = resolve
    })
    
    mockCalculatorClient.calculate.mockReturnValue(promise)
    
    render(<Calculator />)
    
    await user.click(screen.getByText('5'))
    await user.click(screen.getByText('+'))
    await user.click(screen.getByText('3'))
    await user.click(screen.getByText('='))
    
    // Should show loading spinner
    expect(screen.getByRole('status')).toBeInTheDocument()
    
    // Resolve the promise
    resolvePromise!(new CalculateResponse({ result: 8 }))
    
    await waitFor(() => {
      expect(screen.queryByRole('status')).not.toBeInTheDocument()
      expect(screen.getByTestId('calculator-display')).toHaveTextContent('8')
    })
  })
})
