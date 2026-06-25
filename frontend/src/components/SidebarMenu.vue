<template>
  <nav class="sidebar">
    <router-link to="/" class="nav-item" active-class="active">
      <span class="nav-icon">📊</span> Monitoring
    </router-link>
    <router-link to="/log" class="nav-item" active-class="active">
      <span class="nav-icon">📋</span> Log
    </router-link>
  </nav>
</template>

<style scoped>
.sidebar {
  width: 180px; min-width: 180px;
  background: #111d27; border-right: 1px solid #2a3a4a;
  padding: 8px 0; display: flex; flex-direction: column;
}
.nav-item {
  display: flex; align-items: center; gap: 8px;
  padding: 10px 16px; color: #8899aa; text-decoration: none;
  font-size: 13px; transition: background 0.2s;
}
.nav-item:hover { background: #1a2a3a; }
.nav-item.active { color: #4fc3f7; background: #152535; border-right: 2px solid #4fc3f7; }
.nav-icon { font-size: 16px; }
</style>
