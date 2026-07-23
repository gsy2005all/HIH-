<template>
  <div class="battle-page">
    <BackButton to="" text="放弃对战" @click="handleLeave" />
    <ResourceBar />

    <div class="battle-main">
      <!-- 左侧：两名队友 -->
      <aside class="player-side">
        <PlayerInfo
          v-if="room.players[0]"
          :dept="room.player1Dept || room.depts[0]"
          :stamina="game.player1Stamina"
        />
        <div class="current-player" v-if="activePlayer === 0">
          <el-icon :size="14"><DArrowLeft /></el-icon>
          <span>当前行动</span>
        </div>
        <PlayerInfo
          v-if="room.players[1]"
          :dept="room.player2Dept || room.depts[1]"
          :stamina="game.player2Stamina"
        />
        <div class="current-player" v-if="activePlayer === 1 && room.players[1]">
          <el-icon :size="14"><DArrowLeft /></el-icon>
          <span>当前行动</span>
        </div>
      </aside>

      <!-- 中间：对战舞台 -->
      <section class="battle-stage">
        <div class="stage-bg">
          <div class="turn-info">回合 {{ turnNumber }}</div>
          <div class="entity-row">
            <EmployerCard />
            <div class="vs-divider">VS</div>
            <BullyCard />
          </div>
          <div v-if="lastAction" class="last-action">{{ lastAction }}</div>
          <div v-if="game.employerLastAction" class="employer-action-info">
            {{ game.employerLastAction }}
          </div>
          <div v-if="game.isGameOver" class="game-over-overlay">
            <div class="game-over-icon">
              <el-icon :size="48"><component :is="game.isVictory ? Present : CircleCloseFilled" /></el-icon>
            </div>
            <div class="game-over-text">{{ game.isVictory ? '击败霸凌者！雇主安全了' : '双方体力归零，保护失败...' }}</div>
            <el-button type="primary" size="large" @click="goResult">查看结算</el-button>
          </div>
        </div>
      </section>
    </div>

    <!-- 底部手牌操作区 -->
    <footer class="battle-footer">
      <div class="footer-row">
        <div class="draw-pile" @click="drawCards">
          <el-icon :size="20"><Box /></el-icon>
          <span class="pile-count">{{ game.deck.length }}</span>
          <span class="pile-label">牌库</span>
        </div>

        <div class="hand-cards">
          <CardItem
            v-for="card in game.hand"
            :key="card.id"
            :name="card.name"
            :dept="card.dept"
            :cost="card.cost"
            :type="card.type"
            :description="card.description"
            :damage="card.damage || 0"
            :shield="card.shield || 0"
            :disabled="card.cost > game.currentTurnFunds || game.isGameOver"
            @play="playCard(card)"
          />
          <div v-if="game.hand.length === 0" class="hand-empty">手牌已用完，点击牌库抽牌</div>
        </div>

        <div class="discard-pile">
          <el-icon :size="20"><Delete /></el-icon>
          <span class="pile-count">{{ game.discardPile.length }}</span>
          <span class="pile-label">弃牌</span>
        </div>
      </div>

      <div class="funds-row">
        <span class="funds-text">
          <el-icon :size="14"><Coin /></el-icon>
          <span>资金: {{ game.currentTurnFunds }}/{{ game.turnFunds }}</span>
        </span>
        <el-button type="primary" :disabled="game.isGameOver" @click="endTurn">结束回合</el-button>
        <el-button :disabled="game.isGameOver" @click="switchPlayer">切换玩家 (P{{ activePlayer + 1 }})</el-button>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import { DArrowLeft, Present, CircleCloseFilled, Box, Delete, Coin } from '@element-plus/icons-vue'
import { useGameStore } from '@/store/game'
import { useRoomStore } from '@/store/room'
import { calcShieldDeflect } from '@/utils/gameCalc'
import { randomTarget } from '@/utils/randomTool'
import { getAllCards } from '@/api'
import BackButton from '@/components/BackButton.vue'
import ResourceBar from '@/components/ResourceBar.vue'
import PlayerInfo from '@/components/PlayerInfo.vue'
import CardItem from '@/components/CardItem.vue'
import EmployerCard from '@/components/EmployerCard.vue'
import BullyCard from '@/components/BullyCard.vue'

const router = useRouter()
const game = useGameStore()
const room = useRoomStore()

const activePlayer = ref(0)
const turnNumber = ref(1)
const lastAction = ref('')

function switchPlayer() {
  if (!room.players[1]) return
  activePlayer.value = activePlayer.value === 0 ? 1 : 0
  lastAction.value = `轮到 P${activePlayer.value + 1} 行动`
}

