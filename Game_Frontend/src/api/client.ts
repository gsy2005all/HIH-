/**
 * HTTP 请求客户端
 */

const BASE_URL = import.meta.env.VITE_API_BASE || '/api'

// 联调已打通: 后端 (Game_GoBackend, :8080) 已提供全部前端所需端点
// (auth + adapter: game/shop/quests/leaderboard/user/*)。
// 设为 true 可临时切回纯前端 mock 模式(无需后端)。
const USE_MOCK = false

function getToken(): string {
  return localStorage.getItem('token') || ''
}

interface RequestOptions {
  method?: string
  body?: unknown
  headers?: Record<string, string>
}

interface ApiResponse<T> {
  code: number
  message: string
  success: boolean
  data: T
}

const REQUEST_TIMEOUT = 10000

async function request<T>(endpoint: string, options: RequestOptions = {}): Promise<T> {
  const { method = 'GET', body, headers = {} } = options
  const url = `${BASE_URL}${endpoint}`

  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), REQUEST_TIMEOUT)

  try {
    const res = await fetch(url, {
      method,
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${getToken()}`,
        ...headers,
      },
      body: body ? JSON.stringify(body) : undefined,
      signal: controller.signal,
    })

    if (!res.ok) {
      const err = await res.json().catch(() => ({ message: res.statusText }))
      const msg = err.message || `HTTP ${res.status}`
      console.error(`[API] ${method} ${url} → HTTP ${res.status}: ${msg}`)
      throw new Error(msg)
    }

    const json: ApiResponse<T> = await res.json()
    if (!json.success) {
      console.error(`[API] ${method} ${url} → 业务错误: ${json.message}`)
      throw new Error(json.message || '请求失败')
    }
    return json.data
  } catch (e: any) {
    if (e.name === 'AbortError') {
      console.error(`[API] ${method} ${url} → 请求超时`)
      throw new Error('请求超时，请稍后重试')
    }
    if (e.message === 'Failed to fetch' || e.name === 'TypeError') {
      console.error(`[API] ${method} ${url} → 网络连接失败`)
      throw new Error('无法连接服务器，请确认后端已启动 (localhost:8080)')
    }
    throw e
  } finally {
    clearTimeout(timer)
  }
}

/** 模拟延迟，让 UI 反馈更真实 */
function delay(ms = 200): Promise<void> {
  return new Promise(r => setTimeout(r, ms))
}

/**
 * 通用请求封装：Mock 模式下返回 mockData，否则发真实请求
 */
export async function apiCall<T>(
  _endpoint: string,
  _options?: RequestOptions,
  mockData?: () => Promise<T>,
): Promise<T> {
  if (USE_MOCK && mockData) {
    await delay(120 + Math.random() * 160)
    return mockData()
  }
  return request<T>(_endpoint, _options)
}

export { USE_MOCK, BASE_URL, getToken, request, delay }
