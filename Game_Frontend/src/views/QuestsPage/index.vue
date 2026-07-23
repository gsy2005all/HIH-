<template>
  <div class="page">
    <BackButton to="/game-hall" text="返回大厅" />
    <h2>任务</h2>
    <div class="list">
      <div v-for="q in quests" :key="q.id" class="card" :class="{ done: q.progress >= q.target }">
        <div class="q-icon">
          <el-icon :size="20"><component :is="getIcon(q.icon || 'star')" /></el-icon>
        </div>
        <div class="q-info">
          <div class="q-name">{{ q.name }}</div>
          <div class="q-desc">{{ q.description }}</div>
          <div class="q-progress">{{ q.progress }}/{{ q.target }}</div>
        </div>
        <div class="q-reward">
          <el-icon :size="14"><Coin /></el-icon>
          <span>{{ q.reward }}积分</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Coin } from '@element-plus/icons-vue'
import { getIcon } from '@/utils/iconMap'
import { getQuests } from '@/api'
import type { Quest } from '@/api'
import BackButton from '@/components/BackButton.vue'

const quests = ref<Quest[]>([])

onMounted(async () => {
  try {
    quests.value = await getQuests()
  } catch { quests.value = [] }
})
</script>

<style scoped>
.page { position: relative; padding: var(--space-10); color: var(--color-text-primary); max-width: 640px; margin: 0 auto; }
h2 { text-align: center; margin-bottom: var(--space-6); font-size: var(--text-3xl); font-weight: var(--weight-semibold); }
.list { margin-bottom: var(--space-8); }
.card {
  display: flex; align-items: center; gap: var(--space-4);
  padding: var(--space-4) var(--space-5); margin-bottom: var(--space-2);
  background: var(--color-surface-02); border-radius: var(--radius-lg);
  border: 1px solid var(--color-border-subtle);
  transition: background var(--transition-fast);
}
.card:hover { background: var(--color-surface-03); }
.card.done { border-left: 3px solid var(--color-success); }
.q-icon {
  width: 40px; height: 40px;
  display: flex; align-items: center; justify-content: center;
  border-radius: var(--radius-md);
  background: var(--color-surface-03);
  color: var(--color-accent);
  flex-shrink: 0;
}
.q-info { flex: 1; }
.q-name { font-weight: var(--weight-semibold); }
.q-desc { font-size: var(--text-sm); color: var(--color-text-secondary); }
.q-progress { font-size: var(--text-sm); color: var(--color-accent); }
.q-reward {
  display: flex; align-items: center; gap: var(--space-1);
  color: var(--color-accent); font-size: var(--text-base); flex-shrink: 0;
}
</style>
