<script setup lang="ts">
import { computed, ref } from 'vue'
import { ShieldCheck, LockKeyhole, Info } from 'lucide-vue-next'
import { useQuery, type Actor, type Course } from '../api'
import SearchBox from '../components/SearchBox.vue'
import State from '../components/State.vue'
import IssueDialog from '../components/IssueDialog.vue'

const props = defineProps<{ actor: Actor }>()
const { data, loading, error, reload } = useQuery<Course[]>(() => 'courses', props.actor)
const q = ref('')
const selected = ref<number>()
const matches = computed(() => (data.value || []).filter(c => c.title.toLowerCase().includes(q.value.trim().toLowerCase())))
const percent = (c: Course) => c.enrolled_count ? Math.round(100 * c.completed_count / c.enrolled_count) : 0
</script>

<template>
  <div class="course-search"><SearchBox v-model="q" label="搜索课程名称"/><span>共 {{ matches.length }} 门课程</span></div>
  <State :loading="loading" :error="error" :empty="!matches.length" label="课程" @retry="reload" @reset="q = ''">
    <div class="courses">
      <article v-for="item in matches" :key="item.id" class="card course">
        <div class="course-title">
          <span class="tile" :class="{ purple: item.id % 2 === 0 }">
            <ShieldCheck v-if="item.id % 2"/><LockKeyhole v-else/>
          </span>
          <div><h2>{{ item.title }}</h2><span class="muted">课程 ID {{ item.id }}</span></div>
        </div>
        <div class="counts">
          <div><strong>{{ item.enrolled_count }}</strong>已选课</div>
          <div><strong>{{ item.completed_count }}</strong>已完课</div>
          <div><strong>{{ item.eligible_count }}</strong>可发证</div>
        </div>
        <div class="spread">完课率<b>{{ percent(item) }}%</b></div>
        <progress :value="percent(item)" max="100"/>
        <div class="course-actions">
          <RouterLink class="button outline" :to="{ path: '/learners', query: { course_id: item.id } }">查看学生</RouterLink>
          <button class="primary" :disabled="!item.eligible_count" @click="selected = item.id">批量颁发</button>
        </div>
      </article>
    </div>
    <p class="hint"><Info :size="16"/>仅已完课且从未获证的学生可发证。</p>
  </State>
  <IssueDialog v-if="selected" :course-id="selected" :actor="actor" @close="selected = undefined" @issued="reload"/>
</template>
