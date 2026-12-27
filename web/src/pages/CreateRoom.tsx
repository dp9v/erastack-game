import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate, useSearchParams } from 'react-router'
import { api, ApiError, type SetInfo } from '../api'
import { languageNames } from '../languages'
import { readZip } from '../sets'
import { ErrorNote, Field, useApp, useData, useTask, useText } from '../ui'
import { saveTokens } from '../useRoom'

type Source = { key: string; cards: number; from: { set: string } | { zip: Blob } }
type Upload = Source & Pick<SetInfo, 'title' | 'languages'> & { file: string }

const fromSet = (s: SetInfo): Source => ({ key: s.id, cards: s.cards, from: { set: s.id } })

export function CreateRoom() {
  const { t } = useTranslation()
  const text = useText()
  const { config } = useApp()
  const { limits, user } = config
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const sets = useData(async () => {
    const [mine, open] = await Promise.all([user ? api.mySets() : [], api.publicSets()])
    const own = new Set(mine.map((s) => s.id))
    return { mine, open: open.filter((s) => !own.has(s.id)) }
  })
  const [upload, setUpload] = useState<Upload>()
  const [picked, setPicked] = useState(params.get('set') ?? '')
  const [players, setPlayers] = useState(4)
  const [cards, setCards] = useState(5)
  const [open, setOpen] = useState(false)
  const [plays, setPlays] = useState(true)
  const [name, setName] = useState(localStorage.getItem('erastack:name') ?? '')
  const { busy, error, run } = useTask()

  const saved = [...(sets.data?.mine ?? []), ...(sets.data?.open ?? [])].map(fromSet)
  const source = picked === 'upload' ? upload : saved.find((s) => s.key === picked)
  const needed = players * cards + 1
  const short = !!source && source.cards < needed

  const option = (s: SetInfo) => (
    <label key={s.id} className="choice">
      <input type="radio" name="set" checked={picked === s.id} onChange={() => setPicked(s.id)} />
      <span>
        <strong>{text(s, s.title)}</strong>
        <small>{[t('cards', { count: s.cards }), languageNames(s.languages), t('by', { name: s.owner })].filter(Boolean).join(' · ')}</small>
        {text(s, s.description) && <small>{text(s, s.description)}</small>}
      </span>
    </label>
  )

  const pickFile = (file?: File) =>
    file &&
    run(async () => {
      if (file.size > limits.zipBytes) throw new ApiError('zip_too_large')
      const set = await readZip(file)
      setUpload({ key: 'upload', title: set.title, languages: set.languages, file: file.name, cards: set.cards.length, from: { zip: file } })
      setPicked('upload')
    })

  return (
    <main className="page narrow">
      <h1>{t('create.title')}</h1>
      <form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault()
          if (!source) return
          run(async () => {
            const player = plays ? name.trim() : ''
            if (player) localStorage.setItem('erastack:name', player)
            const { code, ...tokens } = await api.createRoom(
              { public: open, maxPlayers: players, cardsPerPlayer: cards, name: player },
              source.from,
            )
            saveTokens(code, tokens)
            navigate(`/room/${code}`)
          })
        }}
      >
        <fieldset>
          <legend>{t('create.set')}</legend>
          <ErrorNote error={sets.error} />
          {sets.data?.mine.map(option)}
          {sets.data?.open.map(option)}
          {upload && (
            <label className="choice">
              <input type="radio" name="set" checked={picked === 'upload'} onChange={() => setPicked('upload')} />
              <span>
                <strong>{text(upload, upload.title) || upload.file}</strong>
                <small>{[t('cards', { count: upload.cards }), languageNames(upload.languages), t('create.uploaded')].filter(Boolean).join(' · ')}</small>
              </span>
            </label>
          )}
          <label className="button quiet file">
            {t('create.upload')}
            <input type="file" accept=".zip,application/zip" onChange={(e) => pickFile(e.target.files?.[0])} />
          </label>
        </fieldset>
        <div className="row">
          <Field label={t('create.players')}>
            <input type="number" min={2} max={limits.players} value={players} onChange={(e) => setPlayers(+e.target.value)} required />
          </Field>
          <Field label={t('create.cards')}>
            <input type="number" min={1} max={limits.cardsPerHand} value={cards} onChange={(e) => setCards(+e.target.value)} required />
          </Field>
        </div>
        {short && <p className="note error">{t('create.short', { needed, has: source.cards })}</p>}
        <fieldset>
          <legend>{t('create.who')}</legend>
          <label className="choice">
            <input type="radio" name="open" checked={!open} onChange={() => setOpen(false)} />
            <span>
              <strong>{t('create.private')}</strong>
              <small>{t('create.privateHint')}</small>
            </span>
          </label>
          <label className="choice">
            <input type="radio" name="open" checked={open} onChange={() => setOpen(true)} />
            <span>
              <strong>{t('create.public')}</strong>
              <small>{t('create.publicHint')}</small>
            </span>
          </label>
        </fieldset>
        <label className="check">
          <input type="checkbox" checked={plays} onChange={(e) => setPlays(e.target.checked)} />
          {t('create.plays')}
        </label>
        {plays && (
          <Field label={t('room.name')}>
            <input value={name} maxLength={20} onChange={(e) => setName(e.target.value)} required />
          </Field>
        )}
        <ErrorNote error={error} />
        <button className="button big" disabled={busy || !source || short}>
          {busy ? t('loading') : t('create.submit')}
        </button>
      </form>
    </main>
  )
}
