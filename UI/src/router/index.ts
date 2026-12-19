import { createRouter, createWebHistory } from 'vue-router'

import ViewHealth from '../components/Health.vue'
import HelloWorld from '../components/HelloWorld.vue'
import PostBoke from '../components/PostJokeMock.vue'
import PostOdai from '../components/PostPromptMock.vue'
import Ranking from '../components/Ranking.vue'
import Serch from '../components/Serch.vue'
import ViewOdai from '../components/ViewOdai.vue'
import ViewPosts from '../components/ViewPosts.vue'
import ViewPromptJokes from '../components/ViewPromptJokes.vue'
//import OdaiPage from '../views/GrammarPage.vue'

const routes = [
  { path: '/', component: ViewPosts },
  { path: '/hello', component: HelloWorld },
  { path: '/odai', component: ViewOdai },
  { path: '/odai/post', component: PostOdai },
  { path: '/odai/:promptId', name: 'prompt-jokes', component: ViewPromptJokes },
  { path: '/boke', component: HelloWorld },
  { path: '/boke/post', component: PostBoke },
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
