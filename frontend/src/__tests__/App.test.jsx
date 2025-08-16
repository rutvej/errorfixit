import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom'
import App from '../App'

// basic smoke test for login flow (mock fetch)
beforeEach(()=>{
  global.fetch = vi.fn((url, opts) => {
    if (url.endsWith('/auth/login')) {
      return Promise.resolve({ ok: true, json: async () => ({ token: 'fake-token' }) })
    }
    if (url.endsWith('/settings')) {
      return Promise.resolve({ ok: true, json: async () => ({ prompt: 'saved-prompt', github_token: 'gtoken' }) })
    }
    if (url.endsWith('/logs')) {
      return Promise.resolve({ ok: true, json: async () => ([]) })
    }
    return Promise.resolve({ ok: true, json: async () => ({}) })
  })
})

test('login shows dashboard after successful login', async () => {
  render(<App />)
  // open login
  fireEvent.click(screen.getByText('Login'))
  // fill form
  const inputs = screen.getAllByPlaceholderText(/username|password/i)
  fireEvent.change(inputs[0], { target: { value: 'alice' } })
  fireEvent.change(inputs[1], { target: { value: 'secret' } })
  fireEvent.click(screen.getByText('Login'))
  await waitFor(() => expect(localStorage.getItem('token')).toBe('fake-token'))
  // navigate to settings
  fireEvent.click(screen.getByText('Settings'))
  await waitFor(() => expect(screen.getByText('Prompt customization')).toBeInTheDocument())
})
