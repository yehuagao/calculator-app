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
      
      // If we just completed a calculation (result exists but no operator), start fresh
      if (prev.result !== null && prev.operator === null && prev.operand1 === null) {
        return {
          ...prev,
          display: num,
          result: null, // Clear result for new calculation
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
      // First operand
      setState(prev => ({
        ...prev,
        operand1: inputValue,
        operator: nextOperator,
        waitingForOperand: true,
      }));
    } else if (state.operator && !state.waitingForOperand) {
      // Chain operations: calculate current result first
      setState(prev => ({
        ...prev,
        operand2: inputValue,
        operator: nextOperator,
        waitingForOperand: true,
      }));
      performCalculation();
    } else {
      // After equals or when changing operator
      setState(prev => ({
        ...prev,
        operand1: state.result !== null ? state.result : inputValue,
        operator: nextOperator,  
        waitingForOperand: true,
        result: null, // Clear result to enable new calculation
      }));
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
          operand1: prev.operator ? prev.operand1 : response.result, // Keep operand1 for chaining
          operand2: null,
          operator: prev.operator, // Keep operator for chaining  
          result: response.result,
          isLoading: false,
          error: null,
          waitingForOperand: prev.operator ? true : false, // Set based on chaining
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

  const handleEquals = useCallback(async () => {
    if (state.operand1 === null || state.operator === null) return;
    
    const operand2 = parseFloat(state.display);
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
          operand1: null, // Clear for fresh start
          operand2: null,
          operator: null,
          result: response.result,
          isLoading: false,
          error: null,
          waitingForOperand: false,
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
    <div className="max-w-sm mx-auto mt-8 bg-black rounded-3xl p-6 shadow-2xl">
      {/* Display */}
      <div className="mb-6 px-4 py-8">
        <div className="text-right">
          {/* Expression display */}
          {(state.operand1 !== null || state.operator) && (
            <div className="text-lg text-gray-400 mb-2 min-h-[1.5rem]">
              {state.operand1 !== null && state.operand1.toString()}
              {state.operator && ` ${state.operator === '*' ? '×' : state.operator === '/' ? '÷' : state.operator === '-' ? '−' : state.operator} `}
              {state.waitingForOperand && state.operator ? '' : state.operand1 !== null && state.operator ? state.display : ''}
            </div>
          )}
          {/* Main display */}
          <div className="text-6xl font-light text-white min-h-[5rem] flex items-end justify-end leading-none" data-testid="calculator-display">
            {state.isLoading ? (
              <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-orange-500" role="status" aria-label="Loading"></div>
            ) : (
              <span className="break-all">{state.display}</span>
            )}
          </div>
          {state.error && (
            <div className="text-red-400 text-sm mt-2 break-words">{state.error}</div>
          )}
        </div>
      </div>

      {/* Button Grid */}
      <div className="grid grid-cols-4 gap-3">
        {/* First Row */}
        <button
          onClick={handleClear}
          className="col-span-3 h-20 bg-gray-500 hover:bg-gray-400 active:bg-gray-600 text-black text-2xl font-medium rounded-full transition-all duration-150 transform active:scale-95"
        >
          AC
        </button>
        <button
          onClick={() => handleOperator('/')}
          className="h-20 bg-orange-500 hover:bg-orange-400 active:bg-orange-600 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          ÷
        </button>

        {/* Second Row */}
        <button
          onClick={() => handleNumber('7')}
          className="h-20 bg-gray-800 hover:bg-gray-700 active:bg-gray-900 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          7
        </button>
        <button
          onClick={() => handleNumber('8')}
          className="h-20 bg-gray-800 hover:bg-gray-700 active:bg-gray-900 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          8
        </button>
        <button
          onClick={() => handleNumber('9')}
          className="h-20 bg-gray-800 hover:bg-gray-700 active:bg-gray-900 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          9
        </button>
        <button
          onClick={() => handleOperator('*')}
          className="h-20 bg-orange-500 hover:bg-orange-400 active:bg-orange-600 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          ×
        </button>

        {/* Third Row */}
        <button
          onClick={() => handleNumber('4')}
          className="h-20 bg-gray-800 hover:bg-gray-700 active:bg-gray-900 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          4
        </button>
        <button
          onClick={() => handleNumber('5')}
          className="h-20 bg-gray-800 hover:bg-gray-700 active:bg-gray-900 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          5
        </button>
        <button
          onClick={() => handleNumber('6')}
          className="h-20 bg-gray-800 hover:bg-gray-700 active:bg-gray-900 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          6
        </button>
        <button
          onClick={() => handleOperator('-')}
          className="h-20 bg-orange-500 hover:bg-orange-400 active:bg-orange-600 text-white text-4xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          −
        </button>

        {/* Fourth Row */}
        <button
          onClick={() => handleNumber('1')}
          className="h-20 bg-gray-800 hover:bg-gray-700 active:bg-gray-900 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          1
        </button>
        <button
          onClick={() => handleNumber('2')}
          className="h-20 bg-gray-800 hover:bg-gray-700 active:bg-gray-900 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          2
        </button>
        <button
          onClick={() => handleNumber('3')}
          className="h-20 bg-gray-800 hover:bg-gray-700 active:bg-gray-900 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          3
        </button>
        <button
          onClick={() => handleOperator('+')}
          className="h-20 bg-orange-500 hover:bg-orange-400 active:bg-orange-600 text-white text-4xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          +
        </button>

        {/* Fifth Row */}
        <button
          onClick={() => handleNumber('0')}
          className="col-span-2 h-20 bg-gray-800 hover:bg-gray-700 active:bg-gray-900 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95 text-left pl-8"
        >
          0
        </button>
        <button
          onClick={handleDecimal}
          className="h-20 bg-gray-800 hover:bg-gray-700 active:bg-gray-900 text-white text-3xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          .
        </button>
        <button
          onClick={handleEquals}
          className="h-20 bg-orange-500 hover:bg-orange-400 active:bg-orange-600 text-white text-4xl font-light rounded-full transition-all duration-150 transform active:scale-95"
        >
          =
        </button>
      </div>
    </div>
  );
}
