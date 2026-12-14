<script setup lang="ts">
import { SearchX, LoaderCircle, CircleAlert } from 'lucide-vue-next'
defineProps<{ loading: boolean; error: string; empty: boolean; label: string }>()
defineEmits<{ retry: []; reset: [] }>()
</script>
<template>
  <div v-if="loading || error || empty" class="empty" role="status">
    <template v-if="error"><CircleAlert :size="28"/>{{ error }}<button @click="$emit('retry')">重新加载</button></template>
    <template v-else-if="loading"><LoaderCircle class="spin" :size="24"/>正在加载{{ label }}…</template>
    <template v-else><SearchX :size="28"/>没有匹配的{{ label }}<button class="link" @click="$emit('reset')">清空筛选</button></template>
  </div>
  <slot v-else/>
</template>
