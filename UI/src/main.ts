import { createApp } from 'vue'

import App from './App.vue'
import router from './router/index.ts'
import 'basiq-ui/styles.css'
import 'katex/dist/katex.min.css'

import './plugins/breakable-katex/style.css'
import './style.css'

createApp(App).use(router).mount('#app')
