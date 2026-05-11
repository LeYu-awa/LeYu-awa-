<template>
  <img
    :src="src"
    :style="{ width: iconSize, height: iconSize, objectFit: 'contain' }"
    draggable="false"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    src: string
    size?: number
  }>(),
  {
    size: 16
  }
)

const iconSize = computed(() => {
  return typeof props.size === 'number' ? `${props.size}px` : props.size
})
</script>