import { createRouter, createWebHistory } from 'vue-router'

import ViewHealth from '../components/Health.vue'
import HelloWorld from '../components/HelloWorld.vue'
import Ranking from '../components/Ranking.vue'
import Serch from '../components/Serch.vue'
import ViewOdai from '../components/ViewOdai.vue'
import ViewPostJoke from '../components/ViewPostJoke.vue'
import ViewPostPrompt from '../components/ViewPostPrompt.vue'
import ViewPosts from '../components/ViewPosts.vue'
import ViewPromptJokes from '../components/ViewPromptJokes.vue'
//import OdaiPage from '../views/GrammarPage.vue'

const routes = [
  { path: '/', component: ViewPosts },
  { path: '/hello', component: HelloWorld },
  { path: '/odai', component: ViewOdai },
  { path: '/odai/post', component: ViewPostPrompt },
  { path: '/odai/:promptId', name: 'prompt-jokes', component: ViewPromptJokes },
  { path: '/boke', component: HelloWorld },
  { path: '/boke/post', component: ViewPostJoke },
  { path: '/search', component: Serch },
  { path: '/health', component: ViewHealth },
  { path: '/ranking', component: Ranking }

  //{ path: '/odai', component: OdaiPage },
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
