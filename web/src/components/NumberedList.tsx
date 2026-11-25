/**
 * NumberedList — a "Lista numerada" do DESIGN.md (trilhas, cursos, módulos,
 * lições). Substitui os cards.
 *
 * Props
 * - items: NumberedListItem[]
 * - titleAs?: 'h2' | 'h3' | 'span' — tag do título de cada linha (padrão 'h2').
 * - label?: string — `aria-label` da lista (opcional).
 * - className?: string
 *
 * NumberedListItem
 * - key: string — chave estável (id).
 * - title: ReactNode — título da linha (Title).
 * - href?: string — destino; a linha inteira fica clicável (link esticado
 *   sobre a linha, nome acessível = título).
 * - linkState?: unknown — `state` do Link da linha (ex.: filtro para o
 *   "Voltar"); só vale com `href`.
 * - description?: ReactNode — linha de apoio (UI, Secundário).
 * - numeral?: number | string — padrão: posição (1-based), mostrada com 2
 *   dígitos ("01").
 * - progress?: { completed: number; total: number } — barra segmentada e
 *   contagem "5/13"; completa ganha "✓".
 * - status?: 'current' | 'done' — atual: numeral e contagem em sinal + "→";
 *   concluída: "✓". Toda marca tem texto para leitores de tela.
 * - statusText?: string — texto sr-only do estado (padrão "Concluído" /
 *   "Você está aqui").
 * - aside?: ReactNode — conteúdo da coluna da direita no lugar da contagem
 *   (ex.: "9 min"); a marca ✓/→ é acrescentada depois dele.
 *
 * Layout: desktop `numeral · título + apoio · progresso (340px) · contagem`;
 * abaixo de 1024px a barra vai para baixo do título. Fio principal no topo,
 * fio fino entre linhas, hover sublinha o título.
 */
import type { ReactNode } from 'react'
import { Link } from 'react-router'

import { SegmentedProgress } from '@/components/SegmentedProgress'
import { cn } from '@/lib/utils'

export type NumberedListItem = {
  key: string
  title: ReactNode
  href?: string
  linkState?: unknown
  description?: ReactNode
  numeral?: number | string
  progress?: { completed: number; total: number }
  status?: 'current' | 'done'
  statusText?: string
  aside?: ReactNode
}

function formatNumeral(value: number | string): string {
  return typeof value === 'number' ? String(value).padStart(2, '0') : value
}

function rowMark(item: NumberedListItem): { glyph: string; text: string } | undefined {
  if (item.status === 'current') {
    return { glyph: '→', text: item.statusText ?? 'Você está aqui' }
  }
  const progressDone =
    item.progress !== undefined &&
    item.progress.total > 0 &&
    item.progress.completed >= item.progress.total
  if (item.status === 'done' || progressDone) {
    return { glyph: '✓', text: item.statusText ?? 'Concluído' }
  }
  return undefined
}

export function NumberedList({
  items,
  titleAs: TitleTag = 'h2',
  label,
  className,
}: {
  items: NumberedListItem[]
  titleAs?: 'h2' | 'h3' | 'span'
  label?: string
  className?: string
}) {
  const hasProgress = items.some((item) => item.progress)

  return (
    <ol aria-label={label} className={cn('border-t-2 border-rule', className)}>
      {items.map((item, index) => {
        const current = item.status === 'current'
        const mark = rowMark(item)
        const count = item.progress
          ? `${item.progress.completed}/${item.progress.total}`
          : undefined
        const right = item.aside ?? count

        return (
          <li
            key={item.key}
            data-status={item.status}
            className={cn(
              'group relative grid grid-cols-[3.5rem_minmax(0,1fr)_auto] items-center gap-x-4 border-b border-border py-5 md:grid-cols-[5.5rem_minmax(0,1fr)_auto] md:gap-x-5',
              hasProgress &&
                'lg:grid-cols-[6.875rem_minmax(0,1fr)_21.25rem_7.5rem]',
              item.href &&
                'has-[a:focus-visible]:outline-2 has-[a:focus-visible]:outline-offset-2 has-[a:focus-visible]:outline-ring',
            )}
          >
            <span
              aria-hidden="true"
              className={cn(
                'col-start-1 row-start-1 self-start font-heading text-[2rem] leading-none font-extrabold tracking-[-0.05em] tabular-nums md:text-[3.25rem]',
                current ? 'text-primary' : 'text-muted-foreground',
              )}
            >
              {formatNumeral(item.numeral ?? index + 1)}
            </span>

            <div className="col-start-2 row-start-1 min-w-0">
              <TitleTag className="type-title text-foreground group-hover:underline">
                {item.href ? (
                  <Link
                    to={item.href}
                    state={item.linkState}
                    className="outline-none after:absolute after:inset-0 after:content-['']"
                  >
                    {item.title}
                  </Link>
                ) : (
                  item.title
                )}
              </TitleTag>
              {item.description ? (
                <div className="type-ui mt-1 text-muted-foreground">
                  {item.description}
                </div>
              ) : null}
            </div>

            {item.progress ? (
              <SegmentedProgress
                total={item.progress.total}
                completed={item.progress.completed}
                className="col-span-2 col-start-2 row-start-2 mt-3 lg:col-span-1 lg:col-start-3 lg:row-start-1 lg:mt-0"
              />
            ) : null}

            {right !== undefined || mark ? (
              <div
                className={cn(
                  'type-ui col-start-3 row-start-1 self-start text-right font-bold whitespace-nowrap md:self-center',
                  hasProgress && 'lg:col-start-4',
                  current ? 'text-primary' : 'text-foreground',
                )}
              >
                {right}
                {mark ? (
                  <>
                    {right !== undefined ? ' ' : null}
                    <span aria-hidden="true">{mark.glyph}</span>
                    <span className="sr-only">{mark.text}</span>
                  </>
                ) : null}
              </div>
            ) : null}
          </li>
        )
      })}
    </ol>
  )
}
