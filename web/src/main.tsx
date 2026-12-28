import '@fontsource-variable/golos-text'
import '@fontsource-variable/alegreya'
import './i18n'
import './styles.css'
import { StrictMode, useCallback, useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { useTranslation } from 'react-i18next'
import { BrowserRouter, Link, Route, Routes, useNavigate } from 'react-router'
import { api, type Config } from './api'
import { setLanguage } from './i18n'
import { languageName, languages } from './languages'
import { Admin } from './pages/Admin'
import { CreateRoom } from './pages/CreateRoom'
import { Editor } from './pages/Editor'
import { Home } from './pages/Home'
import { Login } from './pages/Login'
import { MySets } from './pages/MySets'
import { Room } from './pages/Room'
import { AppContext, ErrorNote, useApp } from './ui'

function Header() {
  const { t, i18n } = useTranslation()
  const { config, reload } = useApp()
  const navigate = useNavigate()
  const user = config.user
  return (
    <header className="top">
      <Link to="/" className="logo" aria-label="Erastack">
        <img src="/icon.svg" alt="" width="28" height="28" />
        <span>Erastack</span>
      </Link>
      <nav>
        <Link to="/editor">{t('nav.editor')}</Link>
        {user && <Link to="/sets">{t('nav.sets')}</Link>}
        {user?.admin && <Link to="/admin">{t('nav.admin')}</Link>}
        {user ? (
          <button
            className="link"
            title={user.username}
            onClick={async () => {
              await api.logout().catch(() => {})
              await reload()
              navigate('/')
            }}
          >
            {t('nav.logout')}
          </button>
        ) : (
          <Link to="/login">{t('nav.login')}</Link>
        )}
        {languages
          .filter((l) => l !== i18n.language)
          .map((l) => (
            <button key={l} className="link lang" lang={l} onClick={() => setLanguage(l)}>
              {languageName(l)}
            </button>
          ))}
      </nav>
    </header>
  )
}

function App() {
  const { t } = useTranslation()
  const [config, setConfig] = useState<Config>()
  const [error, setError] = useState<unknown>()
  const reload = useCallback(async () => {
    try {
      setConfig(await api.config())
      setError(undefined)
    } catch (e) {
      setError(e)
    }
  }, [])
  useEffect(() => void reload(), [reload])

  if (!config) {
    return (
      <main className="page narrow">
        <ErrorNote error={error} />
        {error ? <button onClick={reload}>{t('retry')}</button> : <p className="muted">{t('loading')}</p>}
      </main>
    )
  }
  return (
    <AppContext value={{ config, reload }}>
      <Header />
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/login" element={<Login />} />
        <Route path="/create" element={<CreateRoom />} />
        <Route path="/room/:code" element={<Room />} />
        <Route path="/editor" element={<Editor />} />
        <Route path="/sets" element={<MySets />} />
        <Route path="/admin" element={<Admin />} />
        <Route
          path="*"
          element={
            <main className="page narrow">
              <h1>{t('notFound')}</h1>
              <Link to="/">{t('toHome')}</Link>
            </main>
          }
        />
      </Routes>
      <footer className="foot">
        <span>Erastack {config.version}</span>
        {' · '}
        {/* A new tab, so that nobody drops out of a game. */}
        <a href="https://dp9v.github.io" target="_blank" rel="noreferrer">
          {t('developedBy', { name: 'dp9v' })}
        </a>
      </footer>
    </AppContext>
  )
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <App />
    </BrowserRouter>
  </StrictMode>,
)
