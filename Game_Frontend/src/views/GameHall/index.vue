<template>
  <div class="hall-page">
    <header class="hall-header">
      <span class="mode-tag">{{ modeText }}</span>
      <div class="top-nav">
        <button class="top-btn" @click="$router.push('/achievements')">成就</button>
        <button class="top-btn" @click="$router.push('/points')">积分</button>
        <button class="top-btn" @click="$router.push('/leaderboard')">排行榜</button>
      </div>
      <div class="header-right">
        <span class="user-avatar">{{ user.avatar || user.username.charAt(0) }}</span>
        <span class="user-name">{{ user.username }}</span>
        <el-button type="danger" text @click="handleLogout">退出</el-button>
      </div>
    </header>

    <div class="hall-body">
      <aside class="hall-sidebar">
        <FriendPanel />
      </aside>

      <main class="hall-main">
        <div class="center-area">
          <!-- 主入口: 创建房间(我是房主, 开一局) -->
          <button class="start-btn" @click="handleCreateRoom">
            <span class="start-btn-label">创建房间</span>
          </button>
          <div class="right-actions">
            <button class="action-btn" @click="$router.push('/skins')">
              皮肤
            </button>
            <button class="action-btn" @click="$router.push('/quests')">
              任务
            </button>
          </div>
        </div>

        <!-- 次要入口: 用房号加入他人房间 -->
        <div class="room-entry">
          <button class="room-btn join" @click="showJoinModal = true">
            <el-icon :size="20"><Key /></el-icon>
            <span>加入房间</span>
          </button>
        </div>
      </main>
    </div>

    <footer class="hall-footer">
      <el-button>历史复盘</el-button>
    </footer>

    <!-- 加入房间弹窗 -->
    <el-dialog v-model="showJoinModal" title="加入房间" width="360px">
      <el-input v-model="joinCode" placeholder="请输入 6 位房间号" maxlength="6" @keyup.enter="handleJoinRoom" />
      <template #footer>
        <el-button @click="showJoinModal = false">取消</el-button>
        <el-button type="primary" :loading="joining" @click="handleJoinRoom">加入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Plus, Key } from '@element-plus/icons-vue'
import { useUserStore } from '@/store/user'
import { useRoomStore } from '@/store/room'
import FriendPanel from '@/components/FriendPanel.vue'
import dayjs from 'dayjs'

const router = useRouter()
const user = useUserStore()
const room = useRoomStore()

const showJoinModal = ref(false)
const joinCode = ref('')
const joining = ref(false)

const modeText = computed(() => {
  const d = dayjs().day()
  if (d === 1) return '本周模式：周一单人'
  if (d === 2 || d === 3) return '本周模式：周二周三双人'
  return '本周模式：休赛期'
})

async function handleCreateRoom() {
  try {
    await room.createRoom()
    ElMessage.success(`房间已创建，房号 ${room.roomCode}`)
    router.push('/matchmaking')
  } catch (e: any) {
    ElMessage.error(e?.message || '创建房间失败')
  }
}

async function handleJoinRoom() {
  const code = joinCode.value.trim()
  if (!code) {
    ElMessage.warning('请输入房间号')
    return
  }
  joining.value = true
  try {
    await room.joinRoom(code)
    ElMessage.success(`已加入房间 ${code}`)
    showJoinModal.value = false
    joinCode.value = ''
    router.push('/matchmaking')
  } catch (e: any) {
    ElMessage.error(e?.message || '加入房间失败')
  } finally {
    joining.value = false
  }
}

function handleLogout() {
  user.logout()
  router.push('/login')
}
</script>

<style scoped>
.hall-page { display: flex; flex-direction: column; height: 100%; color: var(--color-text-primary); }

.hall-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--space-2) var(--space-5);
  background: var(--color-surface-02);
  border-bottom: 1px solid var(--color-border-subtle);
  height: var(--header-height);
}
.mode-tag { font-size: var(--text-md); color: var(--color-accent); }
.top-nav { display: flex; gap: var(--space-1); }
.top-btn {
  padding: var(--space-1) var(--space-4);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-md);
  background: var(--color-surface-01);
  color: var(--color-text-secondary);
  cursor: pointer;
  font-size: var(--text-base);
  transition: all var(--transition-fast);
}
.top-btn:hover {
  background: var(--color-surface-hover);
  border-color: var(--color-accent);
  color: var(--color-text-primary);
}
.header-right { display: flex; align-items: center; gap: var(--space-3); }
.user-avatar {
  width: 32px; height: 32px;
  border-radius: var(--radius-full);
  background: var(--color-accent);
  color: var(--color-bg-base);
  display: flex; align-items: center; justify-content: center;
  font-size: var(--text-md);
  font-weight: var(--weight-bold);
  flex-shrink: 0;
}
.user-name { color: var(--color-text-primary); }

.hall-body { display: flex; flex: 1; overflow: hidden; }

.hall-sidebar {
  width: var(--sidebar-width);
  padding: var(--space-3);
  background: var(--color-surface-01);
  border-right: 1px solid var(--color-border-subtle);
  overflow-y: auto;
}

.hall-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--space-8);
}

/* 房间入口按钮 */
.room-entry {
  display: flex;
  gap: var(--space-4);
}
.room-btn {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-3) var(--space-6);
  border-radius: var(--radius-lg);
  border: 1px solid var(--color-border-default);
  background: var(--color-surface-02);
  color: var(--color-text-primary);
  font-size: var(--text-md);
  cursor: pointer;
  transition: all var(--transition-fast);
}
.room-btn:hover {
  border-color: var(--color-accent);
  color: var(--color-accent);
  background: var(--color-accent-muted);
  transform: translateY(-2px);
}
.center-area {
  display: flex;
  align-items: center;
  gap: var(--space-10);
}
.start-btn {
  width: 200px; height: 200px;
  border-radius: var(--radius-full);
  border: 2px solid var(--color-accent);
  background: var(--color-accent-muted);
  color: var(--color-accent);
  cursor: pointer;
  transition: transform var(--transition-base), box-shadow var(--transition-base);
}
.start-btn-label {
  font-size: var(--text-4xl);
  font-weight: var(--weight-bold);
}
.start-btn:hover {
  transform: scale(1.05);
  box-shadow: var(--shadow-glow);
}

.right-actions {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}
.action-btn {
  width: 80px; height: 80px;
  border-radius: var(--radius-lg);
  border: 1px solid var(--color-border-default);
  background: var(--color-surface-02);
  color: var(--color-text-secondary);
  font-size: var(--text-md);
  cursor: pointer;
  transition: all var(--transition-fast);
}
.action-btn:hover {
  border-color: var(--color-accent);
  color: var(--color-accent);
  background: var(--color-accent-muted);
}

.hall-footer {
  display: flex;
  gap: var(--space-4);
  justify-content: center;
  padding: var(--space-3);
  background: var(--color-surface-01);
  border-top: 1px solid var(--color-border-subtle);
}

@media (max-width: 767px) {
  .hall-header {
    padding: var(--space-1) var(--space-3);
  }
  .mode-tag { display: none; }
  .top-btn { padding: var(--space-1) var(--space-2); font-size: var(--text-sm); }
  .user-name { display: none; }
  .hall-sidebar { display: none; }
  .center-area {
    flex-direction: column;
    gap: var(--space-5);
  }
  .start-btn { width: 150px; height: 150px; }
  .start-btn-label { font-size: var(--text-3xl); }
  .right-actions { flex-direction: row; }
}
</style>