function drawCards() {
  if (game.deck.length === 0) {
    lastAction.value = '牌库已空！'
    return
  }
  let drawn = 0
  while (game.hand.length < 5 && game.deck.length > 0) {
    const card = game.deck.pop()!
    game.hand.push(card)
    drawn++
  }
  lastAction.value = `从牌库抽取了 ${drawn} 张牌`
}

function playCard(card: any) {
  if (game.isGameOver) return
  if (card.cost > game.currentTurnFunds) {
    lastAction.value = `资金不足！需要 ${card.cost} 费，当前剩余 ${game.currentTurnFunds}`
    return
  }

  game.spendFunds(card.cost)

  if (card.damage > 0) {
    const isCombo = game.comboActive
    game.damageBully(card.damage, isCombo)
    lastAction.value = `P${activePlayer.value + 1} 打出「${card.name}」`
    setTimeout(() => {
      const dmg = isCombo ? card.damage * 2 : card.damage
      lastAction.value = `造成 ${dmg} 点伤害，霸凌者剩余 HP: ${game.bullyHP}/${game.maxBullyHP}`
    }, 300)
  }
  if (card.shield > 0) {
    game.shield += card.shield
    lastAction.value = `P${activePlayer.value + 1} 打出「${card.name}」，+${card.shield} 护盾`
  }
  if (card.damage === 0 && card.shield === 0) {
    lastAction.value = `P${activePlayer.value + 1} 打出了「${card.name}」`
  }

  const idx = game.hand.findIndex((c: any) => c.id === card.id)
  if (idx !== -1) {
    game.hand.splice(idx, 1)
    game.discardPile.push(card)
  }

  if (game.isGameOver && game.isVictory) {
    lastAction.value = '霸凌者被击败！雇主安全了！'
  }
}

function endTurn() {
  if (game.isGameOver) return

  lastAction.value = `${game.bullyName} 正在行动...`

  setTimeout(() => {
    const actionMsg = game.applyEmployerTrait()

    setTimeout(() => {
      const target = randomTarget()
      const baseDamage = game.bullyMinDamage + Math.floor(Math.random() * (game.bullyMaxDamage - game.bullyMinDamage + 1))
      const result = calcShieldDeflect(baseDamage, game.shield)
      game.shield = result.remainingShield
      game.bullyTarget = target

      game.damagePlayer(target === 'player1' ? 0 : 1, result.actualDamage)
      lastAction.value = `${game.bullyName} 攻击 P${target === 'player1' ? '1' : '2'}！造成 ${result.actualDamage} 点伤害（护盾抵消 ${baseDamage - result.actualDamage}）`

      if (actionMsg) {
        setTimeout(() => {
          lastAction.value = actionMsg
        }, 400)
      }

      turnNumber.value++
      game.startTurn()
      drawCards()
      activePlayer.value = 0

      if (game.isGameOver) {
        if (game.isVictory) {
          lastAction.value = '击败霸凌者！雇主安全了！'
        } else {
          lastAction.value = '双方体力归零，保护失败...'
        }
      }
    }, 400)
  }, 600)
}

async function handleLeave() {
  try {
    await ElMessageBox.confirm('确定要放弃当前对战吗？进度将不会保存。', '离开对战', {
      confirmButtonText: '确定离开',
      cancelButtonText: '继续对战',
      type: 'warning',
    })
    router.push('/game-hall')
  } catch {
    // user cancelled
  }
}

function goResult() {
  router.push('/result')
}

onMounted(async () => {
  game.resetGame()
  await game.loadGameConfig()
  game.startTurn()
  turnNumber.value = 1
  activePlayer.value = 0
  lastAction.value = ''

  let allCards: any[] = []
  try {
    allCards = await getAllCards()
  } catch {
    allCards = [
      { id: 'c1', name: '推销话术', dept: '销售部', cost: 1, type: 'attack', damage: 8, shield: 0, description: '基础推销' },
      { id: 'c2', name: '价格谈判', dept: '销售部', cost: 2, type: 'attack', damage: 15, shield: 0, description: '强力谈判' },
      { id: 'c3', name: '合同防守', dept: '采购部', cost: 1, type: 'defend', damage: 0, shield: 5, description: '获得护盾' },
      { id: 'c4', name: '需求分析', dept: '销售部', cost: 2, type: 'attack', damage: 12, shield: 0, description: '分析需求' },
      { id: 'c5', name: '客户拜访', dept: '销售部', cost: 0, type: 'attack', damage: 5, shield: 0, description: '免费拜访' },
      { id: 'c6', name: '供应链优化', dept: '采购部', cost: 3, type: 'defend', damage: 0, shield: 8, description: '优化供应链' },
      { id: 'c7', name: '砍价技巧', dept: '采购部', cost: 1, type: 'attack', damage: 7, shield: 0, description: '砍价' },
      { id: 'c8', name: '最终报价', dept: '销售部', cost: 3, type: 'attack', damage: 20, shield: 0, description: '强力一击' },
      { id: 'c9', name: '客户关系', dept: '销售部', cost: 2, type: 'attack', damage: 10, shield: 2, description: '关系维护' },
      { id: 'c10', name: '市场调研', dept: '采购部', cost: 1, type: 'draw', damage: 0, shield: 0, description: '抽2张牌' },
    ]
  }

  const shuffled = [...allCards].sort(() => Math.random() - 0.5)
  game.hand = shuffled.slice(0, 5)
  game.deck = shuffled.slice(5)
})
</script>

