/**
 * 集中式 Mock 数据存储
 * 后期对接后端时，删除本文件并将各 api 模块中的 USE_MOCK 改为 false 即可
 */

import { allCards } from '@/utils/cardData'

// ==================== Auth ====================
export function mockLogin(username: string) {
  return {
    token: `mock-token-${username}-${Date.now()}`,
    user: { username, avatar: '' },
  }
}

export function mockRegister(username: string) {
  return {
    token: `mock-token-${username}-${Date.now()}`,
    user: { username, avatar: '' },
  }
}

// ==================== Friends ====================
export const mockFriends = [
  { id: 'f1', username: '外贸达人小王', dept: '采购部', online: true, lastOnline: '' },
  { id: 'f2', username: '销冠小李', dept: '销售部', online: true, lastOnline: '' },
  { id: 'f3', username: '物流老张', dept: '物流部', online: false, lastOnline: '2025-07-15T10:30:00Z' },
  { id: 'f4', username: '财务阿琳', dept: '财务部', online: true, lastOnline: '' },
  { id: 'f5', username: 'IT阿强', dept: 'IT部', online: false, lastOnline: '2025-07-14T08:00:00Z' },
]

// ==================== Leaderboard ====================
export const mockLeaderboard = {
  total: [
    { username: '外贸达人小王', points: 520, dept: '采购部' },
    { username: '销冠小李', points: 380, dept: '销售部' },
    { username: '玩家C', points: 210, dept: '财务部' },
    { username: '物流老张', points: 175, dept: '物流部' },
    { username: 'IT阿强', points: 140, dept: 'IT部' },
  ],
  weekly: [
    { username: '销冠小李', points: 95, dept: '销售部' },
    { username: '外贸达人小王', points: 80, dept: '采购部' },
    { username: '玩家C', points: 60, dept: '财务部' },
  ],
}

// ==================== Skins ====================
export const mockSkins = [
  { id: 'skin_1', name: '经典卡背', price: 0, locked: false, preview: 'tickets' },
  { id: 'skin_2', name: '金色卡背', price: 100, locked: true, preview: 'tickets' },
  { id: 'skin_3', name: '暗夜卡背', price: 200, locked: true, preview: 'tickets' },
  { id: 'skin_4', name: '海洋卡背', price: 150, locked: true, preview: 'tickets' },
  { id: 'skin_5', name: '烈焰主题', price: 300, locked: true, preview: 'promotion' },
  { id: 'skin_6', name: '星空主题', price: 250, locked: true, preview: 'magic' },
]

// ==================== Quests ====================
export const mockQuests = [
  { id: 'q1', icon: 'attack', name: '每日对战', description: '完成2场对战', progress: 1, target: 2, reward: 30, type: 'daily' as const },
  { id: 'q2', icon: 'promotion', name: '组队达人', description: '与好友组队完成对战', progress: 0, target: 1, reward: 50, type: 'daily' as const },
  { id: 'q3', icon: 'trophy', name: '签约高手', description: '单次对战胜率满意度达到100', progress: 0, target: 1, reward: 100, type: 'weekly' as const },
  { id: 'q4', icon: 'box', name: '卡牌收藏家', description: '收集20张不同卡牌', progress: 10, target: 20, reward: 80, type: 'weekly' as const },
  { id: 'q5', icon: 'star', name: '社交达人', description: '添加5位好友', progress: 2, target: 5, reward: 60, type: 'weekly' as const },
]

// ==================== Cards（数据源: utils/cardData.ts） ====================
export { allCards as mockCards } from '@/utils/cardData'

// ==================== Game Config ====================
export const mockGameConfig = {
  turnFunds: 3,
  initialStamina: 100,
  maxBullyHP: 200,
  handSize: 5,
  bossMinDamage: 5,
  bossMaxDamage: 14,
  bullyMinDamage: 5,
  bullyMaxDamage: 14,
}

// ==================== Departments ====================
export const mockDepts = ['财务部', '人事部', '采购部', '销售部', 'IT部', '设计部', '行政部', '物流部']
