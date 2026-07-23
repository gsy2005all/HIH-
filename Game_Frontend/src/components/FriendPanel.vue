<template>
  <div class="friend-panel">
    <button class="panel-toggle" @click="togglePanel">
      <span>好友列表</span>
      <span class="badge" v-if="userStore.pendingRequests.length">{{ userStore.pendingRequests.length }}</span>
      <component :is="expanded ? CaretTop : CaretBottom" class="toggle-icon" />
    </button>
    <div v-if="expanded" class="panel-body">
      <!-- 添加好友 -->
      <div class="add-section">
        <button class="add-btn" @click="showAdd = !showAdd">
          <el-icon><Plus /></el-icon>
          <span>添加好友</span>
        </button>
        <div v-if="showAdd" class="add-form">
          <input
            v-model="searchKeyword"
            class="search-input"
            placeholder="输入用户名搜索"
            @keyup.enter="doSearch"
          />
          <button class="search-btn" :disabled="!searchKeyword.trim()" @click="doSearch">搜索</button>
          <div v-if="searching" class="search-tip">搜索中...</div>
          <div v-else-if="searchResults.length === 0 && searched" class="search-tip">未找到用户</div>
          <div v-for="u in searchResults" :key="u.id" class="search-row">
            <span class="search-name">{{ u.username }}</span>
            <button class="add-action" :disabled="u.adding" @click="doRequest(u)">
              {{ u.requested ? '已发送' : '加好友' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 待处理好友请求 -->
      <div v-if="userStore.pendingRequests.length" class="pending-section">
        <div class="section-title">好友申请 ({{ userStore.pendingRequests.length }})</div>
        <div v-for="r in userStore.pendingRequests" :key="r.id" class="pending-row">
          <span class="pending-name">{{ r.displayName || r.username }}</span>
          <div class="pending-actions">
            <button class="accept-btn" :disabled="r.processing" @click="doAccept(r)">接受</button>
          </div>
        </div>
      </div>

      <!-- 好友列表 -->
      <div v-if="onlineFriends.length === 0 && offlineFriends.length === 0" class="empty-tip">
        暂无好友
      </div>
      <!-- 在线好友 -->
      <div v-if="onlineFriends.length" class="friend-group">
        <div class="group-label">在线 · {{ onlineFriends.length }}</div>
        <div v-for="f in onlineFriends" :key="f.id" class="friend-row online">
          <span class="dot" />
          <span class="name">{{ f.username }}</span>
          <span class="status-text online">在线</span>
          <span class="dept-tag">{{ f.dept }}</span>
        </div>
      </div>
      <!-- 离线好友 -->
      <div v-if="offlineFriends.length" class="friend-group">
        <div class="group-label">离线 · {{ offlineFriends.length }}</div>
        <div v-for="f in offlineFriends" :key="f.id" class="friend-row offline">
          <span class="dot" />
          <span class="name">{{ f.username }}</span>
          <span class="status-text offline">离线</span>
          <span class="dept-tag">{{ f.dept }}</span>
        </div>
      </div>
    </div>

    <!-- toast -->
    <div v-if="toastMsg" class="toast" :class="toastType">{{ toastMsg }}</div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { CaretTop, CaretBottom, Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/store/user'

const userStore = useUserStore()
const expanded = ref(false)
const showAdd = ref(false)

// 搜索
const searchKeyword = ref('')
const searching = ref(false)
const searched = ref(false)
interface SearchHit { id: number; username: string; displayName: string; requested?: boolean; adding?: boolean }
const searchResults = ref<SearchHit[]>([])

async function togglePanel() {
  expanded.value = !expanded.value
  if (expanded.value) {
    // 展开时刷新好友列表 + 待处理请求(确保显示最新数据)
    Promise.all([userStore.loadFriends(), userStore.loadPendingRequests()]).catch(() => {})
  }
}

async function doSearch() {
  const kw = searchKeyword.value.trim()
  if (!kw) return
  searching.value = true
  searched.value = false
  try {
    const list = await userStore.searchUsers(kw)
    searchResults.value = list.map(u => ({ ...u }))
  } catch {
    searchResults.value = []
  } finally {
    searching.value = false
    searched.value = true
  }
}

async function doRequest(u: SearchHit) {
  u.adding = true
  try {
    await userStore.sendFriendRequest(u.id)
    u.requested = true
    ElMessage.success(`已向 ${u.username} 发送好友请求`)
  } catch (e: any) {
    ElMessage.error(e?.message || '发送失败')
  } finally {
    u.adding = false
  }
}

async function doAccept(r: any) {
  r.processing = true
  try {
    await userStore.acceptPending(r.id)
    ElMessage.success(`已添加 ${r.displayName || r.username} 为好友`)
  } catch (e: any) {
    ElMessage.error(e?.message || '操作失败')
  } finally {
    r.processing = false
  }
}

const onlineFriends = computed(() =>
  userStore.friends.filter(f => f.online)
)
const offlineFriends = computed(() =>
  userStore.friends.filter(f => !f.online)
)

// toast(轻量提示, 兼容性)
const toastMsg = ref('')
const toastType = ref('')
</script>

<style scoped>
.friend-panel { margin-bottom: var(--space-2); position: relative; }
.panel-toggle {
  width: 100%;
  padding: var(--space-3);
  border: none;
  border-radius: var(--radius-md);
  background: var(--color-surface-02);
  color: var(--color-text-primary);
  cursor: pointer;
  font-size: var(--text-md);
  display: flex;
  align-items: center;
  gap: var(--space-2);
  transition: background var(--transition-fast);
}
.panel-toggle:hover { background: var(--color-surface-03); }
.toggle-icon { width: 14px; height: 14px; margin-left: auto; }
.badge {
  margin-left: var(--space-1);
  background: var(--color-danger, #e74c3c);
  color: #fff;
  font-size: var(--text-2xs);
  border-radius: var(--radius-full);
  padding: 0 6px;
  min-width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.panel-body { padding: var(--space-2) 0; }
.empty-tip { color: var(--color-text-tertiary); font-size: var(--text-sm); padding: var(--space-2); }

/* 添加好友 */
.add-section { margin-bottom: var(--space-2); }
.add-btn {
  width: 100%;
  padding: var(--space-2);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--color-accent);
  cursor: pointer;
  font-size: var(--text-sm);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-1);
  transition: all var(--transition-fast);
}
.add-btn:hover { border-color: var(--color-accent); background: var(--color-accent-muted); }
.add-form { padding: var(--space-2); display: flex; flex-direction: column; gap: var(--space-1); }
.search-input {
  width: 100%;
  padding: var(--space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-sm);
  background: var(--color-surface-01);
  color: var(--color-text-primary);
  font-size: var(--text-sm);
  box-sizing: border-box;
}
.search-input:focus { outline: none; border-color: var(--color-accent); }
.search-btn {
  padding: var(--space-1) var(--space-3);
  border: none;
  border-radius: var(--radius-sm);
  background: var(--color-accent);
  color: var(--color-bg-base);
  cursor: pointer;
  font-size: var(--text-sm);
}
.search-btn:disabled { opacity: 0.4; cursor: not-allowed; }
.search-tip { color: var(--color-text-tertiary); font-size: var(--text-2xs); padding: var(--space-1); }
.search-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-1) var(--space-2);
  border-radius: var(--radius-sm);
}
.search-row:hover { background: var(--color-surface-01); }
.search-name { font-size: var(--text-sm); }
.add-action {
  padding: 2px var(--space-2);
  border: 1px solid var(--color-accent);
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--color-accent);
  cursor: pointer;
  font-size: var(--text-2xs);
}
.add-action:disabled { opacity: 0.5; cursor: not-allowed; }

