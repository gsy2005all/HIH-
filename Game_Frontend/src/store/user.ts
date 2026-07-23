import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import * as api from '@/api'

export interface Friend {
  id: string
  userId: number   // 对端用户 id(用于房间邀请等)
  username: string
  dept: string
  online: boolean
  lastOnline: string
}

export interface Achievement {
  id: string
  name: string
  description: string
  unlockedAt: string | null
  icon: string
}

export const useUserStore = defineStore('user', () => {
  const token = ref<string>(localStorage.getItem('token') || '')
  const username = ref<string>('')
  const avatar = ref<string>('')
  const friends = ref<Friend[]>([])
  const points = ref<number>(0)
  const achievements = ref<Achievement[]>([])

  const isLoggedIn = computed(() => !!token.value)

  // ---------- 好友 ----------
  async function loadFriends() {
    try {
      friends.value = await api.getFriends()
    } catch { friends.value = [] }
  }

  async function addFriend(friend: Friend) {
    try {
      const result = await api.addFriend(friend)
      if (!friends.value.find(f => f.id === result.id)) {
        friends.value.push(result)
      }
    } catch {
      // 离线降级：本地添加
      if (!friends.value.find(f => f.id === friend.id)) {
        friends.value.push(friend)
      }
    }
  }

  // ---------- 好友(真实后端) ----------
  // 按用户名搜索(返回候选用户列表)。
  async function searchUsers(keyword: string) {
    return await api.searchUser(keyword)
  }

  // 发送好友请求(传后端数字 id)。
  async function sendFriendRequest(friendId: number) {
    return await api.requestFriend(friendId)
  }

  // 待处理好友请求(别人加我)。
  const pendingRequests = ref<api.BackendFriend[]>([])
  async function loadPendingRequests() {
    try {
      pendingRequests.value = await api.getPendingRequests()
    } catch { pendingRequests.value = [] }
  }

  // 接受好友请求 -> 刷新好友列表 + 待办列表。
  async function acceptPending(friendshipId: number) {
    try {
      await api.acceptFriendRequest(friendshipId)
      await Promise.all([loadFriends(), loadPendingRequests()])
    } catch (e) {
      throw e
    }
  }

  function updateFriendOnline(id: string, online: boolean) {
    const f = friends.value.find(x => x.id === id)
    if (f) {
      f.online = online
      f.lastOnline = new Date().toISOString()
    }
  }

  // ---------- 积分 ----------
  async function addUserPoints(amount: number) {
    try {
      const updated = await api.addPoints(amount)
      points.value = updated
    } catch {
      points.value += amount
    }
  }

  async function loadPoints() {
    try {
      points.value = await api.getPoints()
    } catch { points.value = 0 }
  }

  // ---------- 成就 ----------
  async function unlockAchievement(id: string) {
    const ach = achievements.value.find(a => a.id === id)
    if (ach && !ach.unlockedAt) {
      ach.unlockedAt = new Date().toISOString()
      try { await api.unlockAchievement(id) } catch { /* 本地已更新 */ }
    }
  }

  async function loadAchievements() {
    try {
      achievements.value = await api.getAchievements()
    } catch { achievements.value = [] }
  }

  // ---------- 认证 ----------
  async function login(user: string, pass: string) {
    const result = await api.login({ username: user, password: pass })
    applyAuth(result)
    loadAll().catch(() => {})
  }

  async function register(user: string, pass: string) {
    const result = await api.register({ username: user, password: pass })
    applyAuth(result)
    loadAll().catch(() => {})
  }

  function applyAuth(result: api.AuthResult) {
    username.value = result.user.displayName || result.user.username
    avatar.value = result.user.avatarUrl || ''
    token.value = result.token
    localStorage.setItem('token', result.token)
    localStorage.setItem('refreshToken', result.refreshToken)
  }

  async function loadAll() {
    await Promise.allSettled([loadFriends(), loadPoints(), loadAchievements(), loadPendingRequests()])
  }

  function logout() {
    token.value = ''
    username.value = ''
    avatar.value = ''
    points.value = 0
    achievements.value = []
    friends.value = []
    localStorage.removeItem('token')
    localStorage.removeItem('refreshToken')
    api.logout().catch(() => {})
  }

  return {
    token, username, avatar, friends, points, achievements, isLoggedIn, pendingRequests,
    login, register, logout,
    loadFriends, addFriend, updateFriendOnline,
    searchUsers, sendFriendRequest, loadPendingRequests, acceptPending,
    addPoints: addUserPoints, loadPoints, unlockAchievement, loadAchievements,
  }
})
