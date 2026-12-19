import { useMemo, useState } from 'react'
import { Link } from 'react-router'

import { MarkdownBody } from '@/components/MarkdownBody'
import { flattenDevotion, groupOfWeekday } from '@/lib/devotionGuide'
import type { Devotion } from '@/lib/api'
import { versesClass } from '@/lib/prayer'

const buttonClass =
  'type-ui inline-flex min-h-12 flex-1 items-center justify-center px-4 py-3.5 font-extrabold disabled:opacity-40 sm:flex-none sm:min-w-40'

type DevotionGuideProps = {
  devotion: Devotion
  // today picks the group of the weekday; tests inject a date.
  today?: Date
}

// DevotionGuide walks a devotion one step at a time. Nothing is stored: the
// position lives in state and is lost when the page closes.
export function DevotionGuide({ devotion, today: injected }: DevotionGuideProps) {
  const [today] = useState(() => injected ?? new Date())
  const [groupId, setGroupId] = useState(
    () => groupOfWeekday(devotion.groups, today.getDay())?.id ?? devotion.groups[0]?.id,
  )
  const [index, setIndex] = useState(0)
  const group = devotion.groups.find((g) => g.id === groupId)
  const positions = useMemo(() => flattenDevotion(devotion, group), [devotion, group])
  const position = positions[index]
  if (!position) return null

  const last = index === positions.length - 1
  const todaysId = groupOfWeekday(devotion.groups, today.getDay())?.id

  return (
    <section aria-labelledby="guide-heading" className="space-y-6 border-t-2 border-rule pt-6">
      <h2 id="guide-heading" className="type-section text-foreground">
        Rezar passo a passo
      </h2>
      {devotion.groups.length > 0 ? (
        <fieldset className="min-w-0 space-y-2">
          <legend className="type-label mb-2 text-muted-foreground">Mistérios</legend>
          <div className="flex flex-wrap gap-2">
            {devotion.groups.map((g) => (
              <label
                key={g.id}
                className={`type-ui inline-flex min-h-11 cursor-pointer items-center px-3 has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-ring ${
                  g.id === groupId
                    ? 'bg-foreground font-bold text-background'
                    : 'border border-border text-foreground hover:bg-muted/40'
                }`}
              >
                <input
                  type="radio"
                  name="grupo"
                  value={g.id}
                  checked={g.id === groupId}
                  onChange={() => {
                    setGroupId(g.id)
                    setIndex(0)
                  }}
                  className="sr-only"
                />
                {g.name}
                {g.id === todaysId ? <span className="font-normal">&nbsp;(de hoje)</span> : null}
              </label>
            ))}
          </div>
        </fieldset>
      ) : null}

      <div aria-live="polite" aria-atomic="true" className="space-y-4">
        <p className="type-label text-muted-foreground">
          {position.label}
          <span className="sr-only">
            . Passo {index + 1} de {positions.length}
          </span>
        </p>
        {position.mystery ? (
          <div className="space-y-1 border-l-4 border-rule pl-4">
            <p className="type-title text-foreground">{position.mystery.title}</p>
            <p className="type-label text-muted-foreground">{position.mystery.reference}</p>
          </div>
        ) : null}
        {position.step.prayer ? (
          <div className="space-y-3">
            <h3 className="type-title text-foreground">{position.step.prayer.title}</h3>
            <MarkdownBody markdown={position.step.prayer.bodyMarkdown} className={versesClass} />
            <Link
              to={`/oracoes/${encodeURIComponent(position.step.prayer.id)}`}
              className="type-ui inline-flex min-h-11 items-center font-bold text-foreground hover:underline"
            >
              Abrir a página da oração
            </Link>
          </div>
        ) : (
          <p className="type-title text-foreground">{position.step.instruction}</p>
        )}
      </div>

      <p className="type-ui text-muted-foreground" aria-hidden="true">
        {index + 1} / {positions.length}
      </p>
      <div className="sticky bottom-0 flex gap-3 border-t-2 border-rule bg-background py-3">
        <button
          type="button"
          disabled={index === 0}
          onClick={() => setIndex(index - 1)}
          className={`${buttonClass} border-2 border-foreground text-foreground`}
        >
          Voltar
        </button>
        {last ? (
          <>
            <button type="button" disabled className={`${buttonClass} bg-primary text-primary-foreground`}>
              Avançar
            </button>
            <button
              type="button"
              onClick={() => setIndex(0)}
              className={`${buttonClass} border-2 border-foreground text-foreground`}
            >
              Recomeçar
            </button>
          </>
        ) : (
          <button
            type="button"
            onClick={() => setIndex(index + 1)}
            className={`${buttonClass} bg-primary text-primary-foreground hover:bg-primary-hover`}
          >
            Avançar
          </button>
        )}
      </div>
    </section>
  )
}
