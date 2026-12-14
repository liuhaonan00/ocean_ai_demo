<script setup lang="ts">
import { computed, ref } from 'vue'
import { LoaderCircle } from 'lucide-vue-next'
import { request, useQuery, errorMessage, type Actor, type Batch, type Course } from '../api'
import Modal from './Modal.vue'

const props = defineProps<{ actor: Actor; courseId?: number }>()
const emit = defineEmits<{ close: []; issued: [] }>()
const { data: courses, error, reload } = useQuery<Course[]>(() => 'courses', props.actor)
const id = ref(props.courseId || 0)
const selected = computed(() => courses.value?.find(c => c.id === id.value))
const busy = ref(false)
const failure = ref('')
const result = ref<Batch>()
const reasons: Record<string, string> = {
  INCOMPLETE: '未完课', PREVIOUSLY_REVOKED: '曾撤销', ALREADY_CERTIFIED: '已持证', SERIAL_CONFLICT: '证书编号冲突',
}
const labels = { issued: '已颁发', skipped: '已跳过', failed: '失败' }
let attempt: { course: number; key: string } | undefined

async function submit() {
  if (busy.value || !selected.value?.eligible_count || result.value) return
  busy.value = true
  failure.value = ''
  try {
    if (attempt?.course !== id.value) attempt = { course: id.value, key: crypto.randomUUID() }
    const res = await request('certificates/bulk-issue', props.actor, {
      method: 'POST',
      headers: { 'Idempotency-Key': attempt.key, 'Content-Type': 'application/json' },
      body: JSON.stringify({ course_id: id.value }),
    })
    result.value = await res.json()
    emit('issued')
  } catch (err) {
    failure.value = errorMessage(err)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <Modal :title="result ? '颁发结果' : '批量颁发证书'" :busy="busy" @close="emit('close')">
    <template v-if="result">
      <h3>{{ selected?.title }}</h3>
      <p class="hint">颁发 {{ result.summary.issued }} · 跳过 {{ result.summary.skipped }} · 失败 {{ result.summary.failed }}</p>
      <div class="outcome" v-for="item in result.results" :key="item.learner_id">
        <b>{{ item.learner_name }}</b>
        <span class="pill" :class="{ good: item.outcome === 'issued', bad: item.outcome === 'failed' }">{{ labels[item.outcome] }}</span>
        <span>{{ item.reason ? (reasons[item.reason] || item.reason) : item.serial_number }}</span>
      </div>
    </template>
    <p v-else-if="error" role="alert">{{ error }} <button @click="reload">重试</button></p>
    <template v-else>
      <label class="field">选择课程
        <select v-model="id" :disabled="busy || !courses" @change="failure = ''">
          <option disabled :value="0">{{ courses ? '请选择课程' : '正在加载课程…' }}</option>
          <option v-for="course in courses" :key="course.id" :value="course.id">{{ course.title }}</option>
        </select>
      </label>
      <div v-if="selected" class="issue-counts">
        <div>已完课<strong>{{ selected.completed_count }} 人</strong></div>
        <div>可颁发<strong>{{ selected.eligible_count }} 人</strong></div>
      </div>
      <p class="hint" role="status">{{ busy ? '正在颁发证书，请勿重复提交…' : selected?.eligible_count === 0 ? '当前课程没有可颁发证书的学生。' : '仅为已完课且从未获证的学生颁发。' }}</p>
      <p v-if="failure" role="alert">{{ failure }}，请使用下方按钮重试。</p>
    </template>
    <template #footer>
      <button v-if="result" class="primary" @click="emit('close')">完成</button>
      <template v-else>
        <button :disabled="busy" @click="emit('close')">取消</button>
        <button class="primary" :disabled="busy || !selected?.eligible_count" @click="submit">
          <LoaderCircle v-if="busy" :size="16" class="spin"/>{{ busy ? '颁发中…' : failure ? '重试' : '确认颁发' }}
        </button>
      </template>
    </template>
  </Modal>
</template>
