<script setup lang="ts">
import { Search } from 'lucide-vue-next'
defineProps<{ label: string }>()
const value = defineModel<string>()
</script>
<template>
  <label class="search">
    <Search :size="18"/><input type="search" :placeholder="label" :aria-label="label" v-model="value"/>
  </label>
</template>
