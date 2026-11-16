import type { Editorial } from '@/lib/api'
import { natureLabels } from '@/lib/editorial'
import { cn } from '@/lib/utils'

const natureStyles: Record<Editorial['nature'], string> = {
  doutrinaria: 'border-sky-300 bg-sky-50 text-sky-900 dark:border-sky-800 dark:bg-sky-950 dark:text-sky-200',
  historica: 'border-amber-300 bg-amber-50 text-amber-900 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-200',
  interpretativa: 'border-violet-300 bg-violet-50 text-violet-900 dark:border-violet-800 dark:bg-violet-950 dark:text-violet-200',
}

// NatureBadge shows the nature label as text; color only reinforces it.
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
        'inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium',
        natureStyles[nature],
        className,
      )}
    >
      {natureLabels[nature]}
    </span>
  )
}
