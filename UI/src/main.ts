import { createApp } from 'vue'

import App from './App.vue'
import router from './router/index.ts'
import './style.css'
import 'basiq-ui/styles.css'

createApp(App).use(router).mount('#app')
