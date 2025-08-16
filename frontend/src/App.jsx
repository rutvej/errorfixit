import React, { useEffect, useState, useCallback } from 'react'
import './styles.css'

const backend = import.meta.env.VITE_BACKEND_URL || 'http://localhost:8090'

function formatDate(s) {
  try {
    return new Date(s).toLocaleString()
  } catch (e) { return s }
}

function Spinner(){
  return <div className="spinner" aria-hidden="true"></div>
}

function LogCard({log, onFix}){
  const [open, setOpen] = useState(false)
  const parseResolution = (res) => {
    if (!res) return null
    if (!res.includes('{"model"') && !res.includes('"response"')) return res
    // extract response values from concatenated JSON chunks
    const regex = /{[^}]*"response"\s*:\s*"([^"}]*)"[^}]*}/g
    let m
    const parts = []
    while ((m = regex.exec(res)) !== null) {
      try {
        parts.push(JSON.parse('"' + m[1].replace(/\\n/g, "\\n") + '"'))
      } catch (e) {
        parts.push(m[1])
      }
    }
    if (parts.length) return parts.join('')
    return res
  }

  return (
    <div className={`card ${log.status || ''}`}>
      <div className="card-header">
        <div>
          <strong>#{log.id}</strong> <span className="msg">{log.message}</span>
        </div>
        <div className="meta">
          <span>{formatDate(log.created_at)}</span>
          <span className="status">{log.status}</span>
        </div>
      </div>
      <div className="card-body">
        <button className="link" onClick={()=>setOpen(!open)}>{open ? 'Hide' : 'Show'} stacktrace</button>
        {open && <pre className="stack">{log.stacktrace}</pre>}
        <div className="resolution"><strong>Resolution:</strong> {log.resolution || <em>None</em>}</div>
      </div>
      <div className="card-footer">
        <button className="btn" onClick={()=>onFix(log.id)}>Fix Error</button>
      </div>
    </div>
  )
}

export default function App(){
  const [logs, setLogs] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)
  const [lastUpdated, setLastUpdated] = useState(null)

  const fetchLogs = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await fetch(backend + '/logs')
      if (!res.ok) throw new Error('Failed to fetch logs')
      const data = await res.json()
      setLogs(data)
      setLastUpdated(new Date())
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(()=>{
    fetchLogs()
    const id = setInterval(fetchLogs, 5000)
    return ()=>clearInterval(id)
  },[fetchLogs])

  const createSample = async () => {
    setLoading(true)
    setError(null)
    try {
      await fetch(backend + '/log', {method:'POST', headers:{'content-type':'application/json'}, body: JSON.stringify({message:'sample error', stacktrace:'stack here'})})
      await fetchLogs()
    } catch (e){ setError(e.message) }
    setLoading(false)
  }

  const fix = async (id) => {
    setLoading(true)
    setError(null)
    try {
      await fetch(backend + '/fix/' + id, {method: 'POST'})
      await fetchLogs()
    } catch (e){ setError(e.message) }
    setLoading(false)
  }

  return (
    <div className="app">
      <header className="top">
        <h1>ErrorFix Dashboard</h1>
        <div className="actions">
          <button className="btn primary" onClick={createSample} disabled={loading}>Create sample log</button>
          <button className="btn" onClick={fetchLogs} disabled={loading}>Refresh</button>
        </div>
      </header>

      <main>
        {loading && <div className="center"><Spinner/></div>}
        {error && <div className="error">{error}</div>}

        <div className="meta-row">{lastUpdated ? `Updated: ${lastUpdated.toLocaleTimeString()}` : 'Not loaded yet'}</div>

        <section className="list">
          {logs.length === 0 && !loading && <div className="empty">No logs yet</div>}
          {logs.map(l => (
            <LogCard key={l.id} log={l} onFix={fix} />
          ))}
        </section>
      </main>

      <footer className="foot">Backend: {backend} • Auto-refresh: 5s</footer>
    </div>
  )
}
