<template>
  <div>
    <!-- 部门选择遮罩层（独立于页面，不受 dim 影响） -->
    <Teleport to="body">
    <div v-if="showDeptModal" class="dept-modal-overlay" @click.self="">
      <div class="dept-modal">
        <h2 class="dept-modal-title">选择你的部门</h2>
        <p class="dept-modal-sub">选择后将决定你在本局游戏中的卡牌池</p>
        <div class="dept-cards">
          <div
            v-for="dept in room.depts"
            :key="dept"
            class="dept-card"
            :class="{ selected: pendingDept === dept }"
            :style="pendingDept === dept ? { borderColor: getDeptColor(dept), boxShadow: `0 0 20px ${getDeptColor(dept)}66` } : {}"
            @click="pendingDept = dept"
          >
            <div class="dept-card-icon" :style="{ background: getDeptColor(dept) }">
              {{ dept.charAt(0) }}
            </div>
            <div class="dept-card-name">{{ dept }}</div>
            <div class="dept-card-desc">{{ getDeptDesc(dept) }}</div>
            <div v-if="pendingDept === dept" class="dept-card-check">
              <el-icon :size="20"><Check /></el-icon>
            </div>
          </div>
        </div>
        <button class="dept-confirm-btn" :disabled="!pendingDept" @click="confirmDept">
          确定
        </button>
      </div>
    </div>
  </Teleport>

  <div class="match-page" :class="{ dimmed: showDeptModal }">
    <BackButton to="/game-hall" text="返回大厅" />

    <div class="left-panel">
      <!-- 收到的房间邀请(通知) -->
      <div v-if="room.receivedInvites.length" class="invite-notices">
        <div class="notice-title">房间邀请 ({{ room.receivedInvites.length }})</div>
        <div v-for="inv in room.receivedInvites" :key="inv.inviteId" class="notice-card">
          <div class="notice-info">
            <span class="notice-from">{{ inv.fromUsername }}</span>
            <span class="notice-desc">邀请你加入房间</span>
          </div>
          <div class="notice-actions">
            <button class="notice-accept" :disabled="inv.processing" @click="acceptInvite(inv)">接受</button>
            <button class="notice-reject" :disabled="inv.processing" @click="rejectInvite(inv)">拒绝</button>
          </div>
        </div>
      </div>

      <h3>在线好友</h3>
      <div class="friend-list">
        <div v-for="f in displayFriends" :key="f.id" class="friend-card">
          <div class="avatar">{{ f.username.charAt(0).toUpperCase() }}</div>
          <span class="fname">{{ f.username }}</span>
          <span class="friend-dept-tag">{{ f.dept }}</span>
          <button
            class="invite-btn"
            :disabled="room.players.length >= 2 || f.invited"
            @click="inviteFriend(f)"
          >
            <el-icon :size="14"><Plus /></el-icon>
          </button>
        </div>
      </div>
      <div v-if="displayFriends.length === 0" class="empty-tip">暂无好友</div>
    </div>

    <div class="right-panel">
      <h3>队伍房间 <span v-if="room.roomCode" class="room-code-tag">房号 {{ room.roomCode }}</span></h3>
      <div class="room-slots">
        <div v-for="i in 2" :key="i" class="slot" :class="{ filled: room.players[i-1], empty: !room.players[i-1] }">
          <template v-if="room.players[i-1]">
            <div class="avatar">{{ room.players[i-1].username.charAt(0).toUpperCase() }}</div>
            <span class="nickname">{{ room.players[i-1].username }}</span>
            <span
              v-if="getSlotDept(i - 1)"
              class="dept-badge"
              :class="{ clickable: isSelfSlot(i - 1) && !isSlotReady(i - 1) }"
              :style="{ background: getDeptColor(getSlotDept(i - 1)) }"
              @click="isSelfSlot(i - 1) && !isSlotReady(i - 1) && openDeptModal()"
            >
              {{ getSlotDept(i - 1) }}
            </span>
            <span v-else-if="isSelfSlot(i - 1)" class="dept-pending clickable" @click="openDeptModal">
              选择部门
            </span>
            <span v-else class="dept-pending">未选择</span>
            <span v-if="i === 1 ? room.player1Ready : room.player2Ready" class="ready-badge">已准备</span>
          </template>
          <template v-else>
            <div class="avatar empty-slot">
              <el-icon :size="18"><QuestionFilled /></el-icon>
            </div>
            <span class="nickname">等待加入...</span>
          </template>
        </div>
      </div>

      <button
        class="ready-btn"
        :class="{
          disabled: !room.canStart,
          active: room.canStart && !myReady,
          readied: myReady
        }"
        :disabled="!room.canStart"
        @click="toggleReady"
      >
        {{ myReady ? '已准备' : '准备' }}
      </button>

      <p v-if="room.bothReady" class="battle-hint">双方已准备，进入游戏中...</p>
      <div v-if="!room.roomId" class="no-room-hint">尚未进入房间，请先在大厅创建或加入房间</div>
    </div>
  </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Plus, QuestionFilled, Check } from '@element-plus/icons-vue'
