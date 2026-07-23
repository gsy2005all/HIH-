/**
 * API 层统一入口
 *
 * 后期对接后端步骤：
 *   1. 确保后端服务运行在 VITE_API_BASE (默认 http://localhost:3001/api)
 *   2. 将 src/api/client.ts 中 USE_MOCK 改为 false
 *   3. 删除 src/api/mock.ts（可选）
 *   4. 所有业务代码无需修改，api 函数签名保持一致
 */

// client
export { USE_MOCK, BASE_URL } from './client'

// auth
export { login, register, logout } from './auth'
export type { LoginParams, RegisterParams, AuthResult, UserInfo } from './auth'

// user
export { getFriends, addFriend, getPoints, addPoints, getAchievements, unlockAchievement, getLeaderboard, searchUser, requestFriend, getPendingRequests, acceptFriendRequest } from './user'
export type { Friend, Achievement, LeaderboardEntry, BackendFriend } from './user'

// room
export { createRoom, joinRoom, getRoom, toggleReady, selectDept, leaveRoom, inviteFriendToRoom, getReceivedInvites, acceptRoomInvite, rejectRoomInvite } from './room'
export type { RoomInfo, RoomMember, RoomDetail, ReceivedInvite } from './room'

// game
export { getAllCards, getCardsByDept, getGameConfig, getDepartments, submitGameResult } from './game'
export type { GameConfig, GameResultPayload, GameResultResponse } from './game'

// social
export { getSkins, purchaseSkin, getQuests, claimQuestReward } from './social'
export type { Skin, Quest } from './social'
