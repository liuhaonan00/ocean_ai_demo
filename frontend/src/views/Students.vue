<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Users, BookOpen, CircleCheck, ChevronRight } from 'lucide-vue-next'
import { usePage, useQuery, type Actor, type Course, type StudentPage } from '../api'
import Pager from '../components/Pager.vue'
import SearchBox from '../components/SearchBox.vue'
import State from '../components/State.vue'
import EnrollmentDialog from '../components/EnrollmentDialog.vue'

const props = defineProps<{ actor: Actor }>()
const route = useRoute()
const router = useRouter()
const q = ref('')
const status = ref('')
const course = computed({
  get: () => String(route.query.course_id || ''),
  set: value => { router.replace({ path: '/learners', query: value ? { course_id: value } : {} }) },
})
const selected = ref<number>()
const courses = useQuery<Course[]>(() => 'courses', props.actor)
const { data, error, loading, page, size, reload } = usePage<StudentPage>(props.actor, 'learners', () => ({
  q: q.value, status: status.value, course_id: course.value,
}))
function reset() {
  q.value = ''
  status.value = ''
  course.value = ''
}
function initials(name: string) {
  return name.split(/\s+/).map(s => s[0]).join('').slice(0, 2).toUpperCase()
}
</script>

<template>
  <div class="stats">
    <div class="card metric"><span class="tile"><Users/></span><div>学生总数<strong>{{ data?.summary.learners ?? '—' }}</strong></div></div>
    <div class="card metric"><span class="tile purple"><BookOpen/></span><div>选课记录<strong>{{ data?.summary.enrollments ?? '—' }}</strong></div></div>
    <div class="card metric"><span class="tile green"><CircleCheck/></span><div>已完课记录<strong>{{ data?.summary.completed ?? '—' }}</strong></div></div>
  </div>
  <section class="card">
    <div class="toolbar">
      <SearchBox v-model="q" label="搜索学生姓名"/>
      <select aria-label="课程筛选" v-model="course">
        <option value="">全部课程</option>
        <option v-for="c in courses.data.value" :key="c.id" :value="String(c.id)">{{ c.title }}</option>
      </select>
      <select v-model="status" aria-label="选课状态">
        <option value="">选课状态</option><option value="NOT_ENROLLED">未选课</option>
        <option value="INCOMPLETE">未完课</option><option value="COMPLETED">已完课</option>
      </select>
      <button class="link" @click="reset">重置</button>
      <button v-if="courses.error.value" class="link" @click="courses.reload">重新加载课程</button>
    </div>
    <State :loading="loading" :error="error" :empty="!data?.items.length" label="学生" @retry="reload" @reset="reset">
      <div class="scroll">
        <table class="roster">
          <thead><tr><th>学生姓名</th><th>已选课程</th><th>完课进度</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="student in data?.items" :key="student.id">
              <td><div class="person"><span class="avatar" :class="'tone' + student.id % 5">{{ initials(student.name) }}</span>{{ student.name }}</div></td>
              <td><span class="tag" v-for="(name, index) in student.courses" :key="index">{{ name }}</span><span v-if="!student.courses.length">未选课</span></td>
              <td>
                <div class="progress" v-if="student.courses.length">
                  <progress :value="student.completed_count" :max="student.courses.length" :class="{ full: student.completed_count === student.courses.length }"/>
                  {{ student.completed_count }}/{{ student.courses.length }}
                </div>
                <span v-else>—</span>
              </td>
              <td><button class="link" @click="selected = student.id">选课详情<ChevronRight :size="15"/></button></td>
            </tr>
          </tbody>
        </table>
      </div>
      <Pager v-model:page="page" v-model:size="size" :total="data?.total || 0" unit="名学生"/>
    </State>
  </section>
  <EnrollmentDialog v-if="selected" :actor="actor" :id="selected" @close="selected = undefined"/>
</template>