import { useRoomStore } from '@/store/room'
import { useUserStore } from '@/store/user'
import { getFriends } from '@/api'
import type { Friend } from '@/api'
import BackButton from '@/components/BackButton.vue'

const router = useRouter()
const room = useRoomStore()
const user = useUserStore()

interface DisplayFriend extends Friend {
  invited: boolean
}

const simFriends = ref<DisplayFriend[]>([])
const myReady = ref(false)
const showDeptModal = ref(false)
const pendingDept = ref('')
let pollTimer: ReturnType<typeof setInterval> | null = null

const displayFriends = computed(() => simFriends.value)
const myDept = computed(() => room.player1Dept)

function isSelfSlot(index: number): boolean {
  // 自己 = 当前登录用户
  return room.players[index]?.username === user.username
}

function getSlotDept(index: number): string {
  if (index === 0) return room.player1Dept
  return room.player2Dept
}

function isSlotReady(index: number): boolean {
  if (index === 0) return room.player1Ready
  return room.player2Ready
}

function getDeptColor(dept: string): string {
  const colors: Record<string, string> = {
    '销售部': '#7da38a',
    '采购部': '#c8963e',
  }
  return colors[dept] || '#c4a962'
}

function getDeptDesc(dept: string): string {
  const descs: Record<string, string> = {
    '销售部': '擅长攻击型卡牌，直击霸凌者要害',
    '采购部': '擅长防御型卡牌，为团队提供护盾',
  }
  return descs[dept] || ''
}

async function refreshFriends() {
  try {
    const list = await getFriends()
    simFriends.value = list.map(f => ({ ...f, invited: false }))
  } catch { /* 忽略 */ }
}

onMounted(async () => {
  await refreshFriends()
  // 加载收到的房间邀请(通知)
  await room.loadReceivedInvites().catch(() => {})
  // 同步房间详情(如果从大厅创建/加入了房间)
  if (room.roomId) {
    await room.refreshRoom().catch(() => {})
    // 若已在房间且已选部门且已准备, 同步本地 myReady
    if (isSelfSlot(0)) myReady.value = room.player1Ready
    else if (isSelfSlot(1)) myReady.value = room.player2Ready
    // 轮询房间状态 + 收到的邀请(检测对方加入/准备 + 新邀请)
    pollTimer = setInterval(async () => {
      await room.refreshRoom().catch(() => {})
      await room.loadReceivedInvites().catch(() => {})
      // 双方都准备 -> 进入战斗
      if (room.bothReady) {
        stopPolling()
        ElMessage.success('双方已准备，进入战斗！')
        setTimeout(() => router.push('/battle'), 800)
      }
    }, 2000)
  } else {
    // 没有房间: 本地展示自己(兼容直接进 matchmaking 的情况); 仍轮询收到的邀请
    room.syncPlayers([{ id: 'self', username: user.username }])
    pollTimer = setInterval(async () => {
      await room.loadReceivedInvites().catch(() => {})
    }, 3000)
  }
})

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

onUnmounted(() => {
  stopPolling()
})

function openDeptModal() {
  if (myReady.value) return
  pendingDept.value = myDept.value || ''
  showDeptModal.value = true
}