<style scoped>
.battle-page { position: relative; display: flex; flex-direction: column; height: 100%; }

.battle-main {
  flex: 1;
  display: flex;
  overflow: hidden;
}

/* 左侧队友 */
.player-side {
  width: 200px;
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  padding: var(--space-4);
  background: var(--color-surface-01);
  border-right: 1px solid var(--color-border-subtle);
}
.current-player {
  text-align: center;
  color: var(--color-accent);
  font-size: var(--text-base);
  font-weight: var(--weight-bold);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-1);
  animation: pulse 1.5s infinite;
}

/* 中间舞台 */
.battle-stage {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-bg-base);
  position: relative;
}
.stage-bg {
  text-align: center;
  color: var(--color-text-disabled);
  font-size: var(--text-3xl);
  width: 100%;
}
.turn-info {
  font-size: var(--text-3xl);
  color: var(--color-text-secondary);
  margin-bottom: var(--space-3);
}
.entity-row {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-6);
}
.vs-divider {
  font-size: var(--text-4xl);
  font-weight: var(--weight-bold);
  color: var(--color-text-tertiary);
  letter-spacing: 4px;
}
.last-action {
  font-size: var(--text-lg);
  color: var(--color-text-primary);
  background: var(--color-surface-02);
  padding: var(--space-2) var(--space-5);
  border-radius: var(--radius-md);
  min-height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-top: var(--space-3);
}
.employer-action-info {
  font-size: var(--text-md);
  color: var(--color-accent);
  margin-top: var(--space-2);
}
.game-over-overlay {
  position: absolute;
  inset: 0;
  background: rgba(0,0,0,0.85);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--space-5);
  z-index: 10;
}
.game-over-icon { color: var(--color-accent); }
.game-over-text {
  font-size: var(--text-4xl);
  color: var(--color-accent);
  font-weight: var(--weight-bold);
}

/* 底部手牌区 */
.battle-footer {
  background: var(--color-surface-01);
  border-top: 1px solid var(--color-border-subtle);
  padding: var(--space-3) var(--space-5);
}
.footer-row { display: flex; align-items: center; gap: var(--space-4); }

.draw-pile, .discard-pile {
  width: 80px; height: 100px;
  border: 2px dashed var(--color-border-default);
  border-radius: var(--radius-md);
  display: flex; flex-direction: column; align-items: center; justify-content: center;
  cursor: pointer; color: var(--color-text-tertiary); font-size: var(--text-base);
  transition: all var(--transition-fast);
}
.draw-pile:hover {
  border-color: var(--color-accent);
  color: var(--color-text-primary);
}
.pile-count { font-size: var(--text-2xl); font-weight: var(--weight-bold); color: var(--color-text-primary); }
.pile-label { font-size: var(--text-2xs); color: var(--color-text-tertiary); }

.hand-cards {
  flex: 1; display: flex; gap: var(--space-2); justify-content: center; align-items: center;
}
.hand-empty {
  color: var(--color-text-tertiary);
  font-size: var(--text-md);
  padding: var(--space-5);
}

.funds-row {
  display: flex; align-items: center; justify-content: center;
  gap: var(--space-4); margin-top: var(--space-3);
}
.funds-text {
  color: var(--color-accent);
  font-size: var(--text-md);
  font-weight: var(--weight-bold);
  display: flex; align-items: center; gap: var(--space-1);
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}

@media (max-width: 767px) {
  .player-side { width: 100px; padding: var(--space-2); gap: var(--space-2); }
  .entity-row { flex-direction: column; gap: var(--space-3); }
  .vs-divider { transform: rotate(90deg); }
  .hand-cards { gap: var(--space-1); }
  .draw-pile, .discard-pile { width: 60px; height: 80px; }
  .footer-row { gap: var(--space-2); }
  .funds-row { gap: var(--space-2); }
}
</style>
