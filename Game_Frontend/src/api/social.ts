/**
 * 社交/商城相关 API：皮肤商店、任务系统
 */

import { apiCall } from './client'
import { mockSkins, mockQuests } from './mock'

// ---------- 皮肤 ----------
export interface Skin {
  id: string
  name: string
  price: number
  locked: boolean
  preview: string
}

export async function getSkins(): Promise<Skin[]> {
  return apiCall(
    '/shop/skins',
    {},
    () => Promise.resolve([...mockSkins]),
  )
}

export async function purchaseSkin(skinId: string): Promise<Skin | null> {
  return apiCall(
    `/shop/skins/${skinId}/purchase`,
    { method: 'POST' },
    () => Promise.resolve(null), // 由调用方本地更新
  )
}

// ---------- 任务 ----------
export interface Quest {
  id: string
  icon: string
  name: string
  description: string
  progress: number
  target: number
  reward: number
  type: 'daily' | 'weekly'
}

export async function getQuests(): Promise<Quest[]> {
  return apiCall(
    '/quests',
    {},
    () => Promise.resolve([...mockQuests]),
  )
}

export async function claimQuestReward(questId: string): Promise<number> {
  return apiCall(
    `/quests/${questId}/claim`,
    { method: 'POST' },
    () => Promise.resolve(0), // 由调用方本地计算
  )
}
