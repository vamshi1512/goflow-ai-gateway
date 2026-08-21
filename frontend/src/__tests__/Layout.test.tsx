import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { Layout } from '../components/Layout'
import { ThemeProvider } from '../context/ThemeContext'
import { expect, test, vi } from 'vitest'

vi.mock('../context/AuthContext', () => ({
  useAuth: () => ({
    user: { email: 'test@example.com' },
    logout: vi.fn(),
  }),
  AuthProvider: ({ children }: any) => <div>{children}</div>,
}))

test('Layout renders Sidebar navigation and user email', () => {
  render(
    <ThemeProvider>
      <MemoryRouter>
        <Layout />
      </MemoryRouter>
    </ThemeProvider>
  )

  expect(screen.getByText('GoFlow')).toBeInTheDocument()
  expect(screen.getByText('Dashboard')).toBeInTheDocument()
  expect(screen.getByText('Jobs')).toBeInTheDocument()
  expect(screen.getByText('Analytics')).toBeInTheDocument()
  expect(screen.getByText('test@example.com')).toBeInTheDocument()
})
