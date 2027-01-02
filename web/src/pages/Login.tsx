import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Navigate, useSearchParams } from 'react-router'
import { api, ApiError } from '../api'
import { ErrorNote, Field, useApp, useTask } from '../ui'

const names: Record<string, string> = { github: 'GitHub', google: 'Google', yandex: 'Yandex', microsoft: 'Microsoft', facebook: 'Facebook' }

export function Login() {
  const { t } = useTranslation()
  const { config, reload } = useApp()
  const [params, setParams] = useSearchParams()
  const creating = params.has('new')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const { busy, error, run } = useTask()
  if (config.user) return <Navigate to="/sets" replace />

  const social = params.get('error')
  const submit = (e: FormEvent) => {
    e.preventDefault()
    run(async () => {
      await (creating ? api.register : api.login)(username.trim(), password)
      await reload()
    })
  }
  return (
    <main className="page narrow">
      <h1>{creating ? t('login.register') : t('login.login')}</h1>
      <p className="muted">{t('login.why')}</p>
      <ErrorNote error={error ?? (social ? new ApiError(social) : undefined)} />
      <form onSubmit={submit} className="stack">
        <Field label={t('login.username')} hint={creating && t('login.usernameHint')}>
          <input value={username} onChange={(e) => setUsername(e.target.value)} autoComplete="username" autoCapitalize="none" required />
        </Field>
        <Field label={t('login.password')} hint={creating && t('login.passwordHint')}>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete={creating ? 'new-password' : 'current-password'}
            required
          />
        </Field>
        <button className="button" disabled={busy}>
          {creating ? t('login.register') : t('login.login')}
        </button>
      </form>
      {config.providers.length > 0 && (
        <div className="stack social">
          {config.providers.map((p) => (
            <a key={p} className="button quiet" href={`/api/auth/${p}/start`}>
              {t('login.with', { name: names[p] ?? p })}
            </a>
          ))}
        </div>
      )}
      <button className="link" onClick={() => setParams(creating ? {} : { new: '1' }, { replace: true })}>
        {creating ? t('login.haveAccount') : t('login.noAccount')}
      </button>
    </main>
  )
}
