import { createRouter, createWebHistory } from "vue-router";

import HelloWorld from "../components/HelloWorld.vue";
import ViewPosts from "../components/ViewPosts.vue";
//import OdaiPage from '../views/GrammarPage.vue'

const routes = [
  { path: "/", component: ViewPosts },
  { path: "/hello", component: HelloWorld },
  //{ path: '/odai', component: OdaiPage },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

export default router;
