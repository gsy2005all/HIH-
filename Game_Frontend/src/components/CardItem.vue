<template>
  <div
    class="card-item"
    :class="[`card-${type}`, { disabled }]"
    @click="!disabled && $emit('play')"
  >
    <span class="card-cost">{{ cost }}</span>
    <span class="card-dept">{{ dept }}</span>
    <strong class="card-name">{{ name }}</strong>
    <p class="card-desc">{{ description }}</p>
    <div class="card-tag" :class="`tag-${type}`">
      <el-icon class="tag-icon"><component :is="typeIcon" /></el-icon>
      <span>{{ typeLabel }}</span>
    </div>
    <div class="card-effect">
      <span v-if="damage > 0">+{{ damage }} 伤害</span>
      <span v-if="shield > 0">+{{ shield }} 护盾</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Switch, Aim, Download, Delete } from '@element-plus/icons-vue'

const props = defineProps<{
  name: string
  dept: string
  cost: number
  type: 'attack' | 'defend' | 'draw' | 'consume'
  description: string
  damage: number
  shield: number
  disabled?: boolean
}>()

defineEmits<{ play: [] }>()

const typeIcon = computed(() => {
  const icons = { defend: Switch, attack: Aim, draw: Download, consume: Delete }
  return icons[props.type]
})

const typeLabel = computed(() => {
  const labels = { defend: '防御', attack: '攻击', draw: '过牌', consume: '消耗' }
  return labels[props.type]
})
</script>

<style scoped>
.card-item {
  width: var(--card-width);
  height: var(--card-height);
  border-radius: var(--radius-md);
  padding: var(--space-3);
  display: flex;
  flex-direction: column;
  gap: 2px;
  background: var(--color-bg-elevated);
  border: 1px solid var(--color-border-subtle);
  cursor: pointer;
  transition: transform var(--transition-base), box-shadow var(--transition-base);
  user-select: none;
  position: relative;
}
.card-item:hover:not(.disabled) {
  transform: translateY(-6px);
  box-shadow: var(--shadow-md);
  border-color: var(--color-accent);
}
.card-item.disabled {
  opacity: 0.38;
  cursor: not-allowed;
}
.card-cost {
  font-size: var(--text-3xl);
  font-weight: var(--weight-bold);
  color: var(--color-accent);
}
.card-dept {
  font-size: var(--text-2xs);
  color: var(--color-text-tertiary);
}
.card-name {
  font-size: var(--text-base);
  line-height: var(--leading-tight);
  color: var(--color-text-primary);
}
.card-desc {
  font-size: var(--text-2xs);
  color: var(--color-text-secondary);
  margin: 0;
}
.card-attack { border-left: 3px solid var(--card-attack); }
.card-defend { border-left: 3px solid var(--card-defend); }
.card-draw { border-left: 3px solid var(--card-draw); }
.card-consume { border-left: 3px solid var(--card-consume); }

.card-tag {
  font-size: var(--text-2xs);
  padding: 1px var(--space-2);
  border-radius: var(--radius-sm);
  display: flex;
  align-items: center;
  gap: 3px;
  align-self: flex-start;
}
.tag-icon { width: 10px; height: 10px; }
.tag-attack { background: var(--color-danger-muted); color: var(--color-danger); }
.tag-defend { background: var(--color-info-muted); color: var(--color-info); }
.tag-draw { background: var(--color-accent-muted); color: var(--color-accent); }
.tag-consume { background: var(--color-surface-03); color: var(--color-text-tertiary); }

.card-effect {
  font-size: var(--text-2xs);
  color: var(--color-success);
  display: flex;
  gap: var(--space-2);
}
</style>
