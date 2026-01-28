<script>
  import axios from 'axios';

  let { setToken } = $props();

  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let username = $state('');
  let password = $state('');
  let isRegister = $state(false);
  let error = $state('');

  const handleSubmit = async (e) => {
    e.preventDefault();
    const endpoint = isRegister ? '/register' : '/login';
    try {
      const response = await axios.post(`${API_URL}${endpoint}`, { username, password });
      if (isRegister) {
        isRegister = false;
        error = 'Registration successful, please login';
      } else {
        setToken(response.data.token);
        localStorage.setItem('token', response.data.token);
      }
    } catch (err) {
      error = err.response?.data?.error || 'Something went wrong';
    }
  };
</script>

<div>
  <h2>{isRegister ? 'Register' : 'Login'}</h2>
  {#if error}
    <p style="color: red;">{error}</p>
  {/if}
  <form onsubmit={handleSubmit}>
    <input type="text" placeholder="Username" bind:value={username} required /><br/>
    <input type="password" placeholder="Password" bind:value={password} required /><br/>
    <button type="submit">{isRegister ? 'Register' : 'Login'}</button>
  </form>
  <button onclick={() => isRegister = !isRegister}>
    {isRegister ? 'Already have an account? Login' : 'Need an account? Register'}
  </button>
</div>
