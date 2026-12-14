<script setup lang="ts">
import { ref, onUnmounted } from 'vue'
import { ArrowDown, ArrowUp, ChevronsUpDown, Download, Plus } from 'lucide-vue-next'
import { usePage, request, query, localTime, errorMessage, type Actor, type Certificate, type Page } from '../api'
import SearchBox from '../components/SearchBox.vue'
import State from '../components/State.vue'
import Pager from '../components/Pager.vue'
import CertificateDialog from '../components/CertificateDialog.vue'
import IssueDialog from '../components/IssueDialog.vue'

const props = defineProps<{actor: Actor}>()
const q = ref('')
const sort = ref('issue_date')
const order = ref('desc')
const columns = [
  ['learner_name', '学生姓名'], ['course_title', '课程名称'], ['serial_number', '证书编号'], ['issue_date', '颁发时间'],
]
const filters = () => ({ q: q.value, sort: sort.value, order: order.value })
const { data, loading, error, reload, page, size } = usePage<Page<Certificate>>(props.actor, 'certificates', filters)
const showIssue = ref(false)
const selected = ref<number>()
const downloading = ref(false)
const notice = ref('')
const controller = new AbortController()
onUnmounted(() => controller.abort())
function changeSort(column: string) {
  order.value = sort.value === column && order.value === 'asc' ? 'desc' : 'asc'
  sort.value = column
}
async function download() {
  if (downloading.value) return
  downloading.value = true
  notice.value = ''
  try {
    const res = await request(query('certificates/export', filters()), props.actor, { signal: controller.signal })
    const blob = await res.blob()
    if (controller.signal.aborted) return
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = 'certificates-' + props.actor.tenant_code + '.csv'
    link.click()
    setTimeout(() => URL.revokeObjectURL(link.href), 30000)
    notice.value = 'CSV 已生成，下载已开始。'
  } catch (err) {
    notice.value = '导出失败：' + errorMessage(err)
  } finally {
    downloading.value = false
  }
}
</script>
<template>
  <section class="card">
    <div class="toolbar">
      <SearchBox v-model="q" label="搜索学生姓名或证书编号"/>
      <div class="actions">
        <button :disabled="downloading" @click="download"><Download :size="17"/>{{ downloading ? '导出中…' : '导出 CSV' }}</button>
        <button class="primary" @click="showIssue = true"><Plus :size="18"/>批量颁发</button>
      </div>
    </div>
    <p v-if="notice" role="status" class="notice">{{ notice }} <button class="link" @click="notice = ''">关闭</button></p>
    <State :loading="loading" :error="error" :empty="!data?.items.length" label="证书" @retry="reload" @reset="q = ''">
      <div class="scroll">
        <table class="certs">
          <thead><tr>
            <th v-for="[key, label] in columns" :key="key" :aria-sort="key !== sort ? 'none' : order === 'asc' ? 'ascending' : 'descending'">
              <button class="sort" @click="changeSort(key)">{{ label }}
                <component :is="sort !== key ? ChevronsUpDown : order === 'asc' ? ArrowUp : ArrowDown" :size="15"/>
              </button>
            </th>
            <th>状态</th><th>操作</th>
          </tr></thead>
          <tbody>
            <tr v-for="item in data?.items" :key="item.id">
              <td><b>{{ item.learner_name }}</b></td><td>{{ item.course_title }}</td>
              <td><code>{{ item.serial_number }}</code></td><td>{{ localTime(item.issued_at, actor) }}</td>
              <td><span class="pill" :class="{ good: item.status === 'ACTIVE' }">{{ item.status === 'ACTIVE' ? '有效' : '已撤销' }}</span></td>
              <td><button class="link" @click="selected = item.id">查看详情</button></td>
            </tr>
          </tbody>
        </table>
      </div>
      <Pager v-model:page="page" v-model:size="size" :total="data?.total || 0" unit="张证书"/>
    </State>
  </section>
  <IssueDialog v-if="showIssue" :actor="actor" @close="showIssue = false" @issued="reload"/>
  <CertificateDialog v-if="selected" :actor="actor" :id="selected" @close="selected = undefined" @revoked="reload"/>
</template>
