'use client';

import { useState, useCallback } from 'react';
import { calculatorClient } from '../lib/calculator-client';
import { CalculateRequest } from '../gen/calculator/v1/calculator_pb';
import type { CalculateResponse } from '../gen/calculator/v1/calculator_pb';

interface CalculatorState {
  display: string;
  operand1: number | null;
  operand2: number | null;
  operator: string | null;
  waitingForOperand: boolean;
  result: number | null;
  error: string | null;
  isLoading: boolean;
}

const initialState: CalculatorState = {
  display: '0',
  operand1: null,
  operand2: null,
  operator: null,
  waitingForOperand: false,
  result: null,
  error: null,
  isLoading: false,
};

export default function Calculator() {
  const [state, setState] = useState<CalculatorState>(initialState);

  const handleNumber = useCallback((num: string) => {
    setState(prev => {
      if (prev.waitingForOperand) {
        return {
          ...prev,
          display: num,
          waitingForOperand: false,
        };
      }
      
      return {
        ...prev,
        display: prev.display === '0' ? num : prev.display + num,
      };
    });
  }, []);

  const handleOperator = useCallback((nextOperator: string) => {
    const inputValue = parseFloat(state.display);

    if (state.operand1 === null) {
      setState(prev => ({
        ...prev,
        operand1: inputValue,
        operator: nextOperator,
        waitingForOperand: true,
      }));
    } else if (state.operator) {
      setState(prev => ({
        ...prev,
        operand2: inputValue,
        operator: nextOperator,
        waitingForOperand: true,
      }));
      
      // Perform calculation
      performCalculation();
    }
  }, [state]);

  const performCalculation = useCallback(async () => {
    if (state.operand1 === null || state.operator === null) return;
    
    const operand2 = state.operand2 ?? parseFloat(state.display);
    
    setState(prev => ({ ...prev, isLoading: true, error: null }));

    try {
      const request = new CalculateRequest({
        operand1: state.operand1!,
        operand2: operand2,
        operator: state.operator!,
      });

      const response: CalculateResponse = await calculatorClient.calculate(request);
      
      if (response.error) {
        setState(prev => ({
          ...prev,
          error: response.error!,
          isLoading: false,
        }));
      } else {
        setState(prev => ({
          ...prev,
          display: response.result.toString(),
          operand1: response.result,
          operand2: null,
          operator: null,
          result: response.result,
          isLoading: false,
          error: null,
        }));
      }
    } catch (error) {
      setState(prev => ({
        ...prev,
        error: error instanceof Error ? error.message : 'Network error occurred',
        isLoading: false,
      }));
    }
  }, [state]);

  const handleEquals = useCallback(() => {
    performCalculation();
  }, [performCalculation]);

  const handleClear = useCallback(() => {
    setState(initialState);
  }, []);

  const handleDecimal = useCallback(() => {
    setState(prev => {
      if (prev.waitingForOperand) {
        return {
          ...prev,
          display: '0.',
          waitingForOperand: false,
        };
      } else if (prev.display.indexOf('.') === -1) {
        return {
          ...prev,
          display: prev.display + '.',
        };
      }
      return prev;
    });
  }, []);

  return (
    <div className="max-w-md mx-auto mt-8 p-6 bg-white rounded-lg shadow-lg">
      <div className="mb-4">
        <div className="bg-gray-100 p-4 rounded-lg text-right">
          <div className="text-2xl font-mono min-h-[2rem] flex items-center justify-end" data-testid="calculator-display">
            {state.isLoading ? (
              <div className="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600" role="status" aria-label="Loading"></div>
            ) : (
              state.display
            )}
          </div>
          {state.error && (
            <div className="text-red-500 text-sm mt-2">{state.error}</div>
          )}
        </div>
      </div>

      <div className="grid grid-cols-4 gap-2">
        {/* First Row */}
        <button
          onClick={handleClear}
          className="col-span-2 bg-red-500 hover:bg-red-600 text-white font-bold py-3 px-4 rounded transition-colors"
        >
          Clear
        </button>
        <button
          onClick={() => handleOperator('/')}
          className="bg-blue-500 hover:bg-blue-600 text-white font-bold py-3 px-4 rounded transition-colors"
        >
          ÷
        </button>
        <button
          onClick={() => handleOperator('*')}
          className="bg-blue-500 hover:bg-blue-600 text-white font-bold py-3 px-4 rounded transition-colors"
        >
          ×
        </button>

        {/* Second Row */}
        <button
          onClick={() => handleNumber('7')}
          className="bg-gray-300 hover:bg-gray-400 text-black font-bold py-3 px-4 rounded transition-colors"
        >
          7
        </button>
        <button
          onClick={() => handleNumber('8')}
          className="bg-gray-300 hover:bg-gray-400 text-black font-bold py-3 px-4 rounded transition-colors"
        >
          8
        </button>
        <button
          onClick={() => handleNumber('9')}
          className="bg-gray-300 hover:bg-gray-400 text-black font-bold py-3 px-4 rounded transition-colors"
        >
          9
        </button>
        <button
          onClick={() => handleOperator('-')}
          className="bg-blue-500 hover:bg-blue-600 text-white font-bold py-3 px-4 rounded transition-colors"
        >
          −
        </button>

        {/* Third Row */}
        <button
          onClick={() => handleNumber('4')}
          className="bg-gray-300 hover:bg-gray-400 text-black font-bold py-3 px-4 rounded transition-colors"
        >
          4
        </button>
        <button
          onClick={() => handleNumber('5')}
          className="bg-gray-300 hover:bg-gray-400 text-black font-bold py-3 px-4 rounded transition-colors"
        >
          5
        </button>
        <button
          onClick={() => handleNumber('6')}
          className="bg-gray-300 hover:bg-gray-400 text-black font-bold py-3 px-4 rounded transition-colors"
        >
          6
        </button>
        <button
          onClick={() => handleOperator('+')}
          className="bg-blue-500 hover:bg-blue-600 text-white font-bold py-3 px-4 rounded transition-colors"
        >
          +
        </button>

        {/* Fourth Row */}
        <button
          onClick={() => handleNumber('1')}
          className="bg-gray-300 hover:bg-gray-400 text-black font-bold py-3 px-4 rounded transition-colors"
        >
          1
        </button>
        <button
          onClick={() => handleNumber('2')}
          className="bg-gray-300 hover:bg-gray-400 text-black font-bold py-3 px-4 rounded transition-colors"
        >
          2
        </button>
        <button
          onClick={() => handleNumber('3')}
          className="bg-gray-300 hover:bg-gray-400 text-black font-bold py-3 px-4 rounded transition-colors"
        >
          3
        </button>
        <button
          onClick={handleEquals}
          className="row-span-2 bg-green-500 hover:bg-green-600 text-white font-bold py-3 px-4 rounded transition-colors"
        >
          =
        </button>

        {/* Fifth Row */}
        <button
          onClick={() => handleNumber('0')}
          className="col-span-2 bg-gray-300 hover:bg-gray-400 text-black font-bold py-3 px-4 rounded transition-colors"
        >
          0
        </button>
        <button
          onClick={handleDecimal}
          className="bg-gray-300 hover:bg-gray-400 text-black font-bold py-3 px-4 rounded transition-colors"
        >
          .
        </button>
      </div>
    </div>
  );
}
