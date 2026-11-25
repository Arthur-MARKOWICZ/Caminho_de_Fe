/**
 * NatureBadge — etiqueta de natureza editorial (DESIGN.md › Tags).
 *
 * Props
 * - nature: Editorial['nature'] — 'doutrinaria' | 'historica' | 'interpretativa'.
 * - className?: string
 *
 * Contorno 1.5px tinta, texto Label, sem preenchimento. A natureza é dita
 * pelo glifo e pelo texto (`natureLabels`), nunca por cor:
 * ■ Doutrinária · ▲ Histórica · ● Interpretativa.
 */
import type { Editorial } from '@/lib/api'
import { natureLabels } from '@/lib/editorial'
import { cn } from '@/lib/utils'

const natureGlyphs: Record<Editorial['nature'], string> = {
  doutrinaria: '■',
  historica: '▲',
  interpretativa: '●',
}

export function NatureBadge({
  nature,
  className,
}: {
  nature: Editorial['nature']
  className?: string
}) {
  return (
    <span
      className={cn(
        'type-label inline-flex items-center gap-1.5 border-[1.5px] border-foreground px-2 py-[3px] text-foreground',
        className,
      )}
    >
      <span aria-hidden="true">{natureGlyphs[nature]}</span>
      <span>{natureLabels[nature]}</span>
    </span>
  )
}
