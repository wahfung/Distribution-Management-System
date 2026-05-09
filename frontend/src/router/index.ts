import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      redirect: '/sites'
    },
    {
      path: '/sites',
      name: 'sites',
      component: () => import('../views/SiteManagement.vue')
    },
    {
      path: '/tasks',
      name: 'tasks',
      component: () => import('../views/TaskList.vue')
    },
    {
      path: '/issues',
      name: 'issues',
      component: () => import('../views/IssueList.vue')
    }
  ]
})

export default router
