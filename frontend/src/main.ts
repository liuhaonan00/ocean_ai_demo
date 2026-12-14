import { createApp } from 'vue'
import { createRouter, createWebHashHistory } from 'vue-router'
import App from './App.vue'
import Students from './views/Students.vue'
import Courses from './views/Courses.vue'
import Certificates from './views/Certificates.vue'
import AuditLog from './views/AuditLog.vue'
import './style.css'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/learners', component: Students, name: '学生管理' },
    { path: '/courses', component: Courses, name: '课程管理' },
    { path: '/certificates', component: Certificates, name: '证书管理' },
    { path: '/audit-logs', component: AuditLog, name: '审计日志' },
    { path: '/:pathMatch(.*)*', redirect: '/learners' },
  ],
  scrollBehavior: () => ({ top: 0 }),
})
router.afterEach(to => { document.title = String(to.name) + ' · Ocean' })
createApp(App).use(router).mount('#app')
