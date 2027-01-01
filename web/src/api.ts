import type { Texts } from './languages'

export interface EventDate {
  year: number
  month?: number
  day?: number
}

export interface User {
  id: string
  username: string
  admin: boolean
  blocked: boolean
  createdAt: string
  hasPassword: boolean
  /** Set while the request to delete the account waits for the administrator. */
  deleteRequestedAt?: string
}

export interface DeletionRequest {
  user: User
  /** The public sets, which the administrator can take over. */
  sets: SetInfo[]
}

export interface Config {
  user: User | null
  providers: string[]
  version: string
  limits: { zipBytes: number; imageBytes: number; cards: number; players: number; cardsPerHand: number; privateSets: number }
}

export interface SetInfo {
  id: string
  owner: string
  title: Texts
  description: Texts
  languages: string[]
  cards: number
  createdAt: string
  public: boolean
  pending: boolean
  publicCurrent: boolean
  pendingCurrent: boolean
  rejected: boolean
  rejectReason?: string
  deletesAt?: string
  versionId: string
}

export interface RoomSummary {
  code: string
  title: Texts
  languages: string[]
  public: boolean
  phase: 'lobby' | 'playing' | 'finished'
  players: number
  maxPlayers: number
  cardsPerPlayer: number
  closesAt: string
}

export interface HandCard {
  id: string
  text: Texts
  image?: string
}

export interface OpenCard extends HandCard {
  date: EventDate
}

export interface PlayerState {
  id: string
  name: string
  host: boolean
  ready: boolean
  connected: boolean
  cards: number
}

export interface Move {
  player: string
  card: OpenCard
  correct: boolean
  index: number
}

export interface RoomState extends RoomSummary {
  you: string
  isHost: boolean
  playerList: PlayerState[]
  viewers: number
  hand: HandCard[]
  timeline: OpenCard[]
  moves: Move[]
  turn: string
  deck: number
  paused: boolean
  winners: string[]
}

export interface RoomOptions {
  public: boolean
  maxPlayers: number
  cardsPerPlayer: number
  name: string
}

/** An error code from the server, translated under `errors` in the locales. */
export class ApiError extends Error {
  constructor(
    readonly code: string,
    readonly card = 0,
    /** Set when only this translation has the problem. */
    readonly language = '',
  ) {
    super(code)
  }
}

async function request(method: string, path: string, body?: unknown): Promise<Response> {
  let res: Response
  try {
    res = await fetch('/api' + path, {
      method,
      body: body instanceof Blob ? body : body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError('offline')
  }
  if (res.ok) return res
  const err = (await res.json().catch(() => ({}))) as { error?: string; card?: number; language?: string }
  throw new ApiError(err.error ?? 'server_error', err.card, err.language)
}

const get = async <T>(path: string) => (await request('GET', path)).json() as Promise<T>
const post = async <T = unknown>(path: string, body?: unknown) =>
  (await request('POST', path, body)).json() as Promise<T>

export const api = {
  config: () => get<Config>('/config'),
  register: (username: string, password: string) => post('/auth/register', { username, password }),
  login: (username: string, password: string) => post('/auth/login', { username, password }),
  logout: () => post('/auth/logout'),
  changePassword: (oldPassword: string, newPassword: string) => request('POST', '/auth/password', { oldPassword, newPassword }),

  requestDeletion: () => request('POST', '/account/deletion'),
  cancelDeletion: () => request('DELETE', '/account/deletion'),

  publicSets: () => get<SetInfo[]>('/sets'),
  mySets: () => get<SetInfo[]>('/my/sets'),
  saveSet: async (zip: Blob, id?: string) =>
    (await request(id ? 'PUT' : 'POST', id ? `/sets/${id}` : '/sets', zip)).json() as Promise<{ id: string }>,
  publishSet: (id: string) => post(`/sets/${id}/publish`),
  deleteSet: (id: string) => request('DELETE', `/sets/${id}`),
  setZip: async (id: string, review = false) =>
    (await request('GET', `/sets/${id}/zip${review ? '?version=review' : ''}`)).blob(),

  rooms: () => get<RoomSummary[]>('/rooms'),
  room: (code: string) => get<RoomSummary>(`/rooms/${encodeURIComponent(code)}`),
  createRoom: (options: RoomOptions, source: { set: string } | { zip: Blob }) => {
    const q = new URLSearchParams({ options: JSON.stringify(options) })
    if ('set' in source) q.set('set', source.set)
    return post<{ code: string; hostToken: string; playerToken?: string }>(
      `/rooms?${q}`,
      'zip' in source ? source.zip : undefined,
    )
  },
  join: (code: string, name: string, browser: string) =>
    post<{ playerToken: string }>(`/rooms/${code}/join`, { name, browser }),

  admin: {
    users: () => get<User[]>('/admin/users'),
    deleteUser: (id: string) => request('DELETE', `/admin/users/${id}`),
    block: (id: string, blocked: boolean) => post(`/admin/users/${id}/block`, { blocked }),
    resetPassword: (id: string) => post<{ password: string }>(`/admin/users/${id}/password`),
    deletions: () => get<DeletionRequest[]>('/admin/deletions'),
    approveDeletion: (id: string, keep: string[]) => post(`/admin/deletions/${id}/approve`, { keep }),
    sets: () => get<SetInfo[]>('/admin/sets'),
    review: () => get<SetInfo[]>('/admin/review'),
    approve: (id: string, versionId: string) => post(`/admin/sets/${id}/approve`, { versionId }),
    reject: (id: string, versionId: string, reason: string) =>
      post(`/admin/sets/${id}/reject`, { versionId, reason }),
    rooms: () => get<RoomSummary[]>('/admin/rooms'),
    extend: (code: string) => post(`/admin/rooms/${code}/extend`),
    close: (code: string) => request('DELETE', `/admin/rooms/${code}`),
  },
}
