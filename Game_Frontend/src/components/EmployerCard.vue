<template>
  <div class="employer-card">
    <div class="employer-avatar">雇</div>
    <div class="employer-name">{{ game.employerName }}</div>
    <div v-if="game.employerTrait" class="employer-trait" :class="traitClass">
      {{ game.employerTrait.name }}
      <el-tooltip :content="game.employerTrait.description" placement="top">
        <el-icon :size="12"><QuestionFilled /></el-icon>
      </el-tooltip>
    </div>
    <div v-if="game.shield > 0" class="employer-shield">
      <el-icon :size="12"><Switch /></el-icon>
      <span>护盾: {{ game.shield }}</span>
    </div>
    <div v-if="game.employerLastAction" class="employer-action">
      {{ game.employerLastAction }}
    </div>
    <div class="employer-hint">击败霸凌者即可获得酬劳</div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { QuestionFilled, Switch } from '@element-plus/icons-vue'
import { useGameStore } from '@/store/game'

const game = useGameStore()

const traitClass = computed(() => {
  if (!game.employerTrait) return ''
  return game.employerTrait.helpChance >= 0.6 ? 'trait-helpful' : 'trait-harmful'
})
</script>

<style scoped>
.employer-card {
  text-align: center;
  color: var(--color-text-primary);
  padding: var(--space-4);
}
.employer-avatar {
  width: 80px; height: 80px;
  border-radius: var(--radius-full);
  background: var(--color-warning-muted);
  border: 2px solid var(--color-warning);
  color: var(--color-warning);
  display: flex; align-items: center; justify-content: center;
  margin: 0 auto var(--space-2);
  font-weight: var(--weight-bold);
  font-size: var(--text-xl);
}
.employer-name {
  font-size: var(--text-lg);
  margin-bottom: var(--space-2);
  font-weight: var(--weight-bold);
}
.employer-trait {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: var(--text-xs);
  padding: 2px var(--space-3);
  border-radius: var(--radius-full);
  margin-bottom: var(--space-2);
}
.trait-helpful { background: var(--color-success-muted); color: var(--color-success); }
.trait-harmful { background: var(--color-danger-muted); color: var(--color-danger); }
.employer-shield {
  color: var(--color-info);
  font-size: var(--text-sm);
  margin-bottom: var(--space-1);
  display: flex; align-items: center; justify-content: center; gap: var(--space-1);
}
.employer-action {
  font-size: var(--text-sm);
  color: var(--color-accent);
  margin-top: var(--space-2);
  padding: var(--space-1) var(--space-3);
  background: var(--color-surface-02);
  border-radius: var(--radius-sm);
}
.employer-hint {
  color: var(--color-text-tertiary);
  font-size: var(--text-2xs);
  margin-top: var(--space-3);
}
</style>
