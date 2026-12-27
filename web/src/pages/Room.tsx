import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { ApiError, type RoomState } from '../api'
import { clock } from '../dates'
import { isLanguage, languageName, pickLanguage } from '../languages'
import { ErrorNote, Field, useTask } from '../ui'
import { useRoom, type Act } from '../useRoom'
import { Game } from './Game'

export function Room() {
  const code = (useParams().code ?? '').toUpperCase()
  return <RoomView key={code} code={code} />
}

function RoomView({ code }: { code: string }) {
  const { t, i18n } = useTranslation()
  const [cardLang, setCardLang] = useState(localStorage.getItem('erastack:cards'))
  const { state, online, gone, error, act, join } = useRoom(code)
  if (gone) {
    return (
      <main className="page narrow">
        <h1>{gone === 'room_not_found' ? t('room.gone') : t('room.cannotOpen')}</h1>
        {gone === 'room_not_found' ? <p>{t('room.goneHint')}</p> : <ErrorNote error={new ApiError(gone)} />}
        <Link className="button" to="/">
          {t('toHome')}
        </Link>
      </main>
    )
  }
  if (!state) return <main className="page narrow muted">{t('loading')}</main>
  const lang = pickLanguage(state.languages, cardLang, i18n.language)
  return (
    <main className="room">
      <div className="room-bar">
        <strong lang={isLanguage(lang) ? lang : undefined}>{state.title[lang]}</strong>
        <span className="code">{state.code}</span>
        <span className="muted">
          {[t('room.closes', { time: clock(state.closesAt) }), state.viewers > 0 && t('room.viewers', { count: state.viewers })]
            .filter(Boolean)
            .join(' · ')}
        </span>
        {state.languages.length > 1 && (
          <label className="card-lang">
            {t('cardLanguage')}
            <select
              value={lang}
              onChange={(e) => {
                localStorage.setItem('erastack:cards', e.target.value)
                setCardLang(e.target.value)
              }}
            >
              {state.languages.map((l) => (
                <option key={l} value={l}>
                  {languageName(l)}
                </option>
              ))}
            </select>
          </label>
        )}
      </div>
      {!online && (
        <p className="note" role="status">
          {t('room.reconnecting')}
        </p>
      )}
      <ErrorNote error={error} />
      {state.phase === 'lobby' ? <LobbyView state={state} act={act} join={join} /> : <Game state={state} act={act} lang={lang} />}
    </main>
  )
}

function LobbyView({ state, act, join }: { state: RoomState; act: Act; join: (name: string) => Promise<void> }) {
  const { t } = useTranslation()
  const [name, setName] = useState(localStorage.getItem('erastack:name') ?? '')
  const [copied, setCopied] = useState(false)
  const { busy, error, run } = useTask()
  const players = state.playerList
  const me = players.find((p) => p.id === state.you)
  const waiting = players.filter((p) => !p.ready && !p.host).length
  const link = `${location.origin}/room/${state.code}`
  return (
    <div className="page narrow">
      <section className="invite">
        <span className="muted">{t('room.code')}</span>
        <output className="big-code">{state.code}</output>
        <button
          className="button quiet"
          onClick={() =>
            navigator.clipboard?.writeText(link).then(
              () => setCopied(true),
              () => {},
            )
          }
        >
          {copied ? t('room.copied') : t('room.copy')}
        </button>
        <small className="muted">{link}</small>
      </section>
      {!me && players.length < state.maxPlayers && (
        <form
          className="stack join-form"
          onSubmit={(e) => {
            e.preventDefault()
            run(async () => {
              localStorage.setItem('erastack:name', name.trim())
              await join(name)
            })
          }}
        >
          <Field label={t('room.name')}>
            <input value={name} maxLength={20} onChange={(e) => setName(e.target.value)} required />
          </Field>
          <ErrorNote error={error} />
          <button className="button" disabled={busy}>
            {t('room.join')}
          </button>
        </form>
      )}
      {!me && players.length >= state.maxPlayers && <p className="note">{t('room.fullWatch')}</p>}
      <h2>
        {t('room.players')} <span className="muted">{`${players.length}/${state.maxPlayers}`}</span>
      </h2>
      <ul className="list">
        {players.map((p) => (
          <li key={p.id}>
            <div>
              <strong>{p.name}</strong>
              <span className="muted">
                {[p.host && t('room.host'), !p.connected ? t('room.offline') : !p.host && t(p.ready ? 'room.ready' : 'room.notReady')]
                  .filter(Boolean)
                  .join(' · ')}
              </span>
            </div>
            {state.isHost && p.id !== state.you && (
              <button className="link" onClick={() => act({ type: 'remove', playerId: p.id })}>
                {t('room.remove')}
              </button>
            )}
          </li>
        ))}
      </ul>
      {players.length === 0 && <p className="muted">{t('room.nobody')}</p>}
      <p className="muted">{t('room.rules', { count: state.cardsPerPlayer })}</p>
      <div className="row">
        {me && !me.host && (
          <button className={me.ready ? 'button quiet' : 'button big'} onClick={() => act({ type: 'ready', on: !me.ready })}>
            {me.ready ? t('room.unready') : t('room.imReady')}
          </button>
        )}
        {state.isHost && (
          <button className="button big" disabled={players.length < 2 || waiting > 0} onClick={() => act({ type: 'start' })}>
            {t('room.start')}
          </button>
        )}
        {me && (
          <button className="link" onClick={() => act({ type: 'leave' })}>
            {t('room.leave')}
          </button>
        )}
      </div>
      {state.isHost && (players.length < 2 || waiting > 0) && (
        <p className="muted">{players.length < 2 ? t('room.needTwo') : t('room.waiting', { count: waiting })}</p>
      )}
    </div>
  )
}
