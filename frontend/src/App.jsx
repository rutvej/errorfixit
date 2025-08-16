import React, { useEffect, useState, useCallback } from 'react'
import LoginForm from './LoginForm'
import RegisterForm from './RegisterForm'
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
  const [view, setView] = useState(localStorage.getItem('token') ? 'dashboard' : 'login') // 'login'|'dashboard'|'settings'
  const [logs, setLogs] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)
  const [token, setToken] = useState(localStorage.getItem('token')||'')
  // settings handled via view === 'settings'
  const [prompt, setPrompt] = useState(localStorage.getItem('prompt')||'')
  const [githubToken, setGithubToken] = useState(localStorage.getItem('github_token')||'')
  const [jiraToken, setJiraToken] = useState(localStorage.getItem('jira_token')||'')
  const [lastUpdated, setLastUpdated] = useState(null)

  const fetchLogs = useCallback(async (overrideToken) => {
    setLoading(true)
    setError(null)
    try {
      const t = overrideToken !== undefined ? overrideToken : token
      const headers = t ? { Authorization: 'Bearer ' + t } : {}
      const res = await fetch(backend + '/logs', { headers })
      if (res.status === 401) { setToken(''); localStorage.removeItem('token'); setView('login'); return }
      if (!res.ok) throw new Error('Failed to fetch logs')
      const data = await res.json()
      setLogs(data)
      setLastUpdated(new Date())
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }, [token])

  // useEffect(()=>{
  //   fetchLogs()
  //   const id = setInterval(fetchLogs, 5000)
  //   return ()=>clearInterval(id)
  // },[fetchLogs])

  const createSample = async () => {
    setLoading(true)
    setError(null)
    try {
  await fetch(backend + '/log', {method:'POST', headers:{'content-type':'application/json'}, body: JSON.stringify({message:'sample error', stacktrace:'stack here'})})
      await fetchLogs()
    } catch (e){ setError(e.message) }
    setLoading(false)
  }

  const runScan = async () => {
    setLoading(true)
    setError(null)
    try {
      const h = token ? { Authorization: 'Bearer ' + token } : {}
      const res = await fetch(backend + '/admin/scan', { method: 'POST', headers: h })
      if (res.status === 401) { setToken(''); localStorage.removeItem('token'); setView('login'); return }
      const j = await res.json()
      alert('Scan output:\n' + (j.output || j.error || JSON.stringify(j)))
    } catch (e) { setError(e.message) }
    setLoading(false)
  }

  const fix = async (id) => {
    setLoading(true)
    setError(null)
    try {
  const h = token ? { Authorization: 'Bearer ' + token } : {}
  const res = await fetch(backend + '/fix/' + id, {method: 'POST', headers: h})
  if (res.status === 401) { setToken(''); localStorage.removeItem('token'); setView('login'); return }
      await fetchLogs()
    } catch (e){ setError(e.message) }
    setLoading(false)
  }

  const doDelete = async (id) => {
    setLoading(true)
    try {
  const h = token ? { Authorization: 'Bearer ' + token } : {}
  const res = await fetch(backend + '/logs/' + id, {method: 'DELETE', headers: h})
  if (res.status === 401) { setToken(''); localStorage.removeItem('token'); setView('login'); return }
      await fetchLogs()
    } catch (e) { setError(e.message) }
    setLoading(false)
  }

  const saveSettings = async (vals) => {
    setLoading(true)
    try {
      const h = { 'Content-Type': 'application/json' }
      if (token) h.Authorization = 'Bearer ' + token
      await fetch(backend + '/settings', {method: 'POST', headers: h, body: JSON.stringify(vals)})
    } catch (e){ setError(e.message) }
    setLoading(false)
  }

  const doLogin = async (username, password) => {
    setLoading(true)
    try {
      const res = await fetch(backend + '/auth/login', {method: 'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({username,password})})
      const j = await res.json()
  if (j.token) { setToken(j.token); localStorage.setItem('token', j.token); setView('dashboard'); await fetchLogs(j.token) }
    } catch (e){ setError(e.message) }
    setLoading(false)
  }

  const doRegister = async (username, password) => {
    setLoading(true)
    try {
      const res = await fetch(backend + '/auth/register', {method: 'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({username,password})})
      const j = await res.json()
  if (j.token) { setToken(j.token); localStorage.setItem('token', j.token); setView('dashboard'); await fetchLogs(j.token) }
    } catch (e){ setError(e.message) }
    setLoading(false)
  }

  const onLogin = async (username, password) => {
  await doLogin(username, password)
  // navigate to dashboard on success
  if (localStorage.getItem('token')) setView('dashboard')
  }

  const showLogin = () => setView('login')
  const showDashboard = () => { if (!token) { setView('login'); return } setView('dashboard') }
  const showSettings = () => { if (!token) { setView('login'); return } setView('settings') }

  const savePrompt = async () => {
    localStorage.setItem('prompt', prompt)
    // persist settings to backend when logged in
    try {
      await saveSettings({ prompt, github_token: githubToken, jira_token: jiraToken })
    } catch (e) {
      // saveSettings sets error state on failure
    }
  }

  // load settings from backend when token is present
  useEffect(()=>{
    const load = async () => {
      if (!token) return
      try {
        const res = await fetch(backend + '/settings', {headers: { Authorization: 'Bearer ' + token }})
        if (!res.ok) return
        const j = await res.json()
        if (j.github_token) { setGithubToken(j.github_token); localStorage.setItem('github_token', j.github_token) }
        if (j.jira_token) { setJiraToken(j.jira_token); localStorage.setItem('jira_token', j.jira_token) }
        if (j.prompt) { setPrompt(j.prompt); localStorage.setItem('prompt', j.prompt) }
      } catch (e) { console.error('load settings', e) }
    }
    load()
  }, [token])

  // fetch logs when viewing dashboard
  useEffect(()=>{
    if (view === 'dashboard') fetchLogs()
  }, [view, fetchLogs])

  return (
    <div className="app">
      <header className="top">
        <h1>ErrorFix</h1>
        <div className="actions">
          {token && <button className="btn" onClick={showDashboard}>Dashboard</button>}
          {token && <button className="btn" onClick={showSettings}>Settings</button>}
          {!token ? <button className="btn primary" onClick={showLogin}>Login</button> : <button className="btn" onClick={()=>{ setToken(''); localStorage.removeItem('token'); setView('login'); }}>Logout</button>}
        </div>
      </header>

      <main>
        <div style={{display:'flex',justifyContent:'space-between',alignItems:'center',marginBottom:12}}>
          <div>Logged in: {token ? 'Yes' : 'No'}</div>
          <div>
            {/* no duplicate inline login/settings controls — use header navigation */}
          </div>
        </div>
        {view === 'login' && (
          <div className="card" style={{maxWidth:420,margin:'12px auto'}}>
            <h3 style={{marginTop:0}}>Sign in to ErrorFix</h3>
            <LoginForm onLogin={onLogin} loading={loading} />
            <div style={{marginTop:12,fontSize:13,color:'var(--muted)'}}>
              Don't have an account? <button className="btn" onClick={()=>setView('register')}>Register</button>
            </div>
          </div>
        )}

        {view === 'register' && (
          <div className="card" style={{maxWidth:420,margin:'12px auto'}}>
            <h3 style={{marginTop:0}}>Create an account</h3>
            <RegisterForm onRegister={doRegister} loading={loading} />
            <div style={{marginTop:12,fontSize:13,color:'var(--muted)'}}>
              Already have an account? <button className="btn" onClick={()=>setView('login')}>Login</button>
            </div>
          </div>
        )}

        {view === 'settings' && (
          <div className="card">
            {!token ? (
              <div style={{padding:16}}>
                <h3>Settings</h3>
                <p>You must be logged in to view or edit settings.</p>
                <div style={{textAlign:'right'}}><button className="btn primary" onClick={()=>setView('login')}>Login</button></div>
              </div>
            ) : (
              <div>
                <h3>Settings</h3>
                <div style={{display:'grid',gridTemplateColumns:'1fr 1fr',gap:12}}>
                  <div>
                    <label style={{fontSize:13,color:'var(--muted)'}}>GitHub token</label>
                    <input placeholder="Personal access token" style={{width:'100%'}} value={githubToken} onChange={e=>setGithubToken(e.target.value)} />
                  </div>
                  <div>
                    <label style={{fontSize:13,color:'var(--muted)'}}>Jira token</label>
                    <input placeholder="Jira API token" style={{width:'100%'}} value={jiraToken} onChange={e=>setJiraToken(e.target.value)} />
                  </div>
                </div>
                <div style={{marginTop:12}}>
                  <label style={{fontSize:13,color:'var(--muted)'}}>Prompt customization</label>
                  <textarea value={prompt} onChange={e=>setPrompt(e.target.value)} style={{width:'100%',height:120,marginTop:6}} />
                </div>
                <div style={{display:'flex',gap:8,alignItems:'center',marginTop:8}}>
                  <label style={{fontSize:13,color:'var(--muted)'}}><input type="checkbox" style={{marginRight:8}} /> Enable GitHub PR auto-create</label>
                  <label style={{fontSize:13,color:'var(--muted)'}}><input type="checkbox" style={{marginRight:8}} /> Dry-run (preview only)</label>
                </div>
                <div style={{display:'flex',justifyContent:'space-between',alignItems:'center',marginTop:12}}>
                  <div style={{color:'var(--muted)',fontSize:13}}>Settings are saved per-account.</div>
                  <div>
                    <button className="btn" onClick={()=>{ /* reset local */ setGithubToken(''); setJiraToken(''); setPrompt(''); localStorage.removeItem('github_token'); localStorage.removeItem('jira_token'); localStorage.removeItem('prompt'); }}>Reset</button>
                    <button className="btn primary" style={{marginLeft:8}} onClick={()=>saveSettings({ prompt, github_token: githubToken, jira_token: jiraToken })}>Save Settings</button>
                  </div>
                </div>
                {loading ? <div style={{marginTop:8}} className="center">Saving... </div> : null}
              </div>
            )}
          </div>
        )}

  {loading && <div className="center"><Spinner/></div>}
        {error && <div className="error">{error}</div>}

        <div className="meta-row">{lastUpdated ? `Updated: ${lastUpdated.toLocaleTimeString()}` : 'Not loaded yet'}</div>

        {view === 'dashboard' && (
          <section className="list">
            <div style={{display:'flex',justifyContent:'space-between',alignItems:'center',marginBottom:12}}>
              <div>Logged in: {token ? 'Yes' : 'No'}</div>
              <div>
                <button className="btn primary" onClick={createSample} disabled={loading}>Create sample log</button>
                <button className="btn" onClick={runScan} disabled={loading}>Run Security Scan</button>
                <button className="btn" onClick={fetchLogs} disabled={loading}>Refresh</button>
              </div>
            </div>
            {logs.length === 0 && !loading && <div className="empty">No logs yet</div>}
            {logs.map(l => (
              <div key={l.id}>
                <LogCard log={l} onFix={fix} />
                <div style={{textAlign:'right',marginBottom:12}}>
                  <button className="btn" onClick={()=>doDelete(l.id)}>Delete</button>
                </div>
              </div>
            ))}
          </section>
        )}
      </main>

      <footer className="foot">Backend: {backend} • Auto-refresh: 5s</footer>
    </div>
  )
}
