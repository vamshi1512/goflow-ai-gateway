import { render, screen, fireEvent } from '@testing-library/react'
import { ThemeProvider, useTheme } from '../context/ThemeContext'
import { expect, test } from 'vitest'

const TestComponent = () => {
  const { theme, toggleTheme } = useTheme()
  return (
    <div>
      <span data-testid="theme-val">{theme}</span>
      <button data-testid="toggle-btn" onClick={toggleTheme}>Toggle</button>
    </div>
  )
}

test('ThemeProvider toggles between dark and light themes', () => {
  render(
    <ThemeProvider>
      <TestComponent />
    </ThemeProvider>
  )

  const themeSpan = screen.getByTestId('theme-val')
  const toggleBtn = screen.getByTestId('toggle-btn')

  expect(themeSpan.textContent).toBe('dark')

  fireEvent.click(toggleBtn)
  expect(themeSpan.textContent).toBe('light')

  fireEvent.click(toggleBtn)
  expect(themeSpan.textContent).toBe('dark')
})