/* 待处理请求 */
.pending-section { margin-bottom: var(--space-2); padding: var(--space-2); background: var(--color-accent-muted); border-radius: var(--radius-md); }
.section-title { font-size: var(--text-xs); color: var(--color-text-secondary); margin-bottom: var(--space-1); }
.pending-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-1) 0;
}
.pending-name { font-size: var(--text-sm); }
.pending-actions { display: flex; gap: var(--space-1); }
.accept-btn {
  padding: 2px var(--space-3);
  border: none;
  border-radius: var(--radius-sm);
  background: var(--color-success);
  color: #fff;
  cursor: pointer;
  font-size: var(--text-2xs);
}
.accept-btn:disabled { opacity: 0.5; cursor: not-allowed; }

.friend-group { margin-top: var(--space-1); }
.group-label {
  font-size: var(--text-2xs);
  color: var(--color-text-tertiary);
  padding: var(--space-1) var(--space-3);
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.friend-row {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-1) var(--space-3);
  font-size: var(--text-base);
  border-radius: var(--radius-sm);
}
.friend-row:hover { background: var(--color-surface-01); }
.friend-row.offline { opacity: 0.55; }
.dot {
  width: 8px; height: 8px; border-radius: var(--radius-full);
  flex-shrink: 0;
}
.friend-row.online .dot {
  background: var(--color-success, #52c41a);
  box-shadow: 0 0 6px var(--color-success, #52c41a);
}
.friend-row.offline .dot {
  background: var(--color-text-tertiary, #8c8c8c);
}
.status-text {
  font-size: var(--text-2xs);
  margin-left: auto;
  padding: 1px 6px;
  border-radius: var(--radius-full);
}
.status-text.online {
  color: var(--color-success, #52c41a);
  background: rgba(82, 196, 26, 0.12);
}
.status-text.offline {
  color: var(--color-text-tertiary, #8c8c8c);
  background: var(--color-surface-02, #2a2a2a);
}
.name { flex: 1; color: var(--color-text-primary); }
.dept-tag { color: var(--color-text-tertiary); font-size: var(--text-2xs); }
</style>
