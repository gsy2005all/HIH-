/**
 * 游戏相关 API：卡牌、游戏配置、结算
 */

import type { Card } from '@/utils/cardData'
import { apiCall } from './client'
import { mockCards, mockGameConfig, mockDepts } from './mock'

// ---------- 卡牌 ----------
export async function getAllCards(): Promise<Card[]> {
  return apiCall(
    '/game/cards',
    {},
    () => Promise.resolve([...mockCards]),
  )
}

export async function getCardsByDept(dept: string): Promise<Card[]> {
  return apiCall(
    `/game/cards?dept=${encodeURIComponent(dept)}`,
    {},
    async () => {
      const all = await getAllCards()
      return all.filter(c => c.dept === dept)
    },
  )
}

// ---------- 配置 ----------
export interface GameConfig {
  turnFunds: number
  initialStamina: number
  maxBullyHP: number
  handSize: number
  bossMinDamage: number
  bossMaxDamage: number
  bullyMinDamage?: number
  bullyMaxDamage?: number
}

export async function getGameConfig(): Promise<GameConfig> {
  return apiCall(
    '/game/config',
    {},
    () => Promise.resolve({ ...mockGameConfig }),
  )
}

// ---------- 部门 ----------
export async function getDepartments(): Promise<string[]> {
  return apiCall(
    '/game/departments',
    {},
    () => Promise.resolve([...mockDepts]),
  )
}

// ---------- 游戏结算 ----------
export interface GameResultPayload {
  totalDamage: number
  player1Stamina: number
  player2Stamina: number
  rounds: number
  isVictory: boolean
}

export interface GameResultResponse {
  pointsEarned: number
}

export async function submitGameResult(payload: GameResultPayload): Promise<GameResultResponse> {
  return apiCall(
    '/game/result',
    { method: 'POST', body: payload },
    () => {
      const pts = payload.isVictory ? payload.totalDamage + 100 : 0
      return Promise.resolve({ pointsEarned: pts })
    },
  )
}
