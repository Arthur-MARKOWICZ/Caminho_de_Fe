/**
 * SignInInvite — convite para entrar no lugar do que só existe com conta
 * (concluir lição, favoritos, progresso, XP, revisão).
 *
 * Props
 * - children?: ReactNode — a mensagem; padrão "Entre para salvar seu progresso
 *   e ganhar XP."
 * - className?: string
 *
 * Texto curto em Body e dois links de ação: "Entrar" e "Criar conta". Os
 * links guardam a página atual para voltar a ela depois do acesso.
 */
import type { ReactNode } from 'react'
import { Link, useLocation } from 'react-router'

import { cn } from '@/lib/utils'

const actionLink = 'type-ui inline-flex min-h-11 items-center font-bold text-primary hover:underline'

export const defaultInvite = 'Entre para salvar seu progresso e ganhar XP.'

export function SignInInvite({
  children = defaultInvite,
  className,
}: {
  children?: ReactNode
  className?: string
}) {
  const location = useLocation()
  const state = { from: `${location.pathname}${location.search}` }
  return (
    <div className={cn('space-y-1 border-t-2 border-rule pt-3', className)}>
      <p className="type-body text-body">{children}</p>
      <p className="flex flex-wrap items-center gap-x-5">
        <Link to="/entrar" state={state} className={actionLink}>
          Entrar
        </Link>
        <Link to="/criar-conta" state={state} className={actionLink}>
          Criar conta
        </Link>
      </p>
    </div>
  )
}
