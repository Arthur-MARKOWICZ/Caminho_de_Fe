import { useId, useState } from 'react'

import { LevelArc } from '@/components/LevelArc'
import type { XPProgress } from '@/lib/api'
import { cn } from '@/lib/utils'

// LevelCard shows study progress as a plain level number and XP (DESIGN.md ›
// Nível). Levels have no names: XP measures study, not spiritual merit. The
// explanation of XP stays word for word behind the "?" disclosure.
export function LevelCard({ xp, className }: { xp: XPProgress; className?: string }) {
  const [open, setOpen] = useState(false)
  const explanationId = useId()
  const span = xp.nextLevelAt - xp.levelStart
  const done = xp.total - xp.levelStart
  const missing = Math.max(0, xp.nextLevelAt - xp.total)
  const level = String(xp.level).padStart(2, '0')

  return (
    <section aria-labelledby={`${explanationId}-label`} className={cn('border-t-2 border-rule pt-3', className)}>
      {/* Below md everything sits on one line: "NÍVEL 01 ? · 97/100 XP · falta 3"
          (DESIGN.md › Nível); the numeral and the arc appear from md up. */}
      <div className="flex flex-wrap items-center gap-x-2 md:block">
        <div className="flex items-center gap-2">
          <h2 id={`${explanationId}-label`} className="type-label text-foreground">
            Nível <span className="md:sr-only">{level}</span>
          </h2>
          <button
            type="button"
            aria-expanded={open}
            aria-controls={explanationId}
            aria-label="O que é XP?"
            onClick={() => setOpen((value) => !value)}
            className="type-label inline-flex size-6 items-center justify-center border-[1.5px] border-foreground text-foreground hover:bg-foreground hover:text-background aria-expanded:bg-foreground aria-expanded:text-background"
          >
            ?
          </button>
        </div>
        <div className="contents md:mt-3 md:flex md:items-center md:justify-between md:gap-5">
          <div className="contents md:block md:min-w-0">
            <p aria-hidden="true" className="type-numeral hidden text-foreground md:block">
              {level}
            </p>
            <p className="type-ui text-muted-foreground before:content-['·_'] md:mt-3 md:before:content-none">
              {xp.total}/{xp.nextLevelAt} XP · falta {missing}
            </p>
          </div>
          <LevelArc fraction={span > 0 ? done / span : 0} className="hidden md:block" />
        </div>
      </div>
      <p id={explanationId} hidden={!open} className="type-body mt-4 text-muted-foreground">
        Faltam {missing} XP para o Nível {xp.level + 1}. XP (pontos de experiência) mede
        só o seu progresso de estudo: você ganha ao concluir lições e ao melhorar sua nota
        nos quizzes.
      </p>
    </section>
  )
}
