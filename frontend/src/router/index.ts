import { createRouter, createMemoryHistory } from 'vue-router'
import MonitoringPage from '../views/MonitoringPage.vue'
import LogPage from '../views/LogPage.vue'

const routes = [
  { path: '/', name: 'monitoring', component: MonitoringPage },
  { path: '/log', name: 'log', component: LogPage },
]

export default createRouter({
  history: createMemoryHistory(),
  routes,
})
