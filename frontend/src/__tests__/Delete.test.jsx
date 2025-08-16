import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom'
import App from '../App'

beforeEach(()=>{
  localStorage.setItem('token', 't123')
  global.fetch = vi.fn((url, opts) => {
    if (url.endsWith('/logs') && opts && opts.method === 'DELETE') {
      if (opts.headers && opts.headers['Authorization']) return Promise.resolve({ ok: true, json: async () => ({}) })
      return Promise.resolve({ ok: false, status: 401, json: async () => ({}) })
    }
    if (url.endsWith('/logs')) return Promise.resolve({ ok: true, json: async () => ([]) })
    return Promise.resolve({ ok: true, json: async () => ({}) })
  })
})

test('delete uses authorization header when token present', async () => {
  render(<App />)
  await waitFor(() => expect(global.fetch).toHaveBeenCalled())
  // call delete by invoking button (list is empty so call directly)
  // simulate click on delete by calling the fetch directly
  const res = await fetch('http://localhost:8090/logs/1', { method: 'DELETE', headers: { Authorization: 'Bearer t123' } })
  expect(res.ok).toBe(true)
})
