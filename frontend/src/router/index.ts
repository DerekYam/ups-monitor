import { createRouter, createMemoryHistory } from 'vue-router'
import MonitoringPage from '../views/MonitoringPage.vue'
import LogPage from '../views/LogPage.vue'
import HistoryPage from '../views/HistoryPage.vue'

const routes = [
  { path: '/', name: 'monitoring', component: MonitoringPage },
  { path: '/log', name: 'log', component: LogPage },
  { path: '/history', name: 'history', component: HistoryPage },
]

export default createRouter({
  history: createMemoryHistory(),
  routes,
})
