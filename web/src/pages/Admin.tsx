import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Navigate, useParams } from 'react-router'
import { api, type DeletionRequest, type SetInfo } from '../api'
import { adminSections } from '../admin'
import { calendar, clock } from '../dates'
import { reviewPrompt } from '../import'
import { languageNames, pickLanguage } from '../languages'
import { cardDate, download, readZip, type Draft, type DraftCard } from '../sets'
import { ErrorNote, EventCard, Field, LanguageTabs, useApp, useData, useTask, useText } from '../ui'
import { Prompt } from './Import'

const sections = { review: Review, sets: Sets, users: Users, deletions: Deletions, rooms: Rooms }

/** One section of the administration. The menu has the links to them. */
export function Admin() {
  const { t } = useTranslation()
  const { config } = useApp()
  const { section } = useParams()
  if (!config.user?.admin) return <Navigate to="/" replace />
  const name = adminSections.find((x) => x === section)
  if (!name) return <Navigate to={`/admin/${adminSections[0]}`} replace />
  const View = sections[name]
  return (
    <main className="page">
      <h1>{t(`admin.${name}`)}</h1>
      <View />
    </main>
  )
}

function Review() {
  const { t } = useTranslation()
  const { data, error, reload } = useData(api.admin.review, 15_000)
  // Answers are run here: the reload that follows replaces the item of a set that has a newer
  // version, and an error kept in the item would be lost with it.
  const task = useTask()
  const [answered, setAnswered] = useState<string>()
  const answer = (id: string, send: () => Promise<unknown>) => {
    setAnswered(id)
    task.run(() => send().finally(reload))
  }
  return (
    <>
      {/* A set that has left the list has no item to show its error in. */}
      <ErrorNote error={error ?? (data?.some((s) => s.id === answered) ? undefined : task.error)} />
      {data?.length === 0 && <p className="muted">{t('admin.noReview')}</p>}
      <ul className="list">
        {data?.map((s) => (
          <ReviewItem key={s.versionId} set={s} answer={answer} answering={task.busy} error={s.id === answered ? task.error : undefined} />
        ))}
      </ul>
    </>
  )
}

function ReviewItem(props: {
  set: SetInfo
  answer: (id: string, send: () => Promise<unknown>) => void
  answering: boolean
  error: unknown
}) {
  const { set, answer, answering } = props
  const { t, i18n } = useTranslation()
  const [cards, setCards] = useState<Draft>()
  const [shown, setShown] = useState({ cards: false, prompt: false })
  const [picked, setPicked] = useState<string>()
  const lang = picked ?? pickLanguage(set.languages, i18n.language)
  const [reason, setReason] = useState<string>()
  const { busy, error, run } = useTask()
  const toggle = (what: 'cards' | 'prompt') =>
    run(async () => {
      if (!cards) setCards(await readZip(await api.setZip(set.id, true)))
      setShown((s) => ({ ...s, [what]: !s[what] }))
    })
  return (
    <li className="set review">
      <div>
        <strong>{set.title[lang]}</strong>
        <span className="muted">
          {[t('by', { name: set.owner }), t('cards', { count: set.cards }), languageNames(set.languages), set.public && t('admin.update')].filter(Boolean).join(' · ')}
        </span>
        {set.description[lang] && <span>{set.description[lang]}</span>}
      </div>
      <span className="actions">
        <button className="link" disabled={busy} onClick={() => toggle('cards')}>
          {t(shown.cards ? 'admin.hideCards' : 'admin.showCards')}
        </button>
        <button className="link" disabled={busy} aria-expanded={shown.prompt} onClick={() => toggle('prompt')}>
          {t('admin.askAI')}
        </button>
        <button className="button" disabled={answering} onClick={() => answer(set.id, () => api.admin.approve(set.id, set.versionId))}>
          {t('admin.approve')}
        </button>
        <button className="button quiet" onClick={() => setReason(reason === undefined ? '' : undefined)}>
          {t('admin.reject')}
        </button>
      </span>
      <ErrorNote error={props.error ?? error} />
      {reason !== undefined && (
        <form
          className="stack wide"
          onSubmit={(e) => {
            e.preventDefault()
            answer(set.id, () => api.admin.reject(set.id, set.versionId, reason))
          }}
        >
          <Field label={t('admin.reason')}>
            <input value={reason} maxLength={500} autoFocus onChange={(e) => setReason(e.target.value)} />
          </Field>
          <button className="button" disabled={answering}>
            {t('admin.sendReject')}
          </button>
        </form>
      )}
      {cards && shown.prompt && (
        <div className="stack wide">
          <Prompt text={reviewPrompt(cards, i18n.language)} hint={t('admin.askAIHint')} />
        </div>
      )}
      {cards && shown.cards && (
        <div className="wide">
          {set.languages.length > 1 && <LanguageTabs languages={set.languages} value={lang} onChange={setPicked} />}
          <div className="preview">
            {cards.cards.map((c) => (
              <PreviewCard key={c.key} card={c} lang={lang} />
            ))}
          </div>
        </div>
      )}
    </li>
  )
}

function PreviewCard({ card, lang }: { card: DraftCard; lang: string }) {
  const [url] = useState(() => card.image && URL.createObjectURL(card.image))
  return <EventCard text={card.text[lang] ?? ''} lang={lang} image={url} date={cardDate(card) ?? undefined} />
}

