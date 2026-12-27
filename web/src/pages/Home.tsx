import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router'
import { api } from '../api'
import { languageNames } from '../languages'
import { ErrorNote, useData, useText } from '../ui'

export function Home() {
  const { t } = useTranslation()
  const text = useText()
  const navigate = useNavigate()
  const [code, setCode] = useState('')
  const { data: rooms, error } = useData(api.rooms, 5000)
  return (
    <main>
      <section className="hero">
        <div className="hero-inner">
          <h1>{t('home.title')}</h1>
          <p>{t('home.lead')}</p>
          <div className="hero-actions">
            <Link className="button big" to="/create">
              {t('home.create')}
            </Link>
            <form
              className="join"
              onSubmit={(e) => {
                e.preventDefault()
                if (code.trim()) navigate(`/room/${code.trim().toUpperCase()}`)
              }}
            >
              <input
                aria-label={t('home.code')}
                placeholder={t('home.code')}
                value={code}
                maxLength={6}
                autoCapitalize="characters"
                autoComplete="off"
                spellCheck={false}
                onChange={(e) => setCode(e.target.value)}
              />
              <button>{t('home.join')}</button>
            </form>
          </div>
        </div>
        <div className="layers" aria-hidden="true">
          {[8, 6, 4, 2].map((n) => (
            <svg key={n} viewBox="0 0 1200 60" preserveAspectRatio="none" style={{ color: `var(--s${n})` }}>
              <path fill="currentColor" d="M0 22Q150 -6 300 20T600 18T900 22T1200 14V60H0Z" />
            </svg>
          ))}
        </div>
      </section>
      <section className="page">
        <h2>{t('home.publicRooms')}</h2>
        <ErrorNote error={error} />
        {rooms?.length === 0 && <p className="muted">{t('home.noRooms')}</p>}
        <ul className="list">
          {rooms?.map((r) => (
            <li key={r.code}>
              <div>
                <strong>{text(r, r.title)}</strong>
                <span className="muted">
                  {[t('home.seats', { n: r.players, max: r.maxPlayers }), languageNames(r.languages), t(`phase.${r.phase}`)].filter(Boolean).join(' · ')}
                </span>
              </div>
              <Link className="button" to={`/room/${r.code}`}>
                {r.phase === 'lobby' && r.players < r.maxPlayers ? t('home.join') : t('home.watch')}
              </Link>
            </li>
          ))}
        </ul>
      </section>
    </main>
  )
}
