import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { copyText } from '../clipboard'
import { ApiError } from '../api'
import { formatDate } from '../dates'
import {
  applyCards,
  applyTranslation,
  cardId,
  type CardImport,
  cardsPrompt,
  eventsOf,
  formatPrompt,
  parseImport,
  translated,
  type TranslationImport,
  translationPrompt,
  untranslated,
} from '../import'
import { languageName, languageNames, languages, pickLanguage } from '../languages'
import { cardDate, type Draft, isUsed } from '../sets'
import { ErrorNote, Field, useApp, useTask } from '../ui'

const maxFile = 4 << 20

type Props = { draft: Draft; lang: string; change: (d: Draft, lang?: string) => void }

/** Ways to add many cards at once, and to translate them. */
export function ImportTools(props: Props) {
  const { t } = useTranslation()
  return (
    <section className="import">
      <h2>{t('import.title')}</h2>
      <details>
        <summary>{t('import.make')}</summary>
        <MakeCards draft={props.draft} />
      </details>
      <details>
        <summary>{t('import.format')}</summary>
        <FormatList draft={props.draft} />
      </details>
      {isUsed(props.draft) && (
        <details>
          <summary>{t('import.translate')}</summary>
          <Translate {...props} />
        </details>
      )}
      <details>
        <summary>{t('import.json')}</summary>
        <ImportJson {...props} />
      </details>
    </section>
  )
}

function Prompt({ text }: { text: string }) {
  const { t } = useTranslation()
  const [copied, setCopied] = useState('')
  return (
    <>
      <Field label={t('import.prompt')}>
        {/* The text can also be selected by hand if the browser refuses to copy. */}
        <textarea className="code-text" readOnly rows={8} value={text} onFocus={(e) => e.target.select()} />
      </Field>
      <div className="row">
        <button
          className="button compact"
          onClick={() =>
            copyText(text).then(
              () => setCopied(text),
              () => {},
            )
          }
        >
          {copied === text ? t('import.copied') : t('import.copy')}
        </button>
      </div>
      <p className="muted">{t('import.next')}</p>
    </>
  )
}

function LanguageChoice({ chosen, change }: { chosen: string[]; change: (l: string[]) => void }) {
  const { t } = useTranslation()
  return (
    <fieldset>
      <legend>{t('import.languages')}</legend>
      {languages.map((l) => (
        <label key={l} className="check">
          <input
            type="checkbox"
            checked={chosen.includes(l)}
            onChange={(e) => change(e.target.checked ? [...chosen, l] : chosen.filter((x) => x !== l))}
          />
          {languageName(l)}
        </label>
      ))}
    </fieldset>
  )
}

function FormatList({ draft }: { draft: Draft }) {
  const { t } = useTranslation()
  const [list, setList] = useState('')
  const [picked, setPicked] = useState<string[]>()
  const chosen = picked ?? draft.languages
  return (
    <div className="stack">
      <p className="muted">{t('import.formatHint')}</p>
      <Field label={t('import.list')}>
        <textarea rows={6} value={list} placeholder={t('import.listExample')} onChange={(e) => setList(e.target.value)} />
      </Field>
      <LanguageChoice chosen={chosen} change={setPicked} />
      {list.trim() && chosen.length > 0 ? (
        <Prompt text={formatPrompt(list, chosen)} />
      ) : (
        <p className="muted">{t('import.fillInList')}</p>
      )}
    </div>
  )
}

function MakeCards({ draft }: { draft: Draft }) {
  const { t } = useTranslation()
  const { limits } = useApp().config
  const [topic, setTopic] = useState('')
  const [count, setCount] = useState(30)
  const [picked, setPicked] = useState<string[]>()
  const chosen = picked ?? draft.languages
  const ready = topic.trim() && chosen.length > 0 && Number.isInteger(count) && count >= 1 && count <= limits.cards
  return (
    <div className="stack">
      <Field label={t('import.topic')}>
        <input value={topic} maxLength={300} placeholder={t('import.topicExample')} onChange={(e) => setTopic(e.target.value)} />
      </Field>
      <Field label={t('import.count')}>
        <input type="number" min={1} max={limits.cards} value={count} onChange={(e) => setCount(+e.target.value)} />
      </Field>
      <LanguageChoice chosen={chosen} change={setPicked} />
      {ready ? <Prompt text={cardsPrompt(topic, count, chosen, eventsOf(draft))} /> : <p className="muted">{t('import.fillIn')}</p>}
    </div>
  )
}

function Translate({ draft, lang }: Props) {
  const { t } = useTranslation()
  const [target, setTarget] = useState<string>()
  const left = (from: string, to: string) => {
    const x = untranslated(draft, from, to)
    return Number(x.title) + Number(x.description) + x.cards.length
  }
  /** The language that has the most texts to translate from. */
  const source = (to: string) => draft.languages.filter((l) => l !== to).sort((a, b) => left(b, to) - left(a, to))[0]
  const targets = languages.filter((to) => {
    const from = source(to)
    return from && left(from, to) > 0
  })
  if (!targets.length) return <p className="muted">{t('import.allTranslated')}</p>
  const to = pickLanguage(targets, target ?? null, lang)
  return (
    <div className="stack">
      <Field label={t('import.translateTo')}>
        <select value={to} onChange={(e) => setTarget(e.target.value)}>
          {targets.map((l) => (
            <option key={l} value={l}>
              {languageName(l)}
            </option>
          ))}
        </select>
      </Field>
      <Prompt text={translationPrompt(draft, source(to)!, to)} />
    </div>
  )
}

