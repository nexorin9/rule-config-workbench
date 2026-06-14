import '@testing-library/jest-dom'
import { afterEach, vi } from 'vitest'
import { cleanup } from '@testing-library/react'

// Clean up after each test to prevent state leaking between tests
afterEach(() => {
  cleanup()
})

// Mock window.location.hash for SPA routing
Object.defineProperty(window, 'location', {
  value: {
    hash: '',
    assign: vi.fn(),
  },
  writable: true,
  configurable: true,
})

// Mock fetch globally
const mockFetch = vi.fn()
Object.defineProperty(globalThis, 'fetch', {
  value: mockFetch,
  writable: true,
  configurable: true,
})