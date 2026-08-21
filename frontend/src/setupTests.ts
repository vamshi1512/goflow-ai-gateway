import '@testing-library/jest-dom'
import { vi } from 'vitest'

// Mock EventSource for server-sent events testing
class MockEventSource {
  url: string
  onmessage: ((ev: any) => void) | null = null
  onerror: ((ev: any) => void) | null = null
  constructor(url: string) {
    this.url = url
  }
  close() {}
}

vi.stubGlobal('EventSource', MockEventSource)

// Mock ResizeObserver which is used by Recharts
class ResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}

vi.stubGlobal('ResizeObserver', ResizeObserver)
