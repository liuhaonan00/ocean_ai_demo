<script setup lang="ts">
import { ref } from 'vue'
import { Check, Ban, ArrowDown } from 'lucide-vue-next'
import { usePage, localTime, type Actor, type Audit, type Page } from '../api'
import SearchBox from '../components/SearchBox.vue'
import State from '../components/State.vue'
import Pager from '../components/Pager.vue'
import CertificateDialog from '../components/CertificateDialog.vue'

const props = defineProps<{ actor: Actor }>()
const q = ref('')
const event = ref('')
const from = ref('')
const to = ref('')
const selected = ref<number>()
const { data, loading, error, reload, page, size } = usePage<Page<Audit>>(props.actor, 'audit-logs', () => ({
  q: q.value, event: event.value, from: from.value, to: to.value,
}))
function reset() {
  q.value = event.value = from.value = to.value = ''
}
</script>

<template>
  <section class="card">
    <div class="toolbar">
      <SearchBox v-model="q" label="搜索学生姓名或证书编号"/>
      <select v-model="event" aria-label="操作类型">
        <option value="">全部操作</option><option value="ISSUED">颁发</option><option value="REVOKED">撤销</option>
      </select>
      <div class="range">
        <input type="date" aria-label="开始日期" v-model="from" :max="to"/>
        <span>至</span>
        <input type="date" aria-label="结束日期" v-model="to" :min="from"/>
      </div>
      <button class="link" @click="reset">重置</button>
    </div>
    <p v-if="to && from > to" class="notice" role="alert">开始日期不能晚于结束日期。</p>
    <State v-else :loading="loading" :error="error" :empty="!data?.items.length" label="审计记录" @retry="reload" @reset="reset">
      <div class="scroll">
        <table class="events">
          <thead><tr><th>操作时间 <ArrowDown :size="14"/></th><th>操作类型</th><th>学生 / 课程</th><th>证书编号</th><th>操作人</th></tr></thead>
          <tbody>
            <tr v-for="item in data?.items" :key="item.id">
              <td>{{ localTime(item.occurred_at, actor) }}</td>
              <td>
                <span v-if="item.event === 'ISSUED'" class="pill good"><Check :size="14"/>颁发</span>
                <span v-else class="pill bad"><Ban :size="14"/>撤销</span>
              </td>
              <td><b>{{ item.learner_name }}</b><small>{{ item.course_title }}</small></td>
              <td><button class="link" @click="selected = item.certificate_id">{{ item.serial_number }}</button></td>
              <td>{{ item.admin_email }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <Pager v-model:page="page" v-model:size="size" :total="data?.total || 0" unit="条记录"/>
    </State>
  </section>
  <CertificateDialog v-if="selected" :id="selected" :actor="actor" read-only @close="selected = undefined"/>
</template>
