<template>
  <div class="player-info" :class="{ danger: stamina <= 20 }">
    <div class="dept-icon">{{ dept }}</div>
    <div class="info-text">
      <span class="stamina">{{ stamina }} 体力</span>
      <el-progress :percentage="stamina" :color="staminaColor" :show-text="false" class="stamina-bar" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  dept: string
  stamina: number
}>()

const staminaColor = computed(() => {
  if (props.stamina <= 20) return 'var(--color-danger)'
  if (props.stamina <= 50) return 'var(--color-warning)'
  return 'var(--color-success)'
})
</script>

<style scoped>
.player-info {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3) var(--space-4);
  background: var(--color-surface-02);
  border-radius: var(--radius-md);
  color: var(--color-text-primary);
  transition: box-shadow var(--transition-base);
}
.player-info.danger {
  box-shadow: 0 0 8px var(--color-danger-muted);
}
.dept-icon {
  width: 40px; height: 40px;
  border-radius: var(--radius-full);
  background: var(--color-accent);
  color: var(--color-bg-base);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: var(--text-sm);
  font-weight: var(--weight-bold);
}
.info-text { display: flex; flex-direction: column; gap: var(--space-1); }
.stamina-bar { width: 100px; }
.stamina { font-size: var(--text-base); }
</style>
