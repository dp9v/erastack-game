import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, Navigate, useNavigate } from 'react-router'
import { api, ApiError, type SetInfo } from '../api'
import { calendar } from '../dates'
import { languageNames } from '../languages'
import { download, isUsed, loadDraft, readZip, storeDraft } from '../sets'
import { ErrorNote, Field, useApp, useData, useTask, useText } from '../ui'

export function MySets() {
  const { t } = useTranslation()
  const { config } = useApp()
  if (!config.user) return <Navigate to="/login" replace />
  return (
    <main className="page">
      <h1>{t('sets.title')}</h1>
      <p className="muted">{t('sets.lead')}</p>
      <SetList />
      <Link className="button" to="/editor">
        {t('sets.make')}
      </Link>
      {config.user.hasPassword && <Password username={config.user.username} />}
      {!config.user.admin && <Deletion requestedAt={config.user.deleteRequestedAt} />}
    </main>
  )
}

function Password({ username }: { username: string }) {
  const { t } = useTranslation()
  const [oldPassword, setOld] = useState('')
  const [newPassword, setNew] = useState('')
  const [repeated, setRepeated] = useState('')
  const [done, setDone] = useState(false)
  const task = useTask()

  const submit = (e: FormEvent) => {
    e.preventDefault()
    setDone(false)
    task.run(async () => {
      // Without email, a mistyped new password can only be reset by the administrator.
      if (newPassword !== repeated) throw new ApiError('password_mismatch')
      await api.changePassword(oldPassword, newPassword)
      setOld('')
      setNew('')
      setRepeated('')
      setDone(true)
    })
  }
  return (
    <details className="account">
      <summary>{t('account.password')}</summary>
      <form onSubmit={submit} className="stack">
        {/* Tells password managers whose password this is. */}
        <input type="text" value={username} autoComplete="username" readOnly hidden />
        <Field label={t('account.old')}>
          <input type="password" value={oldPassword} onChange={(e) => setOld(e.target.value)} autoComplete="current-password" required />
        </Field>
        <Field label={t('account.new')} hint={t('login.passwordHint')}>
          <input type="password" value={newPassword} onChange={(e) => setNew(e.target.value)} autoComplete="new-password" required />
        </Field>
        <Field label={t('account.repeat')}>
          <input type="password" value={repeated} onChange={(e) => setRepeated(e.target.value)} autoComplete="new-password" required />
        </Field>
        <ErrorNote error={task.error} />
        {done && (
          <p className="note" role="status">
            {t('account.done')}
          </p>
        )}
        <button className="button" disabled={task.busy}>
          {t('account.change')}
        </button>
      </form>
    </details>
  )
}

/** Asks the administrator to delete the account, or takes that back. */
function Deletion({ requestedAt }: { requestedAt?: string }) {
  const { t, i18n } = useTranslation()
  const { reload } = useApp()
  const task = useTask()
  const send = (f: () => Promise<unknown>) => task.run(() => f().then(reload))
  return (
    <section className="account">
      {requestedAt ? (
        <>
          <p className="note" role="status">
            {t('account.deletionAsked', { date: calendar(requestedAt, i18n.language) })}
          </p>
          <button className="button quiet" disabled={task.busy} onClick={() => send(api.cancelDeletion)}>
            {t('account.cancelDeletion')}
          </button>
        </>
      ) : (
        <button className="link danger" disabled={task.busy} onClick={() => confirm(t('account.deleteSure')) && send(api.requestDeletion)}>
          {t('account.delete')}
        </button>
      )}
      <ErrorNote error={task.error} />
    </section>
  )
}

function status(s: SetInfo): string[] {
  const out = [s.public ? 'public' : 'private']
  if (s.pending) out.push('pending')
  if (s.rejected) out.push('rejected')
  if (s.public && !s.publicCurrent && !s.pending) out.push('changed')
  if (s.pending && !s.pendingCurrent) out.push('newer')
  return out
}

function SetList() {
  const { t, i18n } = useTranslation()
  const text = useText()
  const navigate = useNavigate()
  const { config } = useApp()
  const { data, error, reload } = useData(api.mySets)
  const task = useTask()

  const edit = (s: SetInfo) =>
    task.run(async () => {
      const current = await loadDraft()
      const other = current && current.setId !== s.id && isUsed(current)
      if (other && !confirm(t('editor.replaceSure'))) return
      await storeDraft({ ...(await readZip(await api.setZip(s.id))), setId: s.id })
      navigate('/editor')
    })

  return (
    <>
      <ErrorNote error={error ?? task.error} />
      {data && !config.user?.admin && (
        <p className="muted">{t('sets.privateUsed', { n: data.filter((s) => !s.public).length, max: config.limits.privateSets })}</p>
      )}
      {data?.length === 0 && <p className="note">{t('sets.empty')}</p>}
      <ul className="list">
        {data?.map((s) => (
          <li key={s.id} className="set">
            <div>
              <strong>{text(s, s.title)}</strong>
              <span className="muted">{[t('cards', { count: s.cards }), languageNames(s.languages)].filter(Boolean).join(' · ')}</span>
              <span className="tags">
                {status(s).map((x) => (
                  <span key={x} className={`tag ${x}`}>
                    {t(`sets.${x}`)}
                  </span>
                ))}
              </span>
              {s.rejectReason && <span>{t('sets.reason', { reason: s.rejectReason })}</span>}
              {s.deletesAt && (
                <span className="muted">{t(s.pending ? 'sets.deletesPending' : 'sets.deletes', { date: calendar(s.deletesAt, i18n.language) })}</span>
              )}
            </div>
            <span className="actions">
              <Link to={`/create?set=${s.id}`}>{t('sets.play')}</Link>
              {!s.publicCurrent && !s.pendingCurrent && (
                <button className="link" disabled={task.busy} onClick={() => task.run(() => api.publishSet(s.id).then(reload))}>
                  {t('sets.publish')}
                </button>
              )}
              <button className="link" disabled={task.busy} onClick={() => edit(s)}>
                {t('sets.edit')}
              </button>
              <button className="link" onClick={() => task.run(async () => download(await api.setZip(s.id), `${text(s, s.title)}.zip`))}>
                {t('sets.download')}
              </button>
              <button
                className="link danger"
                onClick={() => confirm(t('sets.deleteSure', { title: text(s, s.title) })) && task.run(() => api.deleteSet(s.id).then(reload))}
              >
                {t('sets.delete')}
              </button>
            </span>
          </li>
        ))}
      </ul>
    </>
  )
}
