/**
 * 用户相关 API：好友、积分、成就
 */

import { apiCall } from './client'
import { mockFriends, mockLeaderboard } from './mock'

// ---------- types ----------
export interface Friend {
  id: string
  userId: number   // 对端用户 id(用于房间邀请)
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

// ---------- 好友 ----------
export async function getFriends(): Promise<Friend[]> {
  return apiCall(
    '/user/friends',
    {},
    () => Promise.resolve([...mockFriends]),
  )
}

export async function addFriend(friend: Friend): Promise<Friend> {
  return apiCall(
    '/user/friends',
    { method: 'POST', body: friend },
    () => Promise.resolve(friend),
  )
}

// ---------- 好友(真实后端 /api/friends/*) ----------
// 后端 Friend 数据结构(返回更完整字段)。
export interface BackendFriend {
  id: number
  userId: number
  friendId: number
  status: number
  remarkName: string
  username: string
  displayName: string
  avatarUrl: string
  onlineStatus: number
  friendUserId: number
}

// 按用户名搜索用户(添加好友第一步: 拿 friendId)。
export async function searchUser(keyword: string): Promise<{ id: number; username: string; displayName: string }[]> {
  return apiCall(`/friends/search?q=${encodeURIComponent(keyword)}`, {})
}

// 发送好友请求(传后端数字 friendId)。
export async function requestFriend(friendId: number): Promise<BackendFriend> {
  return apiCall('/friends/request', { method: 'POST', body: { friendId } })
}

// 列出待处理好友请求(别人加我、我尚未处理)。
export async function getPendingRequests(): Promise<BackendFriend[]> {
  return apiCall('/friends/requests', {})
}

// 接受好友请求(传 friendship id)。
export async function acceptFriendRequest(friendshipId: number): Promise<BackendFriend> {
  return apiCall(`/friends/${friendshipId}/accept`, { method: 'PUT' })
}

// ---------- 积分 ----------
export async function getPoints(): Promise<number> {
  return apiCall(
    '/user/points',
    {},
    () => Promise.resolve(Number(localStorage.getItem('userPoints') || 0)),
  )
}

export async function addPoints(amount: number): Promise<number> {
  return apiCall(
    '/user/points',
    { method: 'POST', body: { amount } },
    async () => {
      const current = Number(localStorage.getItem('userPoints') || 0)
      const updated = current + amount
      localStorage.setItem('userPoints', String(updated))
      return updated
    },
  )
}

// ---------- 成就 ----------
export async function getAchievements(): Promise<Achievement[]> {
  return apiCall(
    '/user/achievements',
    {},
    () => Promise.resolve([
      { id: 'a1', name: '新人上路', description: '完成第一场对战', icon: 'trophy', unlockedAt: '2025-06-01T00:00:00Z' },
      { id: 'a2', name: '签约达人', description: '累计胜利10次', icon: 'present', unlockedAt: null },
      { id: 'a3', name: '社交之星', description: '添加5位好友', icon: 'star', unlockedAt: null },
      { id: 'a4', name: '卡牌大师', description: '收集30张卡牌', icon: 'tickets', unlockedAt: null },
      { id: 'a5', name: '满分战神', description: '满意度达到100且全员存活', icon: 'medal', unlockedAt: null },
      { id: 'a6', name: '速战速决', description: '在5回合内获胜', icon: 'magic', unlockedAt: null },
    ]),
  )
}

export async function unlockAchievement(id: string): Promise<Achievement | null> {
  return apiCall(
    `/user/achievements/${id}/unlock`,
    { method: 'POST' },
    () => Promise.resolve(null), // 由 store 本地处理
  )
}

// ---------- 排行榜 ----------
export interface LeaderboardEntry {
  username: string
  points: number
  dept: string
}

export async function getLeaderboard(type: 'total' | 'weekly'): Promise<LeaderboardEntry[]> {
  return apiCall(
    `/leaderboard?type=${type}`,
    {},
    () => Promise.resolve([...mockLeaderboard[type]]),
  )
}
