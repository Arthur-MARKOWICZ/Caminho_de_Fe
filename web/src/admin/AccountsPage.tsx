/**
 * AccountsPage — contas (`/admin/contas`): busca por e-mail, lista paginada e
 * ações promover, rebaixar, revogar sessões e excluir. Mostra só identidade,
 * papel e datas; nunca progresso, favoritos nem XP. Ações destrutivas pedem
 * uma segunda confirmação na própria linha. A própria conta não tem rebaixar
 * nem excluir (a API também recusa).
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'

import { ErrorState } from '@/components/ErrorState'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { type AdminAccount } from '@/lib/api'
import { useSession } from '@/lib/session'

import { AdminError, fetchAdminAccounts, runAccountAction, type AccountAction } from './adminApi'
import { Pager } from './Pager'

const PAGE_SIZE = 25

const dateFormat = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short' })
const dateTimeFormat = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' })

const actionButton =
  'type-ui inline-flex min-h-11 items-center border-b-[3px] border-transparent px-1 font-bold text-foreground hover:border-foreground'
const confirmButton =
  'type-ui inline-flex min-h-11 items-center bg-primary px-3 font-extrabold text-primary-foreground hover:bg-primary-hover'

const labels: Record<AccountAction, { verb: string; confirm?: string; done: string }> = {
  promote: { verb: 'Promover', done: 'promovida a administradora' },
  demote: { verb: 'Rebaixar', confirm: 'Confirmar rebaixamento', done: 'rebaixada a aprendiz' },
  'revoke-sessions': { verb: 'Revogar sessões', confirm: 'Confirmar revogação', done: 'com as sessões revogadas' },
  delete: { verb: 'Excluir', confirm: 'Confirmar exclusão', done: 'excluída' },
}

function errorMessage(error: unknown): string {
  const code = error instanceof AdminError ? error.code : ''
  switch (code) {
    case 'last_admin':
      return 'Esta é a última conta administradora e não pode ser rebaixada nem excluída.'
    case 'self_action':
      return 'Você não pode rebaixar nem excluir a própria conta por aqui.'
    case 'not_admin':
      return 'A conta não é administradora.'
    case 'account_not_found':
      return 'A conta não existe mais. A lista foi atualizada.'
    default:
      return 'Não foi possível concluir a ação. Tente de novo.'
  }
}

export default function AccountsPage() {
  useDocumentTitle('Contas', 'Administração')
  const session = useSession()
  const selfId = session.account?.id
  const queryClient = useQueryClient()
  const [draft, setDraft] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [pending, setPending] = useState<{ id: string; action: AccountAction } | null>(null)
  const [notice, setNotice] = useState<{ kind: 'ok' | 'error'; text: string } | null>(null)

  const accounts = useQuery({
    queryKey: ['admin', 'accounts', search, page],
    queryFn: () => fetchAdminAccounts({ q: search, page, pageSize: PAGE_SIZE }),
  })

  const act = useMutation({
    mutationFn: ({ id, action }: { id: string; action: AccountAction; email: string }) =>
      runAccountAction(id, action),
    onSuccess: (_result, { action, email }) => {
      setNotice({ kind: 'ok', text: `Conta ${email} ${labels[action].done}.` })
    },
    onError: (error) => setNotice({ kind: 'error', text: errorMessage(error) }),
    onSettled: () => {
      setPending(null)
      void queryClient.invalidateQueries({ queryKey: ['admin', 'accounts'] })
      void queryClient.invalidateQueries({ queryKey: ['admin', 'audit'] })
    },
  })

  function onSearch(event: FormEvent) {
    event.preventDefault()
    setSearch(draft.trim())
    setPage(1)
  }

  function request(account: AdminAccount, action: AccountAction) {
    setNotice(null)
    if (labels[action].confirm && !(pending?.id === account.id && pending.action === action)) {
      setPending({ id: account.id, action })
      return
    }
    act.mutate({ id: account.id, action, email: account.email })
  }

  const data = accounts.data

  return (
    <section className="space-y-8">
      <h1 className="type-headline text-foreground">Contas</h1>

      <form onSubmit={onSearch} role="search" className="flex flex-wrap items-end gap-4">
        <div className="space-y-2">
          <label htmlFor="accounts-search" className="type-label block text-foreground">
            Buscar por e-mail
          </label>
          <input
            id="accounts-search"
            type="search"
            name="q"
            autoComplete="off"
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
            className="type-ui block min-h-12 w-72 max-w-full border-[1.5px] border-foreground bg-background px-3 py-3 text-foreground"
          />
        </div>
        <button
          type="submit"
          className="type-ui inline-flex min-h-12 items-center border-[1.5px] border-foreground px-4 py-3 font-bold text-foreground hover:bg-foreground hover:text-background"
        >
          Buscar
        </button>
      </form>

      {notice ? (
        <p role={notice.kind === 'error' ? 'alert' : 'status'} className="type-ui border-l-4 border-rule pl-4 text-foreground">
          {notice.text}
        </p>
      ) : null}

      {accounts.isPending ? (
        <Skeleton label="Carregando contas…" variant="list" />
      ) : accounts.isError || !data ? (
        <ErrorState error={accounts.error} onRetry={() => void accounts.refetch()} />
      ) : data.items.length === 0 ? (
        <p className="type-body text-body">Nenhuma conta encontrada.</p>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full border-t-2 border-rule text-left">
            <caption className="sr-only">Contas cadastradas</caption>
            <thead>
              <tr className="type-label text-foreground">
                <th scope="col" className="py-3 pr-4">E-mail</th>
                <th scope="col" className="py-3 pr-4">Papel</th>
                <th scope="col" className="py-3 pr-4">Cadastro</th>
                <th scope="col" className="py-3 pr-4">Último acesso</th>
                <th scope="col" className="py-3">Ações</th>
              </tr>
            </thead>
            <tbody>
              {data.items.map((account) => {
                const isSelf = account.id === selfId
                const isAdmin = account.role === 'admin'
                const actions: AccountAction[] = [
                  isAdmin ? 'demote' : 'promote',
                  'revoke-sessions',
                  'delete',
                ].filter((a) => !(isSelf && (a === 'demote' || a === 'delete'))) as AccountAction[]
                return (
                  <tr key={account.id} className="type-ui border-t border-border align-top">
                    <th scope="row" className="py-3 pr-4 font-bold text-foreground">
                      {account.email}
                      {isSelf ? <span className="font-normal text-muted-foreground"> (você)</span> : null}
                    </th>
                    <td className="py-3 pr-4">{isAdmin ? 'Administrador' : 'Aprendiz'}</td>
                    <td className="py-3 pr-4">{dateFormat.format(new Date(account.createdAt))}</td>
                    <td className="py-3 pr-4">
                      {account.lastSeenAt ? dateTimeFormat.format(new Date(account.lastSeenAt)) : '—'}
                    </td>
                    <td className="py-1">
                      <div className="flex flex-wrap items-center gap-x-4">
                        {actions.map((action) => {
                          const asking = pending?.id === account.id && pending.action === action
                          const label = labels[action]
                          return asking ? (
                            <span key={action} className="inline-flex items-center gap-3">
                              <button
                                type="button"
                                className={confirmButton}
                                disabled={act.isPending}
                                aria-label={`${label.confirm} de ${account.email}`}
                                onClick={() => request(account, action)}
                              >
                                {label.confirm}
                              </button>
                              <button type="button" className={actionButton} onClick={() => setPending(null)}>
                                Cancelar
                              </button>
                            </span>
                          ) : (
                            <button
                              key={action}
                              type="button"
                              className={actionButton}
                              disabled={act.isPending}
                              aria-label={`${label.verb} ${account.email}`}
                              onClick={() => request(account, action)}
                            >
                              {label.verb}
                            </button>
                          )
                        })}
                      </div>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}

      {data ? <Pager page={data.page} pageSize={data.pageSize} total={data.total} onPage={setPage} /> : null}
    </section>
  )
}
