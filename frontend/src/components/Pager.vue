<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
const props = defineProps<{ total: number; unit: string }>()
const page = defineModel<number>('page', { required: true })
const size = defineModel<number>('size', { required: true })
const last = computed(() => Math.max(1, Math.ceil(props.total / size.value)))
</script>

<template>
  <footer class="pager">
    <span>共 {{ total }} {{ unit }}</span>
    <select aria-label="每页条数" v-model="size">
      <option v-for="n in [5, 10, 20, 50, 100]" :key="n" :value="n">每页 {{ n }} 条</option>
    </select>
    <button aria-label="上一页" :disabled="page <= 1" @click="page--"><ChevronLeft :size="16"/></button>
    <span class="page-no">{{ page }}</span><small v-if="last > 1">/ {{ last }}</small>
    <button aria-label="下一页" :disabled="page >= last" @click="page++"><ChevronRight :size="16"/></button>
  </footer>
</template>
