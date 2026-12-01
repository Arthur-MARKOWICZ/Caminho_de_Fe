/**
 * SessionControls — estado da sessão no cabeçalho.
 *
 * Props
 * - layout: 'bar' | 'menu' — 'bar' é a linha do cabeçalho no desktop;
 *   'menu' é o bloco do menu do celular (uma ação por linha, ≥48px).
 * - onNavigate?: () => void — chamado ao escolher um link (fecha o menu).
 *
 * Visitante: links "Entrar" e "Criar conta". Com sessão: o e-mail da conta
 * e o botão "Sair". Enquanto a sessão carrega não mostra nada, para o
 * cabeçalho não piscar entre os dois estados.
 */
import { useMutation } from '@tanstack/react-query'
import { Link } from 'react-router'

import { logoutLearner } from '@/lib/api'
import { useClearLearnerState, useSession } from '@/lib/session'
import { cn } from '@/lib/utils'

export function useLogout() {
  const clear = useClearLearnerState()
  return useMutation({
    mutationFn: logoutLearner,
    // Even if the call fails the browser keeps the cookie, so the next
    // /auth/me tells the truth; the screen leaves the signed-in state now.
    onSettled: clear,
  })
}

export function SessionControls({
  layout,
  onNavigate,
}: {
  layout: 'bar' | 'menu'
  onNavigate?: () => void
}) {
  const session = useSession()
  const logout = useLogout()
  const menu = layout === 'menu'
  const item = cn(
    'type-ui inline-flex items-center text-muted-foreground hover:text-foreground hover:underline',
    menu ? 'min-h-12 text-foreground' : 'min-h-11 pb-1',
  )

  if (session.status === 'loading') {
    return null
  }

  if (session.status === 'anonymous') {
    return (
      <>
        <li>
          <Link to="/entrar" onClick={onNavigate} className={item}>
            Entrar
          </Link>
        </li>
        <li>
          <Link to="/criar-conta" onClick={onNavigate} className={cn(item, 'font-bold')}>
            Criar conta
          </Link>
        </li>
      </>
    )
  }

  return (
    <>
      {session.account.role === 'admin' ? (
        <li>
          <Link to="/admin" onClick={onNavigate} className={item}>
            Administração
          </Link>
        </li>
      ) : null}
      <li className={cn('type-ui text-muted-foreground', menu ? 'min-h-12 py-3' : 'pb-1')}>
        <span className="sr-only">Conta: </span>
        {session.account.email}
      </li>
      <li>
        <button
          type="button"
          disabled={logout.isPending}
          onClick={() => {
            onNavigate?.()
            logout.mutate()
          }}
          className={cn(item, 'disabled:opacity-60')}
        >
          Sair
        </button>
      </li>
    </>
  )
}