async function confirmDept() {
  if (!pendingDept.value) return
  showDeptModal.value = false
  if (room.roomId) {
    // 真实后端: 选部门
    try {
      await room.selectDept(pendingDept.value)
    } catch (e: any) {
      ElMessage.error(e?.message || '选部门失败')
    }
  } else {
    // 本地兼容
    room.selectDeptLocal(0, pendingDept.value)
    const otherDept = room.depts.find(d => d !== pendingDept.value) || room.depts[1]
    room.selectDeptLocal(1, otherDept)
  }
}

async function inviteFriend(f: DisplayFriend) {
  // 用对端用户 id(userId), 不是 friendship 记录 id
  const friendId = f.userId
  if (!friendId) {
    ElMessage.error('无法获取好友用户 ID')
    return
  }
  f.invited = true
  try {
    // 真实后端: 发送房间邀请(邀请绑定当前房间, 对方接受后加入)
    await room.sendInvite(friendId)
    ElMessage.success(`已邀请 ${f.username}，等待对方在匹配页接受`)
  } catch (e: any) {
    f.invited = false
    ElMessage.error(e?.message || '邀请失败')
  }
}

// 接受收到的房间邀请 -> 加入对方房间。
async function acceptInvite(inv: any) {
  inv.processing = true
  try {
    await room.acceptReceivedInvite(inv.inviteId)
    ElMessage.success(`已接受 ${inv.fromUsername} 的邀请`)
    // 接受后房间已同步(room.roomId 已设置), 启动房间轮询
    if (room.roomId) {
      stopPolling()
      pollTimer = setInterval(async () => {
        await room.refreshRoom().catch(() => {})
        await room.loadReceivedInvites().catch(() => {})
        if (room.bothReady) {
          stopPolling()
          ElMessage.success('双方已准备，进入战斗！')
          setTimeout(() => router.push('/battle'), 800)
        }
      }, 2000)
    }
  } catch (e: any) {
    ElMessage.error(e?.message || '接受邀请失败')
  } finally {
    inv.processing = false
  }
}

// 拒绝收到的房间邀请。
async function rejectInvite(inv: any) {
  inv.processing = true
  try {
    await room.rejectReceivedInvite(inv.inviteId)
    ElMessage.info(`已拒绝 ${inv.fromUsername} 的邀请`)
  } catch (e: any) {
    ElMessage.error(e?.message || '操作失败')
  } finally {
    inv.processing = false
  }
}

async function toggleReady() {
  if (!room.canStart) return
  if (room.roomId) {
    // 真实后端: 切换准备
    try {
      await room.toggleReady()
      // refreshRoom 已在 store 内调用, 同步 myReady
      myReady.value = isSelfSlot(0) ? room.player1Ready : room.player2Ready
    } catch (e: any) {
      ElMessage.error(e?.message || '操作失败')
    }
  } else {
    // 本地兼容(无房间时)
    myReady.value = !myReady.value
    if (myReady.value) {
      room.toggleReadyLocal(0)
    } else {
      room.resetReady()
    }
  }
}
</script>

<style scoped>
.match-page {
  position: relative;
  display: flex;
  gap: var(--space-8);
  padding: var(--space-10);
  height: calc(100% - 80px);
  max-width: var(--content-max);
  margin: 0 auto;
  color: var(--color-text-primary);
  transition: filter var(--transition-base);
}
.match-page.dimmed {
  filter: brightness(0.35);
  pointer-events: none;
  user-select: none;
}

/* ========== 面板布局 ========== */
.left-panel, .right-panel {
  flex: 1;
  background: var(--color-surface-02);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--radius-xl);
  padding: var(--space-6);
  display: flex;
  flex-direction: column;
}
.left-panel h3, .right-panel h3 {
  margin-bottom: var(--space-5);
  font-size: var(--text-xl);
  color: var(--color-text-secondary);
}
.room-code-tag {
  display: inline-block;
  margin-left: var(--space-2);
  padding: 2px var(--space-2);
  background: var(--color-accent-muted);
  color: var(--color-accent);
  border-radius: var(--radius-sm);
  font-size: var(--text-sm);
}
.no-room-hint {
  margin-top: var(--space-3);
  text-align: center;
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}
.friend-list {
  flex: 1;
  overflow-y: auto;
}

