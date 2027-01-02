import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router'
import { api, ApiError } from '../api'
import { formatDate, monthNames } from '../dates'
import { languageName, languages, pickLanguage } from '../languages'
import {
  addLanguage,
  cardDate,
  checkDraft,
  download,
  emptyCard,
  emptyDraft,
  isUsed,
  loadDraft,
  missing,
  readZip,
  removeLanguage,
  renameLanguage,
  shrinkImage,
  storeDraft,
  writeZip,
  type Draft,
  type DraftCard,
} from '../sets'
import { ErrorNote, Field, LanguageTabs, useApp, useTask } from '../ui'
import { ImportTools } from './Import'

export function Editor() {
  const { t, i18n } = useTranslation()
  const { config } = useApp()
  const navigate = useNavigate()
  const [draft, setDraft] = useState<Draft>()
  const [picked, setPicked] = useState<string>()
  const [unsaved, setUnsaved] = useState<unknown>()
  const { busy, error, run } = useTask()
  const autosave = useRef<number>(undefined)

  useEffect(() => {
    loadDraft().then((d) => setDraft(d ?? emptyDraft(i18n.language)))
    // eslint-disable-next-line react-hooks/exhaustive-deps -- only on opening
  }, [])
  useEffect(() => {
    if (!draft) return
    autosave.current = window.setTimeout(() => {
      storeDraft(draft).then(
        () => setUnsaved(undefined),
        () => setUnsaved(new ApiError('draft_not_kept')),
      )
    }, 400)
    return () => clearTimeout(autosave.current)
  }, [draft])

  if (!draft) return <main className="page muted">{t('loading')}</main>

  const change = (part: Partial<Draft>) => setDraft({ ...draft, ...part })
  const changeCard = (key: string, part: Partial<DraftCard>) =>
    setDraft((d) => d && { ...d, cards: d.cards.map((c) => (c.key === key ? { ...c, ...part } : c)) })
  const lang = pickLanguage(draft.languages, picked ?? null, i18n.language)
  const free = languages.filter((l) => !draft.languages.includes(l))
  const replace = (d: Draft) => (!isUsed(draft) || confirm(t('editor.replaceSure'))) && setDraft(d)

  const pack = async () => {
    const problem = checkDraft(draft, config.limits.cards)
    if (problem) throw problem
    const zip = await writeZip(draft)
    if (zip.size > config.limits.zipBytes) throw new ApiError('zip_too_large')
    return zip
  }

  return (
    <main className="page">
      <h1>{t('editor.title')}</h1>
      <p className="muted">{t('editor.lead')}</p>
      <div className="row">
        <button className="button quiet" onClick={() => replace(emptyDraft(i18n.language))}>
          {t('editor.new')}
        </button>
        <label className="button quiet file">
          {t('editor.open')}
          <input
            type="file"
            accept=".zip,application/zip"
            onChange={(e) => {
              const file = e.target.files?.[0]
              e.target.value = ''
              if (file) run(async () => replace(await readZip(file)))
            }}
          />
        </label>
      </div>
      {draft.setId && <p className="note">{t('editor.editingSaved')}</p>}
      <h2>{t('editor.languages')}</h2>
      <p className="muted">{t('editor.languagesHint')}</p>
      <LanguageTabs
        languages={draft.languages}
        value={lang}
        onChange={setPicked}
        note={(l) => draft.languages.length > 1 && missing(draft, l) > 0 && t('editor.missing', { count: missing(draft, l) })}
      />
      <div className="row">
        {free.length > 0 && (
          <label className="inline">
            {t('editor.textsAreIn')}
            <select
              value={lang}
              onChange={(e) => {
                setDraft(renameLanguage(draft, lang, e.target.value))
                setPicked(e.target.value)
              }}
            >
              {[lang, ...free].map((l) => (
                <option key={l} value={l}>
                  {languageName(l)}
                </option>
              ))}
            </select>
          </label>
        )}
        {free.map((l) => (
          <button
            key={l}
            className="button quiet"
            onClick={() => {
              setDraft(addLanguage(draft, l))
              setPicked(l)
            }}
          >
            {t('editor.addLanguage', { language: languageName(l) })}
          </button>
        ))}
        {draft.languages.length > 1 && (
          <button
            className="link danger"
            onClick={() => confirm(t('editor.removeLanguageSure', { language: languageName(lang) })) && setDraft(removeLanguage(draft, lang))}
          >
            {t('editor.removeLanguage', { language: languageName(lang) })}
          </button>
        )}
      </div>
      <div className="stack set-fields">
        <Field label={t('editor.name')}>
          <input value={draft.title[lang] ?? ''} maxLength={100} onChange={(e) => change({ title: { ...draft.title, [lang]: e.target.value } })} />
        </Field>
        <Field label={t('editor.description')}>
          <textarea
            value={draft.description[lang] ?? ''}
            maxLength={1000}
            rows={2}
            onChange={(e) => change({ description: { ...draft.description, [lang]: e.target.value } })}
          />
        </Field>
      </div>
      <ImportTools
        draft={draft}
        lang={lang}
        change={(d, l) => {
          setDraft(d)
          if (l) setPicked(l)
        }}
      />
      <h2>{t('cards', { count: draft.cards.length })}</h2>
      <ol className="edit-cards">
        {draft.cards.map((c, i) => (
          <CardEditor
            key={c.key}
            n={i + 1}
            card={c}
            lang={lang}
            original={draft.languages.find((l) => l !== lang && c.text[l]?.trim())}
            change={(part) => changeCard(c.key, part)}
            remove={() => change({ cards: draft.cards.filter((x) => x !== c) })}
          />
        ))}
      </ol>
      <button
        className="button quiet"
        disabled={draft.cards.length >= config.limits.cards}
        onClick={() => change({ cards: [...draft.cards, emptyCard()] })}
      >
        {t('editor.add')}
      </button>
      <div className="save-bar">
        <ErrorNote error={error ?? unsaved} />
        <button className="button" disabled={busy} onClick={() => run(async () => download(await pack(), `${draft.title[lang]}.zip`))}>
          {t('editor.download')}
        </button>
        {config.user ? (
          <button
            className="button"
            disabled={busy}
            onClick={() =>
              run(async () => {
                const { id } = await api.saveSet(await pack(), draft.setId)
                // A delayed save of the draft without the id must not come after this one.
                clearTimeout(autosave.current)
                await storeDraft({ ...draft, setId: id })
                navigate('/sets')
              })
            }
          >
            {draft.setId ? t('editor.saveChanges') : t('editor.save')}
          </button>
        ) : (
          <Link to="/login">{t('editor.loginToSave')}</Link>
        )}
      </div>
    </main>
  )
}

