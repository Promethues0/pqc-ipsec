<template>
  <div class="chevron-steps">
    <div
      v-for="(s, i) in steps"
      :key="i"
      class="chevron"
      :class="{ active: i === current, done: i < current }"
    >
      <span>{{ s }}</span>
    </div>
  </div>
</template>

<script setup>
defineProps({
  steps: { type: Array, required: true },
  current: { type: Number, default: 0 },
})
</script>

<style scoped>
.chevron-steps { display: flex; width: 100%; }
.chevron {
  flex: 1;
  position: relative;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #fff;
  color: #4e5969;
  font-size: 14px;
  border: 1px solid #e5e6eb;
  border-right: none;
  margin-right: 14px;
}
.chevron:last-child { margin-right: 0; border-right: 1px solid #e5e6eb; }
/* 箭头三角 */
.chevron::after {
  content: '';
  position: absolute;
  right: -14px;
  top: -1px;
  width: 0; height: 0;
  border-top: 24px solid transparent;
  border-bottom: 24px solid transparent;
  border-left: 14px solid #fff;
  z-index: 2;
}
.chevron::before {
  content: '';
  position: absolute;
  right: -16px;
  top: -1px;
  width: 0; height: 0;
  border-top: 25px solid transparent;
  border-bottom: 25px solid transparent;
  border-left: 15px solid #e5e6eb;
  z-index: 1;
}
.chevron:last-child::after, .chevron:last-child::before { display: none; }

.chevron.done { background: #94bfff; color: #fff; border-color: #94bfff; }
.chevron.done::after { border-left-color: #94bfff; }
.chevron.done::before { border-left-color: #94bfff; }
.chevron.active { background: #165dff; color: #fff; border-color: #165dff; }
.chevron.active::after { border-left-color: #165dff; }
.chevron.active::before { border-left-color: #165dff; }
</style>
