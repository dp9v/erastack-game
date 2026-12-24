import { createContext, useCallback, useContext, useEffect, useState, type CSSProperties, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { ApiError, type Config, type EventDate } from './api'
import { formatDate, stratum } from './dates'

export const AppContext = createContext<{ config: Config; reload: () => Promise<void> }>(null!)
export const useApp = () => useContext(AppContext)

export function ErrorNote({ error }: { error?: unknown }) {
  const { t } = useTranslation()
  if (!error) return null
  const e = error instanceof ApiError ? error : new ApiError('server_error')
  return (
    <p className="note error" role="alert">
      {e.card > 0 && t('errors.card', { n: e.card }) + ' '}
      {t(`errors.${e.code}`, { defaultValue: t('errors.server_error') })}
    </p>
  )
}

/** Runs an async action, exposing whether it is busy and how it failed. */
export function useTask() {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<unknown>()
  const run = useCallback(async (f: () => Promise<unknown>) => {
    setBusy(true)
    setError(undefined)
    try {
      await f()
    } catch (e) {
      if (!(e instanceof ApiError)) console.error(e)
      setError(e)
    } finally {
      setBusy(false)
    }
  }, [])
  return { busy, error, run }
}

export function useData<T>(load: () => Promise<T>, everyMs?: number) {
  const [data, setData] = useState<T>()
  const [error, setError] = useState<unknown>()
  const reload = useCallback(async () => {
    try {
      setData(await load())
      setError(undefined)
    } catch (e) {
      setError(e)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- load is constant per page
  }, [])
  useEffect(() => {
    reload()
    if (!everyMs) return
    const timer = setInterval(() => document.visibilityState === 'visible' && reload(), everyMs)
    return () => clearInterval(timer)
  }, [reload, everyMs])
  return { data, error, reload }
}

export function Field({ label, hint, children }: { label: string; hint?: ReactNode; children: ReactNode }) {
  return (
    <label className="field">
      <span>{label}</span>
      {children}
      {hint && <small>{hint}</small>}
    </label>
  )
}

export function EventCard(props: {
  text: string
  image?: string
  date?: EventDate
  selected?: boolean
  mark?: 'good' | 'bad'
  onClick?: () => void
}) {
  const { i18n } = useTranslation()
  const { text, image, date, selected, mark, onClick } = props
  const Tag = onClick ? 'button' : 'div'
  // Only revealed cards get a colour: it would give the era away.
  const style = date && ({ '--layer': `var(--s${stratum(date)})` } as CSSProperties)
  return (
    <Tag
      className={['card', date && 'open', selected && 'selected', mark].filter(Boolean).join(' ')}
      style={style}
      onClick={onClick}
      aria-pressed={onClick ? !!selected : undefined}
    >
      {image && <img src={image} alt="" draggable={false} />}
      <span className="card-text">{text}</span>
      {date && <span className="card-date">{formatDate(date, i18n.language)}</span>}
    </Tag>
  )
}