/* 房间邀请通知 */
.invite-notices {
  margin-bottom: var(--space-4);
  padding: var(--space-2);
  background: var(--color-accent-muted);
  border-radius: var(--radius-md);
  border: 1px solid var(--color-accent);
}
.notice-title {
  font-size: var(--text-sm);
  color: var(--color-accent);
  font-weight: var(--weight-semibold);
  margin-bottom: var(--space-2);
}
.notice-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2);
  padding: var(--space-2);
  margin-bottom: var(--space-1);
  background: var(--color-surface-01);
  border-radius: var(--radius-sm);
}
.notice-info { display: flex; flex-direction: column; gap: 2px; }
.notice-from { font-size: var(--text-sm); font-weight: var(--weight-semibold); color: var(--color-text-primary); }
.notice-desc { font-size: var(--text-2xs); color: var(--color-text-secondary); }
.notice-actions { display: flex; gap: var(--space-1); }
.notice-accept {
  padding: 3px var(--space-3);
  border: none;
  border-radius: var(--radius-sm);
  background: var(--color-success);
  color: #fff;
  cursor: pointer;
  font-size: var(--text-2xs);
}
.notice-accept:disabled { opacity: 0.5; cursor: not-allowed; }
.notice-reject {
  padding: 3px var(--space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--color-text-secondary);
  cursor: pointer;
  font-size: var(--text-2xs);
}
.notice-reject:disabled { opacity: 0.5; cursor: not-allowed; }

.friend-card {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3) var(--space-4);
  margin-bottom: var(--space-2);
  background: var(--color-surface-01);
  border-radius: var(--radius-md);
  transition: background var(--transition-fast);
}
.friend-card:hover { background: var(--color-surface-03); }

.avatar {
  width: 44px; height: 44px;
  border-radius: var(--radius-full);
  background: var(--color-accent);
  color: var(--color-bg-base);
  display: flex; align-items: center; justify-content: center;
  font-size: var(--text-xl);
  font-weight: var(--weight-bold);
  flex-shrink: 0;
}
.fname { flex: 1; font-size: var(--text-md); }

.friend-dept-tag {
  font-size: var(--text-2xs);
  color: var(--color-text-tertiary);
  padding: 1px var(--space-2);
  background: var(--color-surface-02);
  border-radius: var(--radius-sm);
}

.invite-btn {
  width: 32px; height: 32px;
  border-radius: var(--radius-full);
  border: 1px solid var(--color-accent);
  background: transparent;
  color: var(--color-accent);
  cursor: pointer;
  display: flex; align-items: center; justify-content: center;
  transition: all var(--transition-fast);
}
.invite-btn:hover:not(:disabled) {
  background: var(--color-accent);
  color: var(--color-bg-base);
}
.invite-btn:disabled {
  border-color: var(--color-text-disabled);
  color: var(--color-text-disabled);
  cursor: not-allowed;
}
.empty-tip {
  color: var(--color-text-tertiary);
  padding: var(--space-5);
  text-align: center;
}

/* ========== 房间槽位 ========== */
.room-slots {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.slot {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-4);
  border-radius: var(--radius-lg);
  transition: all var(--transition-base);
  flex-wrap: wrap;
}
.slot.filled {
  background: var(--color-success-muted);
  border: 1px solid var(--color-success);
}
.slot.empty {
  background: var(--color-surface-01);
  border: 1px dashed var(--color-border-default);
}

.empty-slot {
  background: var(--color-surface-02);
  color: var(--color-text-tertiary);
}
.nickname { flex: 1; font-size: var(--text-md); min-width: 80px; }
.slot.empty .nickname { color: var(--color-text-tertiary); }

.dept-badge {
  padding: 2px var(--space-3);
  border-radius: var(--radius-full);
  color: #fff;
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  white-space: nowrap;
}
.dept-badge.clickable {
  cursor: pointer;
  transition: opacity var(--transition-fast);
}
.dept-badge.clickable:hover {
  opacity: 0.8;
}
.dept-pending {
  color: var(--color-text-tertiary);
  font-size: var(--text-xs);
}
.dept-pending.clickable {
  cursor: pointer;
  color: var(--color-accent);
  text-decoration: underline;
  text-underline-offset: 2px;
}
.dept-pending.clickable:hover {
  color: var(--color-accent-hover);
}

