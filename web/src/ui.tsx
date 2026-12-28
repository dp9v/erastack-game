import { copyText } from './clipboard'
import { createContext, useCallback, useContext, useEffect, useRef, useState, type CSSProperties, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { ApiError, type Config, type EventDate } from './api'
import clock from './assets/clock.svg'
import { formatDate, stratum } from './dates'
import { languageName, pickLanguage, type Texts } from './languages'

export const AppContext = createContext<{ config: Config; reload: () => Promise<void> }>(null!)
export const useApp = () => useContext(AppContext)

/** Picks the text of a set or room in the language of the interface. */
export function useText() {
  const { i18n } = useTranslation()
  return (from: { languages: string[] }, texts: Texts) => texts[pickLanguage(from.languages, i18n.language)] ?? ''
}

export function ErrorNote({ error }: { error?: unknown }) {
  const { t } = useTranslation()
  if (!error) return null
  const e = error instanceof ApiError ? error : new ApiError('server_error')
  const where = [e.card > 0 && t('errors.card', { n: e.card }), e.language && languageName(e.language)].filter(Boolean).join(', ')
  return (
    <p className="note error" role="alert">
      {where && `${where}: `}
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

export function CopyButton({ text, label, done }: { text: string; label: string; done: string }) {
  // Remembering the text, not a flag, so that the check mark goes away when the text changes.
  const [copied, setCopied] = useState('')
  const ok = copied === text
  return (
    <>
      <button
        type="button"
        className="copy"
        aria-label={label}
        title={ok ? done : label}
        onClick={() =>
          copyText(text).then(
            () => setCopied(text),
            () => {},
          )
        }
      >
        <svg viewBox="0 0 24 24" aria-hidden="true">
          {ok ? <path d="M5 13l4 4L19 7" /> : <path d="M9 9h11v11H9zM5 15H4V4h11v1" />}
        </svg>
      </button>
      <span className="sr-only" role="status">
        {ok && done}
      </span>
    </>
  )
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
  lang: string
  image?: string
  date?: EventDate
  selected?: boolean
  mark?: 'good' | 'bad'
  onClick?: () => void
}) {
  const { t, i18n } = useTranslation()
  const { text, lang, image, date, selected, mark, onClick } = props
  const [open, setOpen] = useState(false)
  const Tag = onClick ? 'button' : 'div'
  // Only revealed cards get a colour: it would give the era away.
  const style = date && ({ '--layer': `var(--s${stratum(date)})` } as CSSProperties)
  // The button to open the card is next to it, so that it never picks the card.
  return (
    <div className="card-box">
      <Tag
        className={['card', date && 'open', selected && 'selected', mark].filter(Boolean).join(' ')}
        style={style}
        onClick={onClick}
        aria-pressed={onClick ? !!selected : undefined}
      >
        <img className={image ? undefined : 'stock'} src={image || clock} alt="" draggable={false} />
        <span className="card-text" lang={lang}>{text}</span>
        {date && <span className="card-date">{formatDate(date, i18n.language)}</span>}
      </Tag>
      <button type="button" className="zoom" aria-label={t('card.open', { text })} title={t('card.enlarge')} onClick={() => setOpen(true)}>
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path d="M10.5 4a6.5 6.5 0 1 1 0 13 6.5 6.5 0 0 1 0-13zM15.5 15.5 20 20M10.5 8v5M8 10.5h5" />
        </svg>
      </button>
      {open && <CardView text={text} lang={lang} image={image} date={date} onClose={() => setOpen(false)} />}
    </div>
  )
}

/** A whole card, large: all of its text and the picture as it is. */
export function CardView(props: { text: string; lang: string; image?: string; date?: EventDate; onClose: () => void }) {
  const { t, i18n } = useTranslation()
  const { text, lang, image, date, onClose } = props
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    if (!dialog.current?.open) dialog.current?.showModal()
  }, [])
  return (
    <dialog
      ref={dialog}
      className="card-view"
      aria-label={t('card.title')}
      onClose={onClose}
      // A click on the dialog itself, not on what is in it, is a click beside the card.
      onClick={(e) => e.target === e.currentTarget && e.currentTarget.close()}
    >
      <div style={date && ({ '--layer': `var(--s${stratum(date)})` } as CSSProperties)}>
        {image && <img src={image} alt="" />}
        <p lang={lang}>{text}</p>
        {date && <span className="card-date">{formatDate(date, i18n.language)}</span>}
        <button type="button" className="button quiet" autoFocus onClick={() => dialog.current?.close()}>
          {t('card.close')}
        </button>
      </div>
    </dialog>
  )
}

/** Buttons to switch between the languages of a set. */
export function LanguageTabs(props: { languages: string[]; value: string; onChange: (l: string) => void; note?: (l: string) => string | false }) {
  const { t } = useTranslation()
  return (
    <div className="tabs" role="group" aria-label={t('cardLanguage')}>
      {props.languages.map((l) => (
        <button key={l} type="button" aria-pressed={l === props.value} onClick={() => props.onChange(l)}>
          {[languageName(l), props.note?.(l)].filter(Boolean).join(' · ')}
        </button>
      ))}
    </div>
  )
}
