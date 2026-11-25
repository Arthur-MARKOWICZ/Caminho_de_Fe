/**
 * Skeleton — estado de carregamento (DESIGN.md › Estados globais).
 *
 * Exporta dois componentes:
 *
 * SkeletonBlock — um bloco em cor de fio fino.
 * - className?: string — tamanho/posição (ex.: "h-10 w-2/3").
 *
 * Skeleton — região de carregamento acessível com a forma do conteúdo.
 * - label?: string — texto para leitores de tela (padrão "Carregando…").
 * - variant?: 'page' | 'list' | 'article' — forma padrão: título + lista
 *   numerada, só a lista, ou título + parágrafos de leitura.
 * - rows?: number — linhas da lista ou parágrafos (padrão 3).
 * - children?: ReactNode — forma própria (feita de SkeletonBlock); substitui
 *   a variante.
 * - className?: string
 *
 * A região tem `aria-busy="true"` e o texto `sr-only`; os blocos são
 * decorativos. O pulso de opacidade (1,2s) só roda sem
 * `prefers-reduced-motion`.
 */
import type { ReactNode } from 'react'

import { cn } from '@/lib/utils'

export function SkeletonBlock({ className }: { className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={cn('block bg-border motion-safe:animate-skeleton', className)}
    />
  )
}

function ListShape({ rows }: { rows: number }) {
  return (
    <div className="border-t-2 border-border">
      {Array.from({ length: rows }, (_, index) => (
        <div
          key={index}
          className="grid grid-cols-[3.5rem_1fr] items-center gap-x-5 border-b border-border py-5 md:grid-cols-[6.875rem_1fr]"
        >
          <SkeletonBlock className="h-9 w-10 md:h-12 md:w-16" />
          <div className="space-y-2">
            <SkeletonBlock className="h-6 w-2/3" />
            <SkeletonBlock className="h-4 w-1/3" />
          </div>
        </div>
      ))}
    </div>
  )
}

export function Skeleton({
  label = 'Carregando…',
  variant = 'page',
  rows = 3,
  children,
  className,
}: {
  label?: string
  variant?: 'page' | 'list' | 'article'
  rows?: number
  children?: ReactNode
  className?: string
}) {
  let shape: ReactNode = children
  if (!shape) {
    if (variant === 'list') {
      shape = <ListShape rows={rows} />
    } else if (variant === 'article') {
      shape = (
        <div className="max-w-[640px] space-y-6">
          <SkeletonBlock className="h-2.5 w-full" />
          <SkeletonBlock className="h-12 w-4/5 md:h-16" />
          {Array.from({ length: rows }, (_, index) => (
            <div key={index} className="space-y-2.5">
              <SkeletonBlock className="h-4 w-full" />
              <SkeletonBlock className="h-4 w-full" />
              <SkeletonBlock className="h-4 w-3/5" />
            </div>
          ))}
        </div>
      )
    } else {
      shape = (
        <div className="space-y-10">
          <SkeletonBlock className="h-10 w-3/5 md:h-16" />
          <ListShape rows={rows} />
        </div>
      )
    }
  }
  return (
    <div aria-busy="true" role="status" className={className}>
      <span className="sr-only">{label}</span>
      {shape}
    </div>
  )
}