const isWritten = (c: DraftCard) => Object.values(c.text).some((x) => x.trim())

function usePreview(blob?: Blob) {
  const [url, setUrl] = useState<string>()
  useEffect(() => {
    if (!blob) return setUrl(undefined)
    const u = URL.createObjectURL(blob)
    setUrl(u)
    return () => URL.revokeObjectURL(u)
  }, [blob])
  return url
}

function CardEditor(props: {
  n: number
  card: DraftCard
  lang: string
  /** Another language that has this text, shown to translate from. */
  original?: string
  change: (part: Partial<DraftCard>) => void
  remove: () => void
}) {
  const { t, i18n } = useTranslation()
  const { n, card, lang, original, change, remove } = props
  const text = card.text[lang] ?? ''
  const preview = usePreview(card.image)
  const fresh = useRef(!isWritten(card) && n > 1)
  const { busy, error, run } = useTask()
  const date = cardDate(card)
  return (
    <li className="edit-card">
      <span className="n">{n}</span>
      <div className="stack">
        <textarea
          aria-label={t('editor.event')}
          placeholder={t('editor.event')}
          value={text}
          lang={lang}
          maxLength={300}
          rows={2}
          autoFocus={fresh.current}
          onChange={(e) => change({ text: { ...card.text, [lang]: e.target.value } })}
        />
        {original && (
          <small className="muted">
            {!text.trim() && <strong className="bad-text">{t('editor.untranslated')} </strong>}
            {languageName(original)}: <span lang={original}>{card.text[original]}</span>
          </small>
        )}
        <div className="date-row">
          <input
            className="year"
            aria-label={t('editor.year')}
            placeholder={t('editor.year')}
            inputMode="numeric"
            value={card.year}
            onChange={(e) => change({ year: e.target.value })}
          />
          <select aria-label={t('editor.era')} value={card.bc ? 'bc' : 'ad'} onChange={(e) => change({ bc: e.target.value === 'bc' })}>
            <option value="ad">{t('editor.ad')}</option>
            <option value="bc">{t('editor.bc')}</option>
          </select>
          <select
            aria-label={t('editor.month')}
            value={card.month}
            onChange={(e) => change({ month: +e.target.value, day: +e.target.value ? card.day : '' })}
          >
            <option value={0}>{t('editor.noMonth')}</option>
            {monthNames(i18n.language).map((m, i) => (
              <option key={m} value={i + 1}>
                {m}
              </option>
            ))}
          </select>
          <input
            className="day"
            aria-label={t('editor.day')}
            placeholder={t('editor.day')}
            inputMode="numeric"
            disabled={!card.month}
            value={card.day}
            onChange={(e) => change({ day: e.target.value })}
          />
        </div>
        <small className={date || !card.year ? 'muted' : 'bad-text'}>
          {date ? formatDate(date, i18n.language) : card.year ? t('errors.bad_card_date') : t('editor.dateHint')}
        </small>
        <ErrorNote error={error} />
      </div>
      <div className="edit-side">
        {preview && <img src={preview} alt="" />}
        <label className="link file">
          {busy ? t('loading') : card.image ? t('editor.changeImage') : t('editor.addImage')}
          <input
            type="file"
            accept="image/jpeg,image/png,image/webp"
            onChange={(e) => {
              const file = e.target.files?.[0]
              e.target.value = ''
              if (file) run(async () => change({ image: await shrinkImage(file) }))
            }}
          />
        </label>
        {card.image && (
          <button className="link" onClick={() => change({ image: undefined })}>
            {t('editor.removeImage')}
          </button>
        )}
        <button className="link danger" onClick={remove}>
          {t('editor.removeCard')}
        </button>
      </div>
    </li>
  )
}
