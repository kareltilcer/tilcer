<script>
  import axios from 'axios';
  import { onMount } from 'svelte';

  let { token, onLogout } = $props();

  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let todos = $state([]);
  let title = $state('');
  let content = $state('');
  let isPublic = $state(false);

  onMount(() => {
    fetchTodos();
  });

  const fetchTodos = async () => {
    try {
      const response = await axios.get(`${API_URL}/todos`, {
        headers: { Authorization: `Bearer ${token}` }
      });
      todos = response.data;
    } catch (err) {
      console.error(err);
    }
  };

  const handleCreate = async (e) => {
    e.preventDefault();
    try {
      await axios.post(`${API_URL}/todos`, { title, content, is_public: isPublic }, {
        headers: { Authorization: `Bearer ${token}` }
      });
      title = '';
      content = '';
      isPublic = false;
      fetchTodos();
    } catch (err) {
      console.error(err);
    }
  };

  const handleDelete = async (id) => {
    try {
      await axios.delete(`${API_URL}/todos/${id}`, {
        headers: { Authorization: `Bearer ${token}` }
      });
      fetchTodos();
    } catch (err) {
      console.error(err);
    }
  };
</script>

<div>
  <button onclick={onLogout}>Logout</button>
  <h2>My To-Dos</h2>
  <form onsubmit={handleCreate}>
    <input type="text" placeholder="Title" bind:value={title} required /><br/>
    <textarea placeholder="Content" bind:value={content}></textarea><br/>
    <label>
      <input type="checkbox" bind:checked={isPublic} /> Public
    </label><br/>
    <button type="submit">Add Todo</button>
  </form>
  <hr />
  <ul>
    {#each todos as todo (todo.id)}
      <li>
        <strong>{todo.title}</strong> {todo.is_public ? '(Public)' : '(Private)'}
        <p>{todo.content}</p>
        <button onclick={() => handleDelete(todo.id)}>Delete</button>
      </li>
    {/each}
  </ul>
</div>
