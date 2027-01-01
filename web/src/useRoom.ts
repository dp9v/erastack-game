import { useCallback, useEffect, useRef, useState } from 'react'
import { api, ApiError, type RoomState } from './api'

export interface Tokens {
  hostToken?: string
  playerToken?: string
}

const key = (code: string) => `erastack:room:${code}`

export function readTokens(code: string): Tokens {
  try {
    return JSON.parse(localStorage.getItem(key(code)) ?? '{}')
  } catch {
    return {}
  }
}

export function saveTokens(code: string, t: Tokens) {
  localStorage.setItem(key(code), JSON.stringify({ ...readTokens(code), ...t }))
}

/** Names this browser to rooms, so that a removed player cannot join again. */
function browserId() {
  let id = localStorage.getItem('erastack:browser')
  if (!id) {
    // Not randomUUID, which is missing on plain HTTP.
    id = Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) => b.toString(16).padStart(2, '0')).join('')
    localStorage.setItem('erastack:browser', id)
  }
  return id
}

type Message = { type: 'state'; state: RoomState } | { type: 'error' | 'closed'; error?: string }
export type Act = (action: { type: string; cardId?: string; slot?: number; playerId?: string; on?: boolean }) => void

/** Keeps a live copy of the room and reconnects by itself. */
export function useRoom(code: string) {
  const [state, setState] = useState<RoomState>()
  const [online, setOnline] = useState(false)
  const [gone, setGone] = useState<string>()
  const [error, setError] = useState<ApiError>()
  const [session, setSession] = useState(0)
  const socket = useRef<WebSocket>(undefined)

  useEffect(() => {
    let stopped = false
    let timer: ReturnType<typeof setTimeout>
    let tries = 0

    const retry = () => {
      setOnline(false)
      if (!stopped) timer = setTimeout(connect, Math.min(10_000, 500 * 2 ** tries++))
    }

    async function connect() {
      // A failed WebSocket gives no reason, so ask whether the room exists.
      try {
        await api.room(code)
      } catch (e) {
        if (stopped) return
        if (e instanceof ApiError && ['room_not_found', 'too_many_requests'].includes(e.code)) setGone(e.code)
        else retry()
        return
      }
      if (stopped) return
      const ws = new WebSocket(`${location.origin.replace(/^http/, 'ws')}/api/rooms/${code}/ws`)
      socket.current = ws
      ws.onopen = () => ws.send(JSON.stringify({ ...readTokens(code), browser: browserId() }))
      ws.onmessage = (e) => {
        if (stopped) return
        const m = JSON.parse(e.data) as Message
        if (m.type === 'state') {
          tries = 0
          setState(m.state)
          setOnline(true)
        } else if (m.type === 'closed') {
          stopped = true
          setGone(m.error ?? 'room_not_found')
        } else {
          setError(new ApiError(m.error ?? 'server_error'))
        }
      }
      ws.onclose = () => socket.current === ws && retry()
    }

    connect()
    // Phones freeze pages in the background; catch up at once on return.
    const wake = () => {
      if (document.visibilityState === 'visible' && socket.current && socket.current.readyState > WebSocket.OPEN) {
        clearTimeout(timer)
        tries = 0
        connect()
      }
    }
    document.addEventListener('visibilitychange', wake)
    return () => {
      stopped = true
      clearTimeout(timer)
      document.removeEventListener('visibilitychange', wake)
      const ws = socket.current
      socket.current = undefined
      ws?.close()
    }
  }, [code, session])

  const act = useCallback<Act>((action) => {
    setError(undefined)
    if (socket.current?.readyState === WebSocket.OPEN) socket.current.send(JSON.stringify(action))
    else setError(new ApiError('offline'))
  }, [])

  const join = useCallback(
    async (name: string) => {
      saveTokens(code, await api.join(code, name, browserId()))
      setSession((s) => s + 1)
    },
    [code],
  )

  return { state, online, gone, error, act, join }
}
