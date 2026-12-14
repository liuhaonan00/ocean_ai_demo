<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Users, BookOpen, Award, History, ChevronDown, Clock3, Menu, X } from 'lucide-vue-next'
import { useQuery, type Actor } from './api'

const links = [
  { path: '/learners', name: '学生管理', icon: Users },
  { path: '/courses', name: '课程管理', icon: BookOpen },
  { path: '/certificates', name: '证书管理', icon: Award },
  { path: '/audit-logs', name: '审计日志', icon: History },
]
const route = useRoute()
const router = useRouter()
const expanded = ref(false)
const { data: actors, loading, error, reload } = useQuery<Actor[]>(() => 'actors')
const email = ref(sessionStorage.getItem('ocean-actor') || '')
const actor = computed(() => actors.value?.find(a => a.email === email.value) || actors.value?.[0])
async function switchActor(event: Event) {
  const value = (event.target as HTMLSelectElement).value
  // Clear the old tenant's course before mounting queries under the new identity.
  if (route.query.course_id) await router.replace({ path: route.path })
  email.value = value
  sessionStorage.setItem('ocean-actor', value)
}
</script>

<template>
  <div class="shell" @keydown.esc="expanded = false">
    <button v-if="expanded" class="scrim" aria-label="关闭菜单" @click="expanded = false"></button>
    <aside :class="{ expanded }">
      <div class="brand">
        <svg width="38" height="38" viewBox="0 0 40 40" aria-hidden="true">
          <rect width="40" height="40" rx="11" fill="#1760f6"/>
          <path d="M8 17Q14 11 20 15T32 13 M8 26Q14 20 20 24T32 22" stroke="white" stroke-width="3.2" stroke-linecap="round" fill="none"/>
        </svg>
        Ocean
        <button class="mobile icon" aria-label="收起菜单" @click="expanded = false"><X/></button>
      </div>
      <nav>
        <RouterLink v-for="link in links" :key="link.path" :to="link.path" @click="expanded = false">
          <component :is="link.icon" :size="20"/>{{ link.name }}
        </RouterLink>
      </nav>
    </aside>
    <div class="workspace">
      <header>
        <button class="mobile icon" aria-label="打开菜单" @click="expanded = true"><Menu/></button>
        <b class="app-title">培训管理后台</b>
        <label v-if="actor" class="account">
          <span class="avatar">{{ actor.email[0].toUpperCase() }}</span>
          {{ actor.tenant_code }} · {{ actor.email }} <ChevronDown :size="16"/>
          <select aria-label="切换管理员" :value="actor.email" @change="switchActor">
            <option v-for="item in actors" :key="item.email" :value="item.email">{{ item.tenant_code }} · {{ item.email }}</option>
          </select>
        </label>
      </header>
      <main v-if="actor">
        <div class="heading"><h1>{{ route.name }}</h1><span><Clock3 :size="17"/>{{ actor.timezone }}</span></div>
        <RouterView v-slot="{ Component }">
          <component :is="Component" :key="actor.email" :actor="actor"/>
        </RouterView>
      </main>
      <div v-else class="empty" role="status">
        {{ loading ? '正在加载管理员…' : error || '没有可用的管理员' }}
        <button v-if="!loading" @click="reload">重试</button>
      </div>
    </div>
  </div>
</template>
