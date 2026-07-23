import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import * as api from '@/api'

export interface Player {
  id: string
  username: string
}

export const useRoomStore = defineStore('room', () => {
  const roomCode = ref<string>('')
  const roomId = ref<number>(0)          // 后端房间 id
  const players = ref<Player[]>([])
  const isConnected = ref<boolean>(false)

  const player1Dept = ref<string>('')
  const player2Dept = ref<string>('')
  const player1Ready = ref<boolean>(false)
  const player2Ready = ref<boolean>(false)

  const inviteId = ref<string>('')
  const invitedBy = ref<string>('')
  const matchRoomId = ref<string>('')
  const isHost = ref<boolean>(false)

  const depts = ['销售部', '采购部']

  const bothReady = computed(() => {
    return players.value.length === 2 && player1Ready.value && player2Ready.value
  })

  const canStart = computed(() => {
    return players.value.length === 2 && player1Dept.value && player2Dept.value && player1Dept.value !== player2Dept.value
  })

  // ---------- 本地状态操作 (兼容旧 UI) ----------
  function createRoomLocal(code: string) {
    roomCode.value = code
    players.value = []
    resetReady()
  }

  function joinRoomLocal(code: string) {
    roomCode.value = code
  }

  function syncPlayers(list: Player[]) {
    players.value = list
  }

  function selectDeptLocal(playerIndex: 0 | 1, dept: string) {
    if (playerIndex === 0) {
      player1Dept.value = dept
    } else {
      player2Dept.value = dept
    }
  }

  function toggleReadyLocal(playerIndex: 0 | 1) {
    if (playerIndex === 0) {
      player1Ready.value = !player1Ready.value
    } else {
      player2Ready.value = !player2Ready.value
    }
  }

  function resetReady() {
    player1Dept.value = ''
    player2Dept.value = ''
    player1Ready.value = false
    player2Ready.value = false
  }

  function resetMatchMaking() {
    inviteId.value = ''
    invitedBy.value = ''
    matchRoomId.value = ''
    isHost.value = false
    leaveRoomLocal()
  }

  function leaveRoomLocal() {
    roomCode.value = ''
    roomId.value = 0
    players.value = []
    resetReady()
  }

  // ---------- 真实后端操作 ----------
  // 创建房间: 调后端, 拿到 roomCode/roomId, 设置 host。
  async function createRoom() {
    const room = await api.createRoom()
    roomId.value = room.id
    roomCode.value = room.roomCode
    isHost.value = true
    players.value = []
    resetReady()
    return room
  }

  // 按 roomCode 加入房间。
  async function joinRoom(code: string) {
    const room = await api.joinRoom(code)
    roomId.value = room.id
    roomCode.value = room.roomCode
    isHost.value = false
    players.value = []
    resetReady()
    return room
  }

  // 从后端同步房间详情(成员/准备/部门) -> 更新本地 players/dept/ready。
  async function refreshRoom() {
    if (!roomId.value) return
    const detail = await api.getRoom(roomId.value)
    applyRoomDetail(detail)
  }

  // 把后端 RoomDetail 应用到本地状态。
  function applyRoomDetail(detail: api.RoomDetail) {
    const list: Player[] = detail.members.map(m => ({
      id: String(m.userId),
      username: m.username,
    }))
    players.value = list
    // 部门/准备状态(按成员顺序映射到 player1/player2)
    player1Dept.value = detail.members[0] ? deptCodeToName(detail.members[0].deptType) : ''
    player2Dept.value = detail.members[1] ? deptCodeToName(detail.members[1].deptType) : ''
    player1Ready.value = !!detail.members[0]?.readyStatus
    player2Ready.value = !!detail.members[1]?.readyStatus
    roomCode.value = detail.roomCode
  }

  // 切换我方准备状态(后端)。
  async function toggleReady() {
    if (!roomId.value) return
    await api.toggleReady(roomId.value)
    await refreshRoom()
  }

  // 选部门(后端)。
  async function selectDept(deptName: string) {
    if (!roomId.value) return
    const code = deptNameToCode(deptName)
    await api.selectDept(roomId.value, code)
    await refreshRoom()
  }

  // 离开房间(后端)。
  async function leaveRoom() {
    if (roomId.value) {
      try { await api.leaveRoom(roomId.value) } catch { /* 忽略 */ }
    }
    leaveRoomLocal()
  }

  // 房间邀请(对齐 Java REST 邀请)。
  async function sendInvite(friendId: number) {
    return await api.inviteFriendToRoom(friendId)
  }

  // ---------- 收到的房间邀请(通知) ----------
  const receivedInvites = ref<api.ReceivedInvite[]>([])

  async function loadReceivedInvites() {
    try {
      receivedInvites.value = await api.getReceivedInvites()
    } catch { receivedInvites.value = [] }
  }

  // 接受房间邀请 -> 加入对方房间 -> 同步房间详情。
  async function acceptReceivedInvite(inviteId: number) {
    await api.acceptRoomInvite(inviteId)
    await loadReceivedInvites()
    await refreshRoom()
  }

  async function rejectReceivedInvite(inviteId: number) {
    await api.rejectRoomInvite(inviteId)
    await loadReceivedInvites()
  }

  return {
    roomCode, roomId, players, isConnected,
    player1Dept, player2Dept, player1Ready, player2Ready,
    inviteId, invitedBy, matchRoomId, isHost,
    receivedInvites,
    depts, bothReady, canStart,
    // 后端操作
    createRoom, joinRoom, refreshRoom, applyRoomDetail, toggleReady, selectDept, leaveRoom, sendInvite,
    loadReceivedInvites, acceptReceivedInvite, rejectReceivedInvite,
    // 本地兼容
    createRoomLocal, joinRoomLocal, syncPlayers, selectDeptLocal, toggleReadyLocal,
    resetReady, resetMatchMaking, leaveRoomLocal,
  }
})

// 部门 中文名 <-> 后端 code 转换。
function deptCodeToName(code: string): string {
  switch (code) {
    case 'sales': return '销售部'
    case 'purchase': return '采购部'
    default: return code
  }
}
function deptNameToCode(name: string): string {
  switch (name) {
    case '销售部': return 'sales'
    case '采购部': return 'purchase'
    default: return name
  }
}

