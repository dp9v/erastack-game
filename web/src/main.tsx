import '@fontsource-variable/golos-text'
import '@fontsource-variable/alegreya'
import './i18n'
import './styles.css'
import { StrictMode, useCallback, useEffect, useRef, useState, useSyncExternalStore, type ReactNode } from 'react'
import { createRoot } from 'react-dom/client'
import { useTranslation } from 'react-i18next'
import { BrowserRouter, Link, NavLink, Route, Routes, useLocation, useNavigate } from 'react-router'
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

/** From this width the menu is a sidebar beside the page, open unless the visitor closes it. */
const wideScreen = matchMedia('(min-width: 1200px)')
const onWidthChange = (changed: () => void) => {
  wideScreen.addEventListener('change', changed)
  return () => wideScreen.removeEventListener('change', changed)
}

/** What the menu holds: who is logged in, and the pages. */
function MenuContent() {
  const { t } = useTranslation()
  const { config, reload } = useApp()
  const navigate = useNavigate()
  const user = config.user
  return (
    <>
      <div className="account-block">
        {user ? (
          <>
            <span title={user.username}>{user.username}</span>
            <button
              className="link"
              onClick={async () => {
                await api.logout().catch(() => {})
                await reload()
                navigate('/')
              }}
            >
              {t('nav.logout')}
            </button>
          </>
        ) : (
          <NavLink to="/login">{t('nav.login')}</NavLink>
        )}
      </div>
      <nav>
        <NavLink to="/editor">{t('nav.editor')}</NavLink>
        {user && <NavLink to="/sets">{t('nav.sets')}</NavLink>}
        {user?.admin && <NavLink to="/admin">{t('nav.admin')}</NavLink>}
      </nav>
    </>
  )
}

/** On a narrow screen the menu slides over the page. A modal dialog keeps the focus in it and closes on Escape. */
function Drawer({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => dialog.current?.showModal(), [])
  const close = () => dialog.current?.close()
  return (
    // A click beside the panel lands on the dialog itself, and one on a link inside it.
    <dialog
      id="menu"
      className="drawer"
      aria-label={t('nav.menu')}
      ref={dialog}
      onClose={onClose}
      onClick={(e) => {
        if (e.target === dialog.current || (e.target as Element).closest('a')) close()
      }}
    >
      <div>
        <button className="icon-button" aria-label={t('nav.close')} onClick={close}>
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M6 6l12 12M18 6L6 18" />
          </svg>
        </button>
        <MenuContent />
      </div>
    </dialog>
  )
}

/** The page with its header, and the menu beside or over it. */
function Frame({ children }: { children: ReactNode }) {
  const wide = useSyncExternalStore(onWidthChange, () => wideScreen.matches)
  const [sidebar, setSidebar] = useState(true)
  const [drawer, setDrawer] = useState(false)
  const { key } = useLocation()
  useEffect(() => setDrawer(false), [key, wide])
  const open = wide ? sidebar : drawer
  return (
    <>
      {!wide && drawer && <Drawer onClose={() => setDrawer(false)} />}
      <div className="content">
        <Header menuOpen={open} onMenu={() => (wide ? setSidebar(!sidebar) : setDrawer(!drawer))} />
        {children}
      </div>
      {wide && (
        <aside id="menu" className="sidebar" hidden={!sidebar}>
          <MenuContent />
        </aside>
      )}
    </>
  )
}

function Header({ menuOpen, onMenu }: { menuOpen: boolean; onMenu: () => void }) {
  const { t, i18n } = useTranslation()
  return (
    <header className="top">
      <Link to="/" className="logo" aria-label="Erastack">
        <img src="/icon.svg" alt="" width="28" height="28" />
        <span>Erastack</span>
      </Link>
      <div className="tools">
        <select aria-label={t('nav.language')} value={i18n.language} onChange={(e) => setLanguage(e.target.value)}>
          {languages.map((l) => (
            <option key={l} value={l} lang={l}>
              {languageName(l)}
            </option>
          ))}
        </select>
        <button className="icon-button" aria-label={t('nav.menu')} aria-expanded={menuOpen} aria-controls="menu" onClick={onMenu}>
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M4 7h16M4 12h16M4 17h16" />
          </svg>
        </button>
      </div>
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
      <Frame>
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
      </Frame>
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
