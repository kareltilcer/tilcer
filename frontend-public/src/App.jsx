import React, { useState, useEffect } from 'react';
import axios from 'axios';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

function App() {
  const [todos, setTodos] = useState([]);

  useEffect(() => {
    fetchPublicTodos();
  }, []);

  const fetchPublicTodos = async () => {
    try {
      const response = await axios.get(`${API_URL}/todos/public`);
      setTodos(response.data);
    } catch (error) {
      console.error('Error fetching public todos:', error);
    }
  };

  return (
    <div className="App" style={{ padding: '20px' }}>
      <h1>Public To-Dos</h1>
      <ul>
        {todos.map(todo => (
          <li key={todo.id} style={{ marginBottom: '10px', borderBottom: '1px solid #ccc' }}>
            <h3>{todo.title}</h3>
            <p>{todo.content}</p>
            <small>Created at: {new Date(todo.created_at).toLocaleString()}</small>
          </li>
        ))}
      </ul>
      {todos.length === 0 && <p>No public to-dos available.</p>}
    </div>
  );
}

export default App;