function Sets() {
  const { t } = useTranslation()
  const text = useText()
  const { data, error, reload } = useData(api.admin.sets)
  const task = useTask()
  return (
    <>
      <ErrorNote error={error ?? task.error} />
      <ul className="list">
        {data?.map((s) => (
          <li key={s.id}>
            <div>
              <strong>{text(s, s.title)}</strong>
              <span className="muted">
                {[t('by', { name: s.owner }), t('cards', { count: s.cards }), t(s.public ? 'sets.public' : 'sets.private')].join(' · ')}
              </span>
            </div>
            <span className="actions">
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

function Users() {
  const { t, i18n } = useTranslation()
  const { config } = useApp()
  const { data, error, reload } = useData(api.admin.users)
  const [reset, setReset] = useState<{ id: string; password: string }>()
  const task = useTask()
  return (
    <>
      <ErrorNote error={error ?? task.error} />
      <ul className="list">
        {data?.map((u) => (
          <li key={u.id}>
            <div>
              <strong>{u.username}</strong>
              <span className="muted">
                {[u.admin && t('admin.isAdmin'), u.blocked && t('admin.blocked'), t('admin.since', { date: calendar(u.createdAt, i18n.language) })]
                  .filter(Boolean)
                  .join(' · ')}
              </span>
              {reset?.id === u.id && (
                <span className="note">
                  {t('admin.newPassword')} <code>{reset.password}</code>
                </span>
              )}
            </div>
            {u.id !== config.user?.id && (
              <span className="actions">
                <button
                  className="link"
                  onClick={() =>
                    confirm(t('admin.resetSure', { name: u.username })) &&
                    task.run(async () => setReset({ id: u.id, ...(await api.admin.resetPassword(u.id)) }))
                  }
                >
                  {t('admin.reset')}
                </button>
                <button className="link danger" onClick={() => task.run(() => api.admin.block(u.id, !u.blocked).then(reload))}>
                  {u.blocked ? t('admin.unblock') : t('admin.block')}
                </button>
                <button
                  className="link danger"
                  disabled={task.busy}
                  onClick={() => confirm(t('admin.deleteSure', { name: u.username })) && task.run(() => api.admin.deleteUser(u.id).then(reload))}
                >
                  {t('admin.delete')}
                </button>
              </span>
            )}
          </li>
        ))}
      </ul>
    </>
  )
}

function Deletions() {
  const { t } = useTranslation()
  const { data, error, reload } = useData(api.admin.deletions, 15_000)
  // Kept here, because a refused request can have left the list.
  const task = useTask()
  const approve = (id: string, keep: string[]) => task.run(() => api.admin.approveDeletion(id, keep).finally(reload))
  return (
    <>
      <ErrorNote error={error ?? task.error} />
      {data?.length === 0 && <p className="muted">{t('admin.noDeletions')}</p>}
      <ul className="list">
        {data?.map((r) => (
          <DeletionItem key={r.user.id} request={r} busy={task.busy} approve={approve} />
        ))}
      </ul>
    </>
  )
}

function DeletionItem({ request, busy, approve }: { request: DeletionRequest; busy: boolean; approve: (id: string, keep: string[]) => void }) {
  const { t, i18n } = useTranslation()
  const text = useText()
  const [picked, setPicked] = useState<string[]>([])
  const { user, sets } = request
  // A set can have been removed since it was ticked.
  const keep = sets.map((s) => s.id).filter((id) => picked.includes(id))
  return (
    <li>
      <div>
        <strong>{user.username}</strong>
        <span className="muted">{t('admin.asked', { date: calendar(user.deleteRequestedAt!, i18n.language) })}</span>
      </div>
      <span className="actions">
        <button
          className="link danger"
          disabled={busy}
          onClick={() => confirm(t('admin.approveDeletionSure', { name: user.username })) && approve(user.id, keep)}
        >
          {t('admin.approveDeletion')}
        </button>
      </span>
      {sets.length > 0 && (
        <fieldset className="wide">
          <legend>{t('admin.keepSets')}</legend>
          {sets.map((s) => (
            <label key={s.id} className="check">
              <input
                type="checkbox"
                checked={picked.includes(s.id)}
                onChange={(e) => setPicked(e.target.checked ? [...picked, s.id] : picked.filter((id) => id !== s.id))}
              />
              {text(s, s.title)}
            </label>
          ))}
        </fieldset>
      )}
    </li>
  )
}

function Rooms() {
  const { t } = useTranslation()
  const text = useText()
  const { data, error, reload } = useData(api.admin.rooms, 10_000)
  const task = useTask()
  return (
    <>
      <ErrorNote error={error ?? task.error} />
      {data?.length === 0 && <p className="muted">{t('admin.noRooms')}</p>}
      <ul className="list">
        {data?.map((r) => (
          <li key={r.code}>
            <div>
              <strong>
                {r.code} {text(r, r.title)}
              </strong>
              <span className="muted">
                {[
                  t('home.seats', { n: r.players, max: r.maxPlayers }),
                  t(`phase.${r.phase}`),
                  t(r.public ? 'create.public' : 'create.private'),
                  t('room.closes', { time: clock(r.closesAt) }),
                ].join(' · ')}
              </span>
            </div>
            <span className="actions">
              <button className="button quiet" disabled={task.busy} onClick={() => task.run(() => api.admin.extend(r.code).then(reload))}>
                {t('admin.extend')}
              </button>
              <button
                className="link danger"
                disabled={task.busy}
                onClick={() => confirm(t('admin.closeSure', { code: r.code })) && task.run(() => api.admin.close(r.code).then(reload))}
              >
                {t('admin.close')}
              </button>
            </span>
          </li>
        ))}
      </ul>
    </>
  )
}
