/**
 * LessonToc — sumário do módulo na lição (DESIGN.md › Sumário da lição).
 *
 * Props
 * - moduleTitle: string — vira o Label "MÓDULO · <NOME>".
 * - lessons: LessonTocItem[] — `{ id, title, href, completed }` na ordem do
 *   módulo; numerados 01–NN.
 * - currentId: string — a lição aberta: Tinta 700, numeral em Sinal + "→",
 *   `aria-current="page"`.
 * - className?: string
 *
 * Desktop (≥1024px): lista sempre visível. Celular/tablet: faixa
 * "<Módulo> · 1/3 ▾" que abre e fecha a lista (disclosure com
 * `aria-expanded`). Concluídas levam "✓"; futuras ficam em Secundário.
 */
import { useId, useState } from 'react'
import { Link } from 'react-router'

import { lessonNumberLabel } from '@/lib/catalog'
import { cn } from '@/lib/utils'

export type LessonTocItem = {
  id: string
  title: string
  href: string
  completed: boolean
}

export function LessonToc({
  moduleTitle,
  lessons,
  currentId,
  className,
}: {
  moduleTitle: string
  lessons: LessonTocItem[]
  currentId: string
  className?: string
}) {
  const [open, setOpen] = useState(false)
  const listId = useId()
  const position = lessons.findIndex((lesson) => lesson.id === currentId) + 1

  return (
    <nav aria-label="Sumário do módulo" className={cn('font-sans', className)}>
      <button
        type="button"
        aria-expanded={open}
        aria-controls={listId}
        onClick={() => setOpen((value) => !value)}
        className="type-ui flex min-h-11 w-full items-center justify-between gap-3 border-y-2 border-rule py-2 text-left text-foreground lg:hidden"
      >
        <span>
          <span className="font-bold">{moduleTitle}</span>{' '}
          <span className="text-muted-foreground">
            · {position}/{lessons.length}
          </span>
        </span>
        <span aria-hidden="true">{open ? '▴' : '▾'}</span>
      </button>
      <div id={listId} className={cn(open ? 'block' : 'hidden', 'lg:block')}>
        <p className="type-label mb-2 hidden text-muted-foreground lg:block">
          Módulo · {moduleTitle}
        </p>
        <ol className="list-none p-0 lg:border-t-2 lg:border-rule">
          {lessons.map((lesson, index) => {
            const current = lesson.id === currentId
            return (
              <li key={lesson.id} className="border-b border-border">
                <Link
                  to={lesson.href}
                  aria-current={current ? 'page' : undefined}
                  className={cn(
                    'grid min-h-11 grid-cols-[2.75rem_1fr] items-baseline gap-x-1 py-2.5 text-sm leading-snug hover:underline',
                    current ? 'font-bold text-foreground' : 'text-muted-foreground',
                  )}
                  onClick={() => setOpen(false)}
                >
                  <span className={cn('tabular-nums', current && 'text-primary')}>
                    {lessonNumberLabel(index + 1)}
                    {current ? (
                      <span aria-hidden="true"> →</span>
                    ) : lesson.completed ? (
                      <span aria-hidden="true"> ✓</span>
                    ) : null}
                    {lesson.completed ? (
                      <span className="sr-only"> (concluída)</span>
                    ) : null}
                  </span>
                  <span>{lesson.title}</span>
                </Link>
              </li>
            )
          })}
        </ol>
      </div>
    </nav>
  )
}
