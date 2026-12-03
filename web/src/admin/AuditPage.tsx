/**
 * AuditPage — auditoria (`/admin/auditoria`): registros das ações
 * administrativas, mais recentes primeiro, com filtro por ação e por conta
 * autora. Somente leitura.
 */
import { useQuery } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'

import { ErrorState } from '@/components/ErrorState'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'

import { fetchAdminAudit } from './adminApi'
import { Pager } from './Pager'

const PAGE_SIZE = 25

const dateTimeFormat = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'medium' })

const actionLabels: Record<string, string> = {
  'account.promote': 'Promover conta',
  'account.demote': 'Rebaixar conta',
  'account.revoke_sessions': 'Revogar sessões',
  'account.delete': 'Excluir conta',
  'report.state': 'Mudar estado de reporte',
  'token.create': 'Criar token',
  'token.rename': 'Renomear token',
  'token.revoke': 'Revogar token',
}

const field =
  'type-ui block min-h-12 border-[1.5px] border-foreground bg-background px-3 py-3 text-foreground'

export default function AuditPage() {
  useDocumentTitle('Auditoria', 'Administração')
  const [action, setAction] = useState('')
  const [accountDraft, setAccountDraft] = useState('')
  const [accountId, setAccountId] = useState('')
  const [page, setPage] = useState(1)

  const audit = useQuery({
    queryKey: ['admin', 'audit', action, accountId, page],
    queryFn: () => fetchAdminAudit({ action, accountId, page, pageSize: PAGE_SIZE }),
  })

  function onFilter(event: FormEvent) {
    event.preventDefault()
    setAccountId(accountDraft.trim())
    setPage(1)
  }

  const data = audit.data

  return (
    <section className="space-y-8">
      <h1 className="type-headline text-foreground">Auditoria</h1>

      <form onSubmit={onFilter} className="flex flex-wrap items-end gap-4">
        <div className="space-y-2">
          <label htmlFor="audit-action" className="type-label block text-foreground">
            Ação
          </label>
          <select
            id="audit-action"
            value={action}
            onChange={(event) => {
              setAction(event.target.value)
              setPage(1)
            }}
            className={field}
          >
            <option value="">Todas</option>
            {Object.entries(actionLabels).map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </div>
        <div className="space-y-2">
          <label htmlFor="audit-account" className="type-label block text-foreground">
            Conta autora (id)
          </label>
          <input
            id="audit-account"
            type="text"
            autoComplete="off"
            value={accountDraft}
            onChange={(event) => setAccountDraft(event.target.value)}
            className={`${field} w-80 max-w-full`}
          />
        </div>
        <button
          type="submit"
          className="type-ui inline-flex min-h-12 items-center border-[1.5px] border-foreground px-4 py-3 font-bold text-foreground hover:bg-foreground hover:text-background"
        >
          Filtrar
        </button>
      </form>

      {audit.isPending ? (
        <Skeleton label="Carregando auditoria…" variant="list" />
      ) : audit.isError || !data ? (
        <ErrorState onRetry={() => void audit.refetch()}>
          <p>Confira o filtro de conta (um id válido) e tente de novo.</p>
        </ErrorState>
      ) : data.items.length === 0 ? (
        <p className="type-body text-body">Nenhum registro encontrado.</p>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full border-t-2 border-rule text-left">
            <caption className="sr-only">Registros de auditoria</caption>
            <thead>
              <tr className="type-label text-foreground">
                <th scope="col" className="py-3 pr-4">Data</th>
                <th scope="col" className="py-3 pr-4">Ação</th>
                <th scope="col" className="py-3 pr-4">Alvo</th>
                <th scope="col" className="py-3 pr-4">Conta autora</th>
                <th scope="col" className="py-3">Canal</th>
              </tr>
            </thead>
            <tbody>
              {data.items.map((entry) => (
                <tr key={entry.id} className="type-ui border-t border-border align-top">
                  <td className="py-3 pr-4">{dateTimeFormat.format(new Date(entry.createdAt))}</td>
                  <th scope="row" className="py-3 pr-4 font-bold text-foreground">
                    {actionLabels[entry.action] ?? entry.action}
                    <span className="block font-normal text-muted-foreground">{entry.summary}</span>
                  </th>
                  <td className="py-3 pr-4 break-all">
                    {entry.targetType} {entry.targetId}
                  </td>
                  <td className="py-3 pr-4 break-all">{entry.accountId}</td>
                  <td className="py-3">{entry.channel}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {data ? <Pager page={data.page} pageSize={data.pageSize} total={data.total} onPage={setPage} /> : null}
    </section>
  )
}
