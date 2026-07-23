<template>
  <div class="page">
    <BackButton to="/game-hall" text="返回大厅" />
    <h2>排行榜</h2>
    <div class="tabs">
      <button :class="{ active: tab === 'total' }" @click="tab = 'total'">总榜</button>
      <button :class="{ active: tab === 'weekly' }" @click="tab = 'weekly'">周榜</button>
    </div>
    <div class="list">
      <div v-for="(item, i) in list" :key="i" class="row">
        <span class="rank">{{ i + 1 }}</span>
        <span class="name">{{ item.username }}</span>
        <span class="pts">{{ item.points }} 分</span>
      </div>
      <div v-if="list.length === 0" class="empty">暂无排行数据</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { getLeaderboard } from '@/api'
import type { LeaderboardEntry } from '@/api'
import BackButton from '@/components/BackButton.vue'

const tab = ref<'total' | 'weekly'>('total')
const list = ref<LeaderboardEntry[]>([])

async function loadLeaderboard() {
  try {
    list.value = await getLeaderboard(tab.value)
  } catch { list.value = [] }
}

onMounted(loadLeaderboard)
watch(tab, loadLeaderboard)
</script>

<style scoped>
.page { position: relative; padding: var(--space-10); color: var(--color-text-primary); text-align: center; }
h2 { margin-bottom: var(--space-5); font-size: var(--text-3xl); font-weight: var(--weight-semibold); }
.tabs { display: flex; gap: var(--space-2); justify-content: center; margin-bottom: var(--space-5); }
.tabs button {
  padding: var(--space-1) var(--space-5);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--color-text-secondary);
  cursor: pointer;
  font-size: var(--text-md);
  transition: all var(--transition-fast);
}
.tabs button.active {
  background: var(--color-accent);
  border-color: var(--color-accent);
  color: var(--color-bg-base);
}
.list { max-width: 480px; margin: 0 auto var(--space-8); }
.row {
  display: flex; align-items: center; gap: var(--space-3);
  padding: var(--space-3) var(--space-4); margin-bottom: var(--space-1);
  background: var(--color-surface-02); border-radius: var(--radius-md);
  transition: background var(--transition-fast);
}
.row:hover { background: var(--color-surface-03); }
.rank { font-weight: var(--weight-bold); color: var(--color-accent); width: 30px; }
.name { flex: 1; }
.pts { color: var(--color-accent); font-weight: var(--weight-medium); }
.empty { color: var(--color-text-tertiary); padding: var(--space-4); }
</style>
