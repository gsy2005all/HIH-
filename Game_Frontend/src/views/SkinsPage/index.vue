<template>
  <div class="page">
    <BackButton to="/game-hall" text="返回大厅" />
    <h2>皮肤商店</h2>
    <div class="grid">
      <div v-for="s in skins" :key="s.id" class="card" :class="{ locked: s.locked }">
        <div class="preview">
          <el-icon :size="36"><component :is="getSkinIcon(s.preview)" /></el-icon>
        </div>
        <div class="name">{{ s.name }}</div>
        <div class="price" v-if="s.locked">
          <el-icon :size="12"><Lock /></el-icon>
          <span>{{ s.price }} 积分解锁</span>
        </div>
        <div class="price unlocked" v-else>
          <el-icon :size="12"><Check /></el-icon>
          <span>已拥有</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Lock, Check } from '@element-plus/icons-vue'
import { getSkinIcon } from '@/utils/iconMap'
import { getSkins } from '@/api'
import type { Skin } from '@/api'
import BackButton from '@/components/BackButton.vue'

const skins = ref<Skin[]>([])

onMounted(async () => {
  try {
    skins.value = await getSkins()
  } catch { skins.value = [] }
})
</script>

<style scoped>
.page { position: relative; padding: var(--space-10); color: var(--color-text-primary); text-align: center; }
h2 { margin-bottom: var(--space-6); font-size: var(--text-3xl); font-weight: var(--weight-semibold); }
.grid { display: flex; flex-wrap: wrap; gap: var(--space-4); justify-content: center; margin-bottom: var(--space-8); }
.card {
  width: 160px; padding: var(--space-4);
  background: var(--color-surface-02); border-radius: var(--radius-lg);
  border: 1px solid var(--color-border-subtle);
  transition: all var(--transition-base);
}
.card:hover { background: var(--color-surface-03); }
.card.locked { opacity: 0.5; }
.preview {
  width: 60px; height: 60px;
  margin: 0 auto var(--space-2);
  display: flex; align-items: center; justify-content: center;
  border-radius: var(--radius-md);
  background: var(--color-surface-03);
  color: var(--color-accent);
}
.card.locked .preview { color: var(--color-text-tertiary); }
.name { font-weight: var(--weight-semibold); margin-bottom: var(--space-1); }
.price { font-size: var(--text-sm); color: var(--color-text-secondary); display: flex; align-items: center; gap: var(--space-1); justify-content: center; }
.price.unlocked { color: var(--color-success); }
</style>
