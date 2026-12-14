<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { X } from 'lucide-vue-next'
defineProps<{ title: string; busy?: boolean }>()
defineEmits<{ close: [] }>()
const dialog = ref<HTMLDialogElement>()
onMounted(() => dialog.value?.showModal())
</script>

<template>
  <dialog ref="dialog" :aria-label="title" @cancel.prevent="!busy && $emit('close')">
    <div class="dialog-head">
      <h2>{{ title }}</h2>
      <button class="icon" aria-label="关闭" :disabled="busy" @click="$emit('close')"><X :size="20"/></button>
    </div>
    <div class="dialog-content"><slot/></div>
    <div v-if="$slots.footer" class="dialog-actions"><slot name="footer"/></div>
  </dialog>
</template>
