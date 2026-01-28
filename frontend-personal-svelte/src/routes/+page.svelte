<script>
  import { onMount } from 'svelte';
  import Login from '$lib/components/Login.svelte';
  import TodoList from '$lib/components/TodoList.svelte';

  let token = $state(null);

  onMount(() => {
    token = localStorage.getItem('token');
  });

  const setToken = (newToken) => {
    token = newToken;
  };

  const handleLogout = () => {
    token = null;
    localStorage.removeItem('token');
  };
</script>

<div class="App">
  <h1>Personal Todo App</h1>
  {#if !token}
    <Login {setToken} />
  {:else}
    <TodoList {token} onLogout={handleLogout} />
  {/if}
</div>

<style>
  :global(.App) {
    text-align: center;
  }
</style>
