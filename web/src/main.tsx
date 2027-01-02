import '@fontsource-variable/golos-text'
import '@fontsource-variable/alegreya'
import './i18n'
import './styles.css'
import { StrictMode, useCallback, useEffect, useRef, useState, useSyncExternalStore, type ReactNode } from 'react'
import { createRoot } from 'react-dom/client'
import { useTranslation } from 'react-i18next'
import { BrowserRouter, Link, NavLink, Route, Routes, useLocation, useNavigate } from 'react-router'
import { adminSections } from './admin'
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

/** Line icons of the menu, in a 24 by 24 box. */
const icons = {
  close: 'M6 6l12 12M18 6L6 18',
  menu: 'M5 4h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2zM15 4v16',
  chevron: 'M9 6l6 6-6 6',
  updown: 'M8 9l4-4 4 4M8 15l4 4 4-4',
  guest: 'M12 4a4 4 0 1 0 0 8a4 4 0 1 0 0-8M4 21c0-4 3.5-6 8-6s8 2 8 6',
  logout: 'M10 4H5v16h5M9 12h11M16 8l4 4-4 4',
  editor: 'M4 20l1-5L16 4l4 4L9 19z',
  sets: 'M6 8h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-9a2 2 0 0 1 2-2zM8 4h10a2 2 0 0 1 2 2v11',
  admin: 'M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z',
  language: 'M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18M3 12h18M12 3c5 5 5 13 0 18M12 3c-5 5-5 13 0 18',
}

function Icon({ name }: { name: keyof typeof icons }) {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path d={icons[name]} />
    </svg>
  )
}

/** Who is logged in. A click opens the actions of the account. */
function UserBlock({ user }: { user: NonNullable<Config['user']> }) {
  const { t } = useTranslation()
  const { reload } = useApp()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const block = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!open) return
    const onPointer = (e: PointerEvent) => {
      if (!block.current?.contains(e.target as Node)) setOpen(false)
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return
      // Escape closes only this list, not the whole menu on a narrow screen.
      e.preventDefault()
      setOpen(false)
      block.current?.querySelector('button')?.focus()
    }
    document.addEventListener('pointerdown', onPointer)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('pointerdown', onPointer)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])
  return (
    <div className="user-block" ref={block}>
      <button className="user-button" aria-expanded={open} onClick={() => setOpen(!open)}>
        <span className="avatar" aria-hidden="true">
          {[...user.username][0]?.toUpperCase()}
        </span>
        <span className="user-name">
          <b title={user.username}>{user.username}</b>
          <small>{t(user.admin ? 'nav.administrator' : 'nav.player')}</small>
        </span>
        <Icon name="updown" />
      </button>
      {open && (
        <div className="user-actions">
          <button
            className="menu-item"
            onClick={async () => {
              await api.logout().catch(() => {})
              await reload()
              navigate('/')
            }}
          >
            <Icon name="logout" />
            {t('nav.logout')}
          </button>
        </div>
      )}
    </div>
  )
}

/** In place of the account: a visitor can play as a guest, or get an account. */
function GuestBlock() {
  const { t } = useTranslation()
  return (
    <>
      <div className="guest">
        <span className="avatar">
          <Icon name="guest" />
        </span>
        <b>{t('nav.guest')}</b>
      </div>
      <div className="guest-actions">
        <Link className="button" to="/login">
          {t('nav.login')}
        </Link>
        <Link className="button quiet" to="/login?new=1">
          {t('nav.register')}
        </Link>
      </div>
    </>
  )
}

function MenuLink({ to, icon, children }: { to: string; icon: keyof typeof icons; children: ReactNode }) {
  return (
    <NavLink to={to} className={({ isActive }) => (isActive ? 'menu-item active' : 'menu-item')}>
      <Icon name={icon} />
      {children}
    </NavLink>
  )
}

/** The sections of the administration. The list is open at first on their pages. */
function AdminMenu() {
  const { t } = useTranslation()
  const { pathname } = useLocation()
  const [open, setOpen] = useState(pathname.startsWith('/admin'))
  return (
    <div>
      <button className="menu-item" aria-expanded={open} aria-controls="admin-menu" onClick={() => setOpen(!open)}>
        <Icon name="admin" />
        <span>{t('nav.admin')}</span>
        <Icon name="chevron" />
      </button>
      <div id="admin-menu" className="submenu" hidden={!open}>
        {adminSections.map((x) => (
          <NavLink key={x} to={`/admin/${x}`} className={({ isActive }) => (isActive ? 'menu-item active' : 'menu-item')}>
            {t(`admin.${x}`)}
          </NavLink>
        ))}
      </div>
    </div>
  )
}

/** What the menu holds: who is logged in, the pages, the interface language and the build. */
function MenuContent() {
  const { t, i18n } = useTranslation()
  const { config } = useApp()
  const user = config.user
  return (
    <>
      <div className="menu-top">
        {user ? (
          <UserBlock user={user} />
        ) : (
          <GuestBlock />
        )}
      </div>
      <nav>
        <MenuLink to="/editor" icon="editor">
          {t('nav.editor')}
        </MenuLink>
        {user && (
          <MenuLink to="/sets" icon="sets">
            {t('nav.sets')}
          </MenuLink>
        )}
        {user?.admin && <AdminMenu />}
      </nav>
      <div className="menu-language">
        <Icon name="language" />
        <select aria-label={t('nav.language')} value={i18n.language} onChange={(e) => setLanguage(e.target.value)}>
          {languages.map((l) => (
            <option key={l} value={l} lang={l}>
              {languageName(l)}
            </option>
          ))}
        </select>
      </div>
      <div className="about">
        <div>Erastack {config.version}</div>
        {/* A new tab, so that nobody drops out of a game. */}
        <a href="https://dp9v.github.io" target="_blank" rel="noreferrer">
          {t('developedBy', { name: 'dp9v' })}
        </a>
      </div>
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
          <Icon name="close" />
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
  const { t } = useTranslation()
  return (
    <header className="top">
      <Link to="/" className="logo" aria-label="Erastack">
        <img src="/icon.svg" alt="" width="28" height="28" />
        <span>Erastack</span>
      </Link>
      <button className="icon-button" aria-label={t('nav.menu')} aria-expanded={menuOpen} aria-controls="menu" onClick={onMenu}>
        <Icon name="menu" />
      </button>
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
          <Route path="/admin/:section?" element={<Admin />} />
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
