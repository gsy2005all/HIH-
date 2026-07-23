/**
 * 房间/组队相关 API：创建/加入房间、房间内准备、选部门、离开
 * 对接 Go 后端 /api/rooms/* (Game_GoBackend)
 */

import { apiCall } from './client'

// ---------- 类型 ----------
export interface RoomInfo {
  id: number
  roomCode: string
  hostUserId: number
  status: number      // 0等待 1准备 2对战中 3结束
  playerCount: number
  maxPlayers: number
}

export interface RoomMember {
  userId: number
  username: string
  seatNo: number
  deptType: string
  readyStatus: number // 1已准备 0未准备
  onlineStatus: number
}

export interface RoomDetail {
  roomId: number
  roomCode: string
  hostUserId: number
  status: number
  playerCount: number
  maxPlayers: number
  members: RoomMember[]
}

// ---------- 创建/加入 ----------
export async function createRoom(): Promise<RoomInfo> {
  return apiCall<RoomInfo>('/rooms', { method: 'POST' })
}

export async function joinRoom(roomCode: string): Promise<RoomInfo> {
  return apiCall<RoomInfo>('/rooms/join', { method: 'POST', body: { roomCode } })
}

// ---------- 房间内操作 ----------
export async function getRoom(roomId: number): Promise<RoomDetail> {
  return apiCall<RoomDetail>(`/rooms/${roomId}`, {})
}

export async function toggleReady(roomId: number): Promise<{ readyStatus: number }> {
  return apiCall(`/rooms/${roomId}/ready`, { method: 'PUT' })
}

export async function selectDept(roomId: number, deptType: string): Promise<{ deptType: string }> {
  return apiCall(`/rooms/${roomId}/dept`, { method: 'PUT', body: { deptType } })
}

export async function leaveRoom(roomId: number): Promise<void> {
  return apiCall(`/rooms/${roomId}/leave`, { method: 'POST' })
}

// ---------- 房间邀请(对齐 Java REST 邀请) ----------
export async function inviteFriendToRoom(friendId: number): Promise<unknown> {
  return apiCall('/rooms/invites', { method: 'POST', body: { friendId } })
}

// 我收到的待处理房间邀请(通知)。
export interface ReceivedInvite {
  inviteId: number
  fromUserId: number
  fromUsername: string
  roomId?: number
  roomCode: string
  expiredAt?: string
}

export async function getReceivedInvites(): Promise<ReceivedInvite[]> {
  return apiCall<ReceivedInvite[]>('/rooms/invites/received', {})
}

// 接受房间邀请(加入对方房间)。
export async function acceptRoomInvite(inviteId: number): Promise<unknown> {
  return apiCall(`/rooms/invites/${inviteId}/accept`, { method: 'POST' })
}

// 拒绝房间邀请。
export async function rejectRoomInvite(inviteId: number): Promise<unknown> {
  return apiCall(`/rooms/invites/${inviteId}/reject`, { method: 'POST' })
}
