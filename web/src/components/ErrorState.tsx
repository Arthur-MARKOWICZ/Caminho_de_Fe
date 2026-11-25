/**
 * ErrorState — erro de carregamento (DESIGN.md › Estados globais).
 *
 * Props
 * - title?: string — padrão "Não foi possível carregar."; vem após "✕".
 * - children?: ReactNode — explicação em Body (padrão: confirmar a API).
 * - onRetry?: () => void — mostra o botão secundário "Tentar de novo".
 * - className?: string
 *
 * Em tinta, nunca em vermelho (o sinal é só ação e posição). `role="alert"`.
 */
import type { ReactNode } from 'react'

import { cn } from '@/lib/utils'

export function ErrorState({
  title = 'Não foi possível carregar.',
  children,
  onRetry,
  className,
}: {
  title?: string
  children?: ReactNode
  onRetry?: () => void
  className?: string
}) {
  return (
    <div role="alert" className={cn('space-y-4 border-t-2 border-rule pt-6', className)}>
      <p className="type-title text-foreground">
        <span aria-hidden="true">✕ </span>
        {title}
      </p>
      <div className="type-body max-w-[640px] text-body">
        {children ?? <p>Confirme que a API local está no ar e tente de novo.</p>}
      </div>
      {onRetry ? (
        <button
          type="button"
          onClick={onRetry}
          className="type-ui inline-flex min-h-11 items-center border-[1.5px] border-foreground px-4 py-3 text-foreground hover:bg-foreground hover:text-background"
        >
          Tentar de novo
        </button>
      ) : null}
    </div>
  )
}
