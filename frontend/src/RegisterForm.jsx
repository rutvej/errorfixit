import React, { useState } from 'react'

export default function RegisterForm({ onRegister, loading }){
  const [user, setUser] = useState('')
  const [pass, setPass] = useState('')
  const submit = async (e) => {
    e.preventDefault()
    await onRegister(user, pass)
  }
  return (
    <form onSubmit={submit} className="login-form">
      <div style={{display:'flex',flexDirection:'column',gap:8}}>
        <input placeholder="Choose a username" value={user} onChange={e=>setUser(e.target.value)} />
        <input placeholder="Choose a password" type="password" value={pass} onChange={e=>setPass(e.target.value)} />
        <div style={{display:'flex',justifyContent:'flex-end'}}>
          <button className="btn primary" disabled={loading} type="submit">Register</button>
        </div>
      </div>
    </form>
  )
}
