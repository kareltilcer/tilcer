import { useState, useEffect } from 'react'
import './App.css'
import Login from './components/Login'
import TodoList from './components/TodoList'

function App() {
  const [token, setToken] = useState(localStorage.getItem('token'))

  const handleLogout = () => {
    setToken(null)
    localStorage.removeItem('token')
  }

  return (
    <div className="App">
      <h1>Personal Todo App</h1>
      {!token ? (
        <Login setToken={setToken} />
      ) : (
        <TodoList token={token} onLogout={handleLogout} />
      )}
    </div>
  )
}

export default App