function ImportJson({ draft, change }: Props) {
  const { t } = useTranslation()
  const [text, setText] = useState('')
  const [done, setDone] = useState<{ cards: number; dates: boolean }>()
  const { error, run } = useTask()
  const [found, problem] = useMemo(() => {
    if (!text.trim()) return []
    try {
      return [parseImport(text)]
    } catch (e) {
      return [undefined, e]
    }
  }, [text])
  const finish = (d: Draft, cards: number, lang?: string) => {
    change(d, lang)
    setText('')
    setDone({ cards, dates: !lang })
  }
  return (
    <div className="stack">
      <p className="muted">{t('import.jsonHint')}</p>
      <Field label={t('import.paste')}>
        <textarea
          className="code-text"
          rows={6}
          spellCheck={false}
          value={text}
          onChange={(e) => {
            setDone(undefined)
            setText(e.target.value)
          }}
        />
      </Field>
      <div>
        <label className="button quiet file">
          {t('import.file')}
          <input
            type="file"
            accept=".json,application/json"
            onChange={(e) => {
              const file = e.target.files?.[0]
              e.target.value = ''
              if (!file) return
              run(async () => {
                if (file.size > maxFile) throw new ApiError('file_too_large')
                setDone(undefined)
                setText(await file.text())
              })
            }}
          />
        </label>
      </div>
      <ErrorNote error={error ?? problem} />
      {done && (
        <p className="note" role="status">
          {t('import.done', { count: done.cards })} {done.dates && t('import.checkDates')}
        </p>
      )}
      {found?.kind === 'cards' && <CardsPreview draft={draft} found={found} finish={finish} />}
      {found?.kind === 'translation' && <TranslationPreview draft={draft} found={found} finish={finish} />}
    </div>
  )
}

type Finish = (d: Draft, cards: number, lang?: string) => void

function CardsPreview({ draft, found, finish }: { draft: Draft; found: CardImport; finish: Finish }) {
  const { t, i18n } = useTranslation()
  const { limits } = useApp().config
  const [replace, setReplace] = useState(false)
  const good = found.cards.filter((c) => !c.problem).length
  const bad = found.cards.length - good
  const result = applyCards(draft, found, replace)
  const both = !replace && isUsed(draft)
  const added = both ? found.languages.filter((l) => !draft.languages.includes(l)) : []
  const lacking = both ? draft.languages.filter((l) => !found.languages.includes(l)) : []
  const tooMany = result.cards.length > limits.cards
  return (
    <>
      <strong>{[t('import.found', { count: found.cards.length }), languageNames(found.languages)].join(' · ')}</strong>
      <ol className="found">
        {found.cards.map(({ card, problem }, i) => {
          const date = cardDate(card)
          return (
            <li key={card.key}>
              {date && <b>{formatDate(date, i18n.language)}: </b>}
              {found.languages.map((l) => card.text[l]).filter(Boolean).join(' / ')}
              {problem && <span className="bad-text"> {`${t('errors.card', { n: i + 1 })}: ${t(`errors.${problem}`)}`}</span>}
            </li>
          )
        })}
      </ol>
      {bad > 0 && <p className="note error">{t('import.leftOut', { count: bad })}</p>}
      {added.length > 0 && <p className="note">{t('import.newLanguage', { languages: languageNames(added) })}</p>}
      {lacking.length > 0 && <p className="note">{t('import.lacking', { languages: languageNames(lacking) })}</p>}
      <p className="note">{t('import.checkDates')}</p>
      {isUsed(draft) && (
        <fieldset>
          {[false, true].map((x) => (
            <label key={String(x)} className="check">
              <input type="radio" name="import-mode" checked={replace === x} onChange={() => setReplace(x)} />
              {t(x ? 'import.replace' : 'import.add')}
            </label>
          ))}
        </fieldset>
      )}
      {tooMany && <ErrorNote error={new ApiError('too_many_cards')} />}
      <div>
        <button className="button" disabled={!good || tooMany} onClick={() => finish(result, good)}>
          {t('import.submit', { count: good })}
        </button>
      </div>
    </>
  )
}

function TranslationPreview({ draft, found, finish }: { draft: Draft; found: TranslationImport; finish: Finish }) {
  const { t } = useTranslation()
  const lang = found.language
  const cards = translated(draft, found)
  const ignored = found.texts.size - cards.length
  const result = applyTranslation(draft, found)
  const left = result.cards.filter((c) => !c.text[lang]?.trim()).length
  return (
    <>
      <strong>{t('import.translation', { language: languageName(lang), count: cards.length })}</strong>
      <ul className="found">
        {cards.map((c) => (
          <li key={c.key}>
            {draft.languages.filter((l) => l !== lang).map((l) => c.text[l]).find((x) => x?.trim())} → <b>{found.texts.get(cardId(c))}</b>
          </li>
        ))}
      </ul>
      {ignored > 0 && <p className="note error">{t('import.unknownCards', { count: ignored })}</p>}
      {left > 0 && <p className="note">{t('import.stillMissing', { count: left })}</p>}
      <div>
        <button className="button" disabled={!cards.length && !found.title && !found.description} onClick={() => finish(result, cards.length, lang)}>
          {t('import.useTranslation')}
        </button>
      </div>
    </>
  )
}
