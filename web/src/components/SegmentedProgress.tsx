/**
 * SegmentedProgress — barra de progresso segmentada (DESIGN.md › Barra de
 * progresso segmentada): um segmento por item, 3px entre eles.
 *
 * Props
 * - total: number — quantidade de segmentos (lições, perguntas).
 * - completed: number — quantos estão feitos; preenche os primeiros
 *   `completed` segmentos com tinta.
 * - current?: number — índice (0-based) do segmento atual, na cor de sinal
 *   (ex.: pergunta atual do quiz).
 * - segments?: ('done' | 'current' | 'empty')[] — estado de cada segmento,
 *   quando a ordem importa (ex.: lições concluídas fora de ordem). Se
 *   presente, substitui `completed`/`current` no desenho; `total` e
 *   `completed` continuam valendo para o texto acessível.
 * - size?: 'list' | 'quiz' — 26px (listas, vazio com 3px) ou 4px (quiz).
 * - label?: string — nome acessível (padrão "Progresso").
 * - className?: string
 *
 * Acessível como `role="progressbar"` com `aria-valuetext="5 de 13"`.
 * Feito/vazio diferem por altura e não só por cor nas listas.
 */
import { cn } from '@/lib/utils'

export type SegmentState = 'done' | 'current' | 'empty'

export function SegmentedProgress({
  total,
  completed,
  current,
  segments,
  size = 'list',
  label = 'Progresso',
  className,
}: {
  total: number
  completed: number
  current?: number
  segments?: SegmentState[]
  size?: 'list' | 'quiz'
  label?: string
  className?: string
}) {
  const safeTotal = Math.max(0, total)
  const done = Math.min(Math.max(0, completed), safeTotal)
  const states: SegmentState[] =
    segments ??
    Array.from({ length: safeTotal }, (_, index) =>
      index === current ? 'current' : index < done ? 'done' : 'empty',
    )

  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={safeTotal}
      aria-valuenow={done}
      aria-valuetext={`${done} de ${safeTotal}`}
      className={cn(
        'flex w-full items-end gap-[3px]',
        size === 'list' ? 'h-[26px]' : 'h-1',
        className,
      )}
    >
      {states.length === 0 ? (
        <span className="h-[3px] flex-1 bg-border" />
      ) : (
        states.map((state, index) => (
          <span
            key={index}
            data-state={state}
            className={cn(
              'min-w-[2px] flex-1',
              state === 'done' && 'h-full bg-foreground',
              state === 'current' && 'h-full bg-primary',
              state === 'empty' &&
                (size === 'list' ? 'h-[3px] bg-border' : 'h-full bg-border'),
            )}
          />
        ))
      )}
    </div>
  )
}
