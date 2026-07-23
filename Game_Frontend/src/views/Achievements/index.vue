<template>
  <div class="page">
    <BackButton to="/game-hall" text="返回大厅" />
    <h2>成就</h2>
    <div class="grid">
      <div v-for="a in user.achievements" :key="a.id" class="card" :class="{ locked: !a.unlockedAt }">
        <div class="card-icon">
          <el-icon :size="28"><component :is="getIcon(a.icon || 'trophy')" /></el-icon>
        </div>
        <div class="name">{{ a.name }}</div>
        <div class="desc">{{ a.description }}</div>
        <div class="time">{{ a.unlockedAt ? '已解锁' : '未解锁' }}</div>
      </div>
      <div v-if="user.achievements.length === 0" class="empty">暂无成就数据</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useUserStore } from '@/store/user'
import BackButton from '@/components/BackButton.vue'
import { getIcon } from '@/utils/iconMap'

const user = useUserStore()
onMounted(() => user.loadAchievements())
</script>

<style scoped>
.page { position: relative; padding: var(--space-10); color: var(--color-text-primary); text-align: center; }
h2 { margin-bottom: var(--space-6); font-size: var(--text-3xl); font-weight: var(--weight-semibold); }
.grid { display: flex; flex-wrap: wrap; gap: var(--space-4); justify-content: center; margin-bottom: var(--space-8); }
.card {
  width: 180px; padding: var(--space-5);
  background: var(--color-surface-02); border-radius: var(--radius-lg);
  border: 1px solid var(--color-border-subtle);
  transition: all var(--transition-base);
}
.card:hover { background: var(--color-surface-03); }
.card.locked { opacity: 0.35; }
.card-icon {
  width: 48px; height: 48px;
  margin: 0 auto var(--space-2);
  display: flex; align-items: center; justify-content: center;
  border-radius: var(--radius-full);
  background: var(--color-surface-03);
}
.card.locked .card-icon { color: var(--color-text-tertiary); }
.card:not(.locked) .card-icon { color: var(--color-accent); }
.name { font-weight: var(--weight-semibold); margin-bottom: var(--space-1); }
.desc { font-size: var(--text-sm); color: var(--color-text-secondary); margin-bottom: var(--space-1); }
.time { font-size: var(--text-2xs); color: var(--color-accent); }
.empty { color: var(--color-text-tertiary); }
</style>
