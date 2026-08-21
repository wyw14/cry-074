import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ProductionDeskShell from './shell'
import router from './router'
import './styles.css'

function startProductionDesk() {
  const root = document.querySelector<HTMLElement>('[data-production-desk]')
  if (!root) throw new Error('missing application mount point')
  const application = createApp(ProductionDeskShell)
  application.use(createPinia())
  application.use(router)
  application.mount(root)
}

startProductionDesk()