.ready-badge {
  padding: var(--space-1) var(--space-3);
  border-radius: var(--radius-full);
  background: var(--color-success-muted);
  color: var(--color-success);
  font-size: var(--text-base);
  font-weight: var(--weight-semibold);
  flex-shrink: 0;
}

.ready-btn {
  width: 100%;
  padding: var(--space-4);
  border: none;
  border-radius: var(--radius-lg);
  font-size: var(--text-xl);
  font-weight: var(--weight-bold);
  cursor: pointer;
  transition: all var(--transition-base);
  margin-top: var(--space-5);
}
.ready-btn.disabled {
  background: var(--color-surface-02);
  color: var(--color-text-disabled);
  cursor: not-allowed;
}
.ready-btn.active {
  background: var(--color-accent);
  color: var(--color-bg-base);
  box-shadow: var(--shadow-glow);
}
.ready-btn.active:hover {
  background: var(--color-accent-hover);
  transform: translateY(-1px);
}
.ready-btn.readied {
  background: var(--color-success);
  color: #fff;
  cursor: default;
}

.battle-hint {
  margin-top: var(--space-3);
  text-align: center;
  color: var(--color-accent);
  font-size: var(--text-md);
  animation: pulse 1s infinite;
}
@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}

@media (max-width: 767px) {
  .match-page {
    flex-direction: column;
    padding: var(--space-4);
    gap: var(--space-4);
    height: auto;
  }
  .left-panel, .right-panel { flex: none; }
}
</style>

<!-- 模态框样式（非 scoped，因为 Teleport 到 body） -->
<style>
.dept-modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.75);
  backdrop-filter: blur(8px);
}
.dept-modal {
  background: #1a1a24;
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 16px;
  padding: 48px;
  text-align: center;
  max-width: 620px;
  width: 90%;
  animation: deptSlideUp 0.4s ease;
}
.dept-modal-title {
  font-size: 28px;
  color: #f0f0f0;
  margin-bottom: 8px;
  font-weight: 700;
}
.dept-modal-sub {
  font-size: 14px;
  color: #999;
  margin-bottom: 36px;
}
.dept-cards {
  display: flex;
  gap: 24px;
  justify-content: center;
  margin-bottom: 36px;
}
.dept-card {
  flex: 1;
  max-width: 220px;
  padding: 32px 20px;
  border: 2px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  background: #22222e;
  cursor: pointer;
  transition: all 0.25s ease;
  position: relative;
}
.dept-card:hover {
  border-color: rgba(255, 255, 255, 0.35);
  transform: translateY(-6px);
  box-shadow: 0 8px 30px rgba(0, 0, 0, 0.4);
  background: #2a2a38;
}
.dept-card.selected {
  border-width: 3px;
  background: #2a2a3a;
}
.dept-card-icon {
  width: 72px;
  height: 72px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 12px;
  color: #fff;
  font-size: 28px;
  font-weight: 700;
}
.dept-card-name {
  font-size: 20px;
  font-weight: 700;
  color: #f0f0f0;
  margin-bottom: 8px;
}
.dept-card-desc {
  font-size: 12px;
  color: #999;
}
.dept-card-check {
  position: absolute;
  top: 10px;
  right: 10px;
  color: #c4a962;
}
.dept-confirm-btn {
  padding: 12px 56px;
  border: none;
  border-radius: 8px;
  font-size: 18px;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.2s ease;
  background: #c4a962;
  color: #0d0d14;
}
.dept-confirm-btn:hover:not(:disabled) {
  background: #d4b872;
  transform: translateY(-1px);
}
.dept-confirm-btn:disabled {
  background: #333;
  color: #666;
  cursor: not-allowed;
}

@keyframes deptSlideUp {
  from { opacity: 0; transform: translateY(30px); }
  to { opacity: 1; transform: translateY(0); }
}
</style>
