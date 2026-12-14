<script setup lang="ts">
import { ref } from 'vue'
import { TriangleAlert } from 'lucide-vue-next'
import { request, useQuery, errorMessage, localTime, type Actor, type Detail } from '../api'
import Modal from './Modal.vue'

const props = defineProps<{ actor: Actor; id: number; readOnly?: boolean }>()
const emit = defineEmits<{ close: []; revoked: [] }>()
const path = 'certificates/' + props.id
const { data, error, reload } = useQuery<Detail>(() => path, props.actor)
const confirming = ref(false)
const busy = ref(false)
const failure = ref('')
async function revoke() {
  if (busy.value || props.readOnly || !confirming.value || data.value?.status !== 'ACTIVE') return
  busy.value = true
  failure.value = ''
  try {
    data.value = await (await request(path + '/revoke', props.actor, { method: 'POST' })).json()
    confirming.value = false
    emit('revoked')
  } catch (err) {
    failure.value = errorMessage(err)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <Modal :title="confirming ? '确认撤销证书？' : '证书详情'" :busy="busy" @close="emit('close')">
    <template v-if="data">
      <template v-if="confirming">
        <h3>{{ data.learner_name }} · {{ data.course_title }}</h3>
        <p>{{ data.serial_number }}</p>
        <p class="warning"><TriangleAlert :size="18"/>撤销后无法恢复，也不能重新颁发。</p>
        <p v-if="failure" role="alert">{{ failure }}</p>
      </template>
      <dl v-else>
        <dt>证书状态</dt><dd><span class="pill" :class="{ good: data.status === 'ACTIVE' }">{{ data.status === 'ACTIVE' ? '有效' : '已撤销' }}</span></dd>
        <dt>证书编号</dt><dd>{{ data.serial_number }}</dd>
        <dt>学生姓名</dt><dd>{{ data.learner_name }}</dd>
        <dt>课程名称</dt><dd>{{ data.course_title }}</dd>
        <dt>颁发时间</dt><dd>{{ localTime(data.issued_at, actor) }}</dd>
        <template v-if="data.revoked_at"><dt>撤销时间</dt><dd>{{ localTime(data.revoked_at, actor) }}</dd></template>
        <dt>时区</dt><dd>{{ data.timezone }}</dd>
      </dl>
    </template>
    <p v-else-if="error" role="alert">{{ error }} <button @click="reload">重试</button></p>
    <p v-else>正在加载证书…</p>
    <template #footer>
      <template v-if="confirming">
        <button :disabled="busy" @click="confirming = false; failure = ''">取消</button>
        <button class="danger" :disabled="busy" @click="revoke">{{ busy ? '撤销中…' : '确认撤销' }}</button>
      </template>
      <button v-else-if="data?.status === 'ACTIVE' && !readOnly" class="outline-danger" @click="confirming = true">撤销证书</button>
      <button v-else @click="emit('close')">完成</button>
    </template>
  </Modal>
</template>
