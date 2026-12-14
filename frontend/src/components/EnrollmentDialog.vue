<script setup lang="ts">
import { useQuery, localTime, type Actor, type Enrollment } from '../api'
import Modal from './Modal.vue'

const props = defineProps<{ actor: Actor; id: number }>()
defineEmits<{ close: [] }>()
const { data, error, reload } = useQuery<{ learner_name: string; items: Enrollment[] }>(
  () => 'learners/' + props.id + '/enrollments', props.actor)
</script>

<template>
  <Modal title="选课详情" @close="$emit('close')">
    <template v-if="data">
      <h3>{{ data.learner_name }}</h3>
      <p class="muted">{{ actor.timezone }} · 共 {{ data.items.length }} 门课程</p>
      <div v-for="item in data.items" :key="item.course_id" class="enrollment">
        <div class="spread"><b>{{ item.course_title }}</b>
          <span class="pill" :class="{ good: item.completed_at }">{{ item.completed_at ? '已完课' : '未完课' }}</span>
        </div>
        <p v-if="item.completed_at">完课时间　{{ localTime(item.completed_at, actor) }}</p>
        <p v-if="item.serial_number">证书编号　{{ item.serial_number }} · {{ item.certificate_status === 'ACTIVE' ? '有效' : '已撤销' }}</p>
        <p v-else-if="item.completed_at">可颁发证书</p>
      </div>
    </template>
    <p v-else-if="error" role="alert">{{ error }} <button @click="reload">重试</button></p>
    <p v-else>正在加载选课记录…</p>
  </Modal>
</template>
