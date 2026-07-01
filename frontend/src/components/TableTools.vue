<template>
  <a-space class="table-tools" :size="6">
    <a-tooltip content="刷新"><a-button shape="circle" @click="$emit('refresh')"><template #icon><icon-refresh /></template></a-button></a-tooltip>
    <a-tooltip content="密度"><a-button shape="circle"><template #icon><icon-list /></template></a-button></a-tooltip>
    <a-tooltip content="列设置"><a-button shape="circle"><template #icon><icon-settings /></template></a-button></a-tooltip>
  </a-space>
</template>

<script setup>
defineEmits(['refresh'])
</script>
