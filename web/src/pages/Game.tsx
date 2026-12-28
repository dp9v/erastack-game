import { Fragment, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import type { Move, RoomState } from '../api'
import { formatDate } from '../dates'
import { CardView, EventCard } from '../ui'
import type { Act } from '../useRoom'
import { HandOver } from './HandOver'

/** lang is the language of the cards, which every player picks separately. */
export function Game({ state, act, lang }: { state: RoomState; act: Act; lang: string }) {
  const { t } = useTranslation()
  const [picked, setPicked] = useState('')
  const rail = useRef<HTMLDivElement>(null)
  const { timeline, hand, moves, playerList: players } = state
  const image = (name?: string) => name && `/api/rooms/${state.code}/images/${name}`

  const playing = state.phase === 'playing'
  const myTurn = playing && state.turn === state.you && !!state.you && !state.paused
  const current = players.find((p) => p.id === state.turn)
  const last = moves.at(-1)
  const card = hand.find((c) => c.id === picked)
  const placing = myTurn && !!card

  // Show where the last card went, or where it belonged.
  useEffect(() => {
    const el = rail.current?.querySelector<HTMLElement>('[data-focus]')
    if (!el || !rail.current) return
    const smooth = !matchMedia('(prefers-reduced-motion: reduce)').matches
    rail.current.scrollTo({ left: el.offsetLeft - (rail.current.clientWidth - el.offsetWidth) / 2, behavior: smooth ? 'smooth' : 'auto' })
  }, [moves.length])

  const place = (slot: number) => {
    act({ type: 'place', cardId: picked, slot })
    setPicked('')
  }

  const status = !playing
    ? t('game.over')
    : state.paused
      ? t('game.paused')
      : myTurn
        ? card
          ? t('game.pickSlot')
          : t('game.yourTurn')
        : t('game.turnOf', { name: current?.name })

  const slot = (i: number) => {
    const missed = last && !last.correct && last.index === i
    return (
      <button
        className={`slot${missed ? ' missed' : ''}`}
        data-focus={missed || undefined}
        disabled={!placing}
        onClick={() => place(i)}
        aria-label={
          i === 0 ? t('game.slotFirst') : i === timeline.length ? t('game.slotLast') : t('game.slotBetween', { a: timeline[i - 1]!.text[lang], b: timeline[i]!.text[lang] })
        }
      >
        <span aria-hidden="true">+</span>
      </button>
    )
  }

  return (
    <div className="game">
      <ol className="players">
        {players.map((p) => (
          <li key={p.id} className={[p.id === state.turn && 'active', !p.connected && 'off'].filter(Boolean).join(' ')}>
            <span className="name">
              {p.name}
              {p.id === state.you && ` (${t('game.you')})`}
            </span>
            <span className="count">{t('cards', { count: p.cards })}</span>
            {!p.connected && <span className="count">{t('room.offline')}</span>}
          </li>
        ))}
      </ol>

      {state.phase === 'finished' && <Result state={state} act={act} />}
      {last && <LastMove key={last.card.id} move={last} state={state} lang={lang} image={image(last.card.image)} />}

      <p className={`status${myTurn ? ' mine' : ''}`} role="status">
        {status}
      </p>

      <div className={`rail${placing ? ' placing' : ''}`} ref={rail} tabIndex={0} aria-label={t('game.timeline')}>
        <div className="rail-inner">
          {timeline.map((c, i) => {
            const fresh = last?.correct && last.card.id === c.id
            return (
              <Fragment key={c.id}>
                {slot(i)}
                <div className={`stop${fresh ? ' fresh' : ''}`} data-focus={fresh || undefined}>
                  {fresh && <i className="burst" aria-hidden="true" />}
                  <EventCard text={c.text[lang]!} lang={lang} image={image(c.image)} date={c.date} mark={fresh ? 'good' : undefined} />
                </div>
              </Fragment>
            )
          })}
          {slot(timeline.length)}
        </div>
      </div>

      {playing && state.you && (
        <section className="hand" aria-label={t('game.hand')}>
          {hand.map((c) => (
            <EventCard
              key={c.id}
              text={c.text[lang]!}
              lang={lang}
              image={image(c.image)}
              selected={c.id === picked}
              onClick={() => setPicked(c.id === picked ? '' : c.id)}
            />
          ))}
          {hand.length === 0 && <p>{t('game.handEmpty')}</p>}
        </section>
      )}
      {playing && !state.you && <p className="muted center">{t('game.watching')}</p>}

      <div className="below">
        <span className="muted">{t('game.deck', { count: state.deck })}</span>
        {state.isHost && <HostControls state={state} act={act} />}
        <details>
          <summary>{t('game.log')}</summary>
          <Log moves={moves} lang={lang} />
        </details>
      </div>
    </div>
  )
}

function LastMove({ move, state, image, lang }: { move: Move; state: RoomState; image?: string; lang: string }) {
  const { t, i18n } = useTranslation()
  const line = state.timeline
  const before = line[move.index - 1]
  const after = line[move.index]
  const where = before && after ? 'between' : after ? 'before' : 'after'
  const [open, setOpen] = useState(false)
  return (
    <section className={`last ${move.correct ? 'good' : 'bad'}`} aria-live="polite">
      {image && (
        <button type="button" className="thumb" aria-label={t('card.open', { text: move.card.text[lang] })} title={t('card.enlarge')} onClick={() => setOpen(true)}>
          <img src={image} alt="" />
        </button>
      )}
      {open && <CardView text={move.card.text[lang]!} lang={lang} image={image} date={move.card.date} onClose={() => setOpen(false)} />}
      <div>
        <strong>{t(move.correct ? 'game.correct' : 'game.wrong', { name: move.player })}</strong>
        <span>
          {move.card.text[lang]} <b>{formatDate(move.card.date, i18n.language)}</b>
        </span>
        {!move.correct && <span className="muted">{t(`game.belongs.${where}`, { a: before?.text[lang], b: after?.text[lang] })}</span>}
      </div>
    </section>
  )
}

function Result({ state, act }: { state: RoomState; act: Act }) {
  const { t } = useTranslation()
  const names = state.playerList.filter((p) => state.winners.includes(p.id)).map((p) => p.name)
  return (
    <section className="result">
      <h1>{names.length ? t('game.winner', { count: names.length, names: names.join(', ') }) : t('game.noWinner')}</h1>
      {state.isHost ? (
        <button className="button big" onClick={() => act({ type: 'again' })}>
          {t('game.again')}
        </button>
      ) : (
        <p>{t('game.waitHost')}</p>
      )}
      <Link to="/">{t('toHome')}</Link>
    </section>
  )
}

function HostControls({ state, act }: { state: RoomState; act: Act }) {
  const { t } = useTranslation()
  const playing = state.phase === 'playing'
  return (
    <details>
      <summary>{t('game.manage')}</summary>
      <div className="stack">
        {playing && (
          <button className="button quiet" onClick={() => act({ type: 'pause', on: !state.paused })}>
            {state.paused ? t('game.resume') : t('game.pause')}
          </button>
        )}
        <ul className="list">
          {state.playerList.map((p) => (
            <li key={p.id}>
              <strong>{p.name}</strong>
              <span className="actions">
                {p.id !== state.you && <HandOver player={p} act={act} />}
                {playing && !p.connected && p.id === state.turn && !state.paused && (
                  <button className="link" onClick={() => act({ type: 'skip', playerId: p.id })}>
                    {t('game.skip')}
                  </button>
                )}
                {playing && p.id !== state.you && (
                  <button
                    className="link"
                    onClick={() => confirm(t('game.removeSure', { name: p.name })) && act({ type: 'remove', playerId: p.id })}
                  >
                    {t('room.remove')}
                  </button>
                )}
              </span>
            </li>
          ))}
        </ul>
      </div>
    </details>
  )
}

function Log({ moves, lang }: { moves: Move[]; lang: string }) {
  const { t, i18n } = useTranslation()
  if (!moves.length) return <p className="muted">{t('game.logEmpty')}</p>
  return (
    <ol className="log" reversed>
      {moves.toReversed().map((m) => (
        <li key={m.card.id} className={m.correct ? 'good' : 'bad'}>
          <b>{m.player}</b> {m.correct ? '✓' : '✗'} {m.card.text[lang]}, {formatDate(m.card.date, i18n.language)}
        </li>
      ))}
    </ol>
  )
}
