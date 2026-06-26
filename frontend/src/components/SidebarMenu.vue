<template>
  <nav class="sidebar">
    <router-link to="/" class="nav-item" active-class="active">
      <svg class="nav-svg" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" width="18" height="18"><path fill="currentColor" d="M10 2L2 8v10h6v-6h4v6h6V8z"/></svg>
      Monitoring
    </router-link>
    <router-link to="/history" class="nav-item" active-class="active">
      <svg class="nav-svg" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" width="18" height="18"><path fill="currentColor" d="M10 2a8 8 0 100 16 8 8 0 000-16zm0 2a6 6 0 110 12 6 6 0 010-12zm-.5 2v5l4.3 2.5.7-1.2-3.5-2V6H9.5z"/></svg>
      History
    </router-link>
    <router-link to="/log" class="nav-item" active-class="active">
      <svg class="nav-svg" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" width="18" height="18"><path fill="currentColor" d="M3 3h14v2H3zm0 4h14v2H3zm0 4h14v2H3zm0 4h10v2H3z"/></svg>
      Event Log
    </router-link>
  </nav>
</template>

<style scoped>
.sidebar {
  width: 168px; min-width: 168px;
  background: #FFFFFF;
  border-right: 1px solid #E0E0E0;
  padding: 8px 0;
  display: flex;
  flex-direction: column;
}
.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 18px;
  color: #757575;
  text-decoration: none;
  font-size: 13px;
  font-weight: 500;
  transition: background 0.15s, color 0.15s;
}
.nav-item:hover { background: #F5F5F5; color: #424242; }
.nav-item.active { color: #1565C0; background: #E3F2FD; border-right: 3px solid #1565C0; }
.nav-svg { display: block; flex-shrink: 0; }
</style>
