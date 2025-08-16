import React, { useState } from 'react'

export default function LoginForm({ onLogin, loading }){
  const [user, setUser] = useState('')
  const [pass, setPass] = useState('')
  const submit = async (e) => {
    e.preventDefault()
    await onLogin(user, pass)
  }
  return (
    <form onSubmit={submit} className="login-form">
      <div style={{display:'flex',flexDirection:'column',gap:8}}>
        <input placeholder="Username" value={user} onChange={e=>setUser(e.target.value)} />
        <input placeholder="Password" type="password" value={pass} onChange={e=>setPass(e.target.value)} />
        <div style={{display:'flex',justifyContent:'space-between',alignItems:'center'}}>
          <label style={{fontSize:12,color:'#666'}}><input type="checkbox" /> Remember me</label>
          <button className="btn primary" disabled={loading} type="submit">Login</button>
        </div>
      </div>
    </form>
  )
}
