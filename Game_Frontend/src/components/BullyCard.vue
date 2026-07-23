<template>
  <div class="bully-card">
    <div class="bully-avatar">霸</div>
    <div class="bully-name">{{ game.bullyName }}</div>
    <div class="bully-hp-bar">
      <div class="bully-hp-fill" :style="{ width: hpPercent + '%' }" />
      <span class="bully-hp-text">HP: {{ game.bullyHP }}/{{ game.maxBullyHP }}</span>
    </div>
    <div class="bully-damage">
      <el-icon :size="12"><Aim /></el-icon>
      <span>攻击力: {{ game.bullyMinDamage }}-{{ game.bullyMaxDamage }}</span>
    </div>
    <div v-if="game.bullyDebuff" class="bully-debuff">{{ game.bullyDebuff }}</div>
    <div v-if="game.bullyTarget" class="bully-target">
      <el-icon :size="12"><WarningFilled /></el-icon>
      <span>目标: {{ game.bullyTarget === 'player1' ? 'P1' : 'P2' }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Aim, WarningFilled } from '@element-plus/icons-vue'
import { useGameStore } from '@/store/game'

const game = useGameStore()

const hpPercent = computed(() => {
  return game.maxBullyHP > 0 ? (game.bullyHP / game.maxBullyHP) * 100 : 0
})
</script>

<style scoped>
.bully-card {
  text-align: center;
  color: var(--color-text-primary);
  padding: var(--space-4);
}
.bully-avatar {
  width: 80px; height: 80px;
  border-radius: var(--radius-full);
  background: var(--color-danger-muted);
  border: 2px solid var(--color-danger);
  color: var(--color-danger);
  display: flex; align-items: center; justify-content: center;
  margin: 0 auto var(--space-2);
  font-weight: var(--weight-bold);
  font-size: var(--text-xl);
}
.bully-name {
  font-size: var(--text-lg);
  margin-bottom: var(--space-3);
  font-weight: var(--weight-bold);
}
.bully-hp-bar {
  position: relative;
  height: 28px;
  background: var(--color-surface-03);
  border-radius: var(--radius-full);
  overflow: hidden;
  margin-bottom: var(--space-2);
}
.bully-hp-fill {
  height: 100%;
  background: linear-gradient(90deg, var(--color-success), var(--color-warning), var(--color-danger));
  transition: width var(--transition-slow);
  border-radius: var(--radius-full);
}
.bully-hp-text {
  position: absolute; inset: 0;
  display: flex; align-items: center; justify-content: center;
  font-weight: var(--weight-bold); font-size: var(--text-base);
  text-shadow: 0 1px 2px rgba(0,0,0,0.5);
}
.bully-damage {
  color: var(--color-danger);
  font-size: var(--text-sm);
  margin-bottom: var(--space-1);
  display: flex; align-items: center; justify-content: center; gap: var(--space-1);
}
.bully-debuff {
  color: var(--color-danger);
  font-size: var(--text-sm);
}
.bully-target {
  color: var(--color-warning);
  font-size: var(--text-sm);
  margin-top: var(--space-1);
  display: flex; align-items: center; justify-content: center; gap: var(--space-1);
}
</style>
