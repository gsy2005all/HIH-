<template>
  <div class="result-page">
    <BackButton to="/game-hall" text="返回大厅" />
    <div class="result-header">
      <el-icon :size="48" :color="game.isVictory ? 'var(--color-accent)' : 'var(--color-text-tertiary)'">
        <component :is="game.isVictory ? Present : CircleCloseFilled" />
      </el-icon>
      <h1 :class="game.isVictory ? 'win' : 'lose'">
        {{ game.isVictory ? '击败霸凌者！雇主安全了' : '保护失败' }}
      </h1>
    </div>
    <div class="stats-panel">
      <p>对局回合：{{ rounds }}</p>
      <p>造成总伤害：{{ game.totalDamageDealt }}</p>
      <p>霸凌者剩余 HP：{{ game.bullyHP }}/{{ game.maxBullyHP }}</p>
      <p>剩余资金：{{ game.teamFunds }}</p>
      <p>P1体力：{{ game.player1Stamina }} | P2体力：{{ game.player2Stamina }}</p>
      <p v-if="game.isVictory" class="points-reward">获得酬劳：+{{ game.pointsEarned }} 积分</p>
    </div>
    <div class="btn-group">
      <el-button @click="replay">复盘回放</el-button>
      <el-button type="primary" @click="$router.push('/game-hall')">返回大厅</el-button>
      <el-button @click="$router.push('/matchmaking')">重新组队</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Present, CircleCloseFilled } from '@element-plus/icons-vue'
import { useGameStore } from '@/store/game'
import { useUserStore } from '@/store/user'
import BackButton from '@/components/BackButton.vue'

const game = useGameStore()
const user = useUserStore()
const rounds = ref(0)

onMounted(async () => {
  if (game.pointsEarned === 0) {
    const pts = await game.submitResult(rounds.value)
    if (pts > 0) {
      await user.addPoints(pts)
      game.pointsEarned = 0
    }
  }
})

function replay() {
  // TODO: 读取 IndexedDB 缓存渲染回放
}
</script>

<style scoped>
.result-page { position: relative; text-align: center; padding: var(--space-16) var(--space-10); color: var(--color-text-primary); }
.result-header { margin-bottom: var(--space-6); }
h1 { font-size: var(--text-4xl); margin: var(--space-3) 0; font-weight: var(--weight-bold); }
h1.win { color: var(--color-accent); }
h1.lose { color: var(--color-text-tertiary); }
.stats-panel {
  background: var(--color-surface-02);
  border: 1px solid var(--color-border-subtle);
  padding: var(--space-6) var(--space-8);
  border-radius: var(--radius-lg);
  margin-bottom: var(--space-8);
  display: inline-block;
  text-align: left;
}
.stats-panel p { margin: var(--space-2) 0; }
.points-reward { color: var(--color-accent); font-weight: var(--weight-bold); font-size: var(--text-xl); }
.btn-group { display: flex; gap: var(--space-4); justify-content: center; flex-wrap: wrap; }
</style>
