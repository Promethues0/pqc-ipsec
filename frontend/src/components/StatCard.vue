<template>
  <div class="stat-card">
    <div class="stat-info">
      <div class="stat-label">{{ label }}</div>
      <div class="stat-value" :style="{ color: valueColor }">
        <slot>{{ value }}</slot>
      </div>
    </div>
    <div class="stat-icon" :style="{ background: iconBg }">
      <component :is="icon" :style="{ fontSize: '24px', color: iconColor }" />
    </div>
  </div>
</template>

<script setup>
defineProps({
  label: String,
  value: [String, Number],
  valueColor: { type: String, default: '#2b2520' },
  icon: { type: [String, Object], default: 'icon-desktop' },
  iconColor: { type: String, default: '#b4552d' },
  iconBg: { type: String, default: '#f6e7df' },
})
</script>

<style scoped>
.stat-card {
  background: #fff;
  border-radius: 12px;
  padding: 20px 22px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border: 1px solid var(--zl-line, #efe9e2);
  box-shadow: var(--zl-shadow, 0 1px 3px rgba(74, 47, 26, 0.04), 0 6px 18px rgba(74, 47, 26, 0.045));
  flex: 1;
  min-width: 0;
  transition: box-shadow 0.2s ease, transform 0.2s ease;
}
.stat-card:hover {
  box-shadow: var(--zl-shadow-hover, 0 2px 6px rgba(74, 47, 26, 0.06), 0 10px 28px rgba(74, 47, 26, 0.07));
  transform: translateY(-1px);
}
.stat-label { color: var(--zl-text-3, #9a8f86); font-size: 13px; margin-bottom: 10px; letter-spacing: 0.2px; }
.stat-value { font-size: 22px; font-weight: 650; letter-spacing: 0.2px; }
.stat-icon {
  width: 48px; height: 48px; border-radius: 12px;
  display: flex; align-items: center; justify-content: center; flex-shrink: 0;
}
</style>
