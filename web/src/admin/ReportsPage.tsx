/**
 * ReportsPage — reportes de erro de conteúdo (`/admin/reportes`): lista
 * paginada com filtro por estado e tipo, mudança de estado com nota opcional e
 * link para o item. Se a mudança falha, mostra o erro e a lista segue como
 * estava (a lista só muda depois que a API confirma).
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { Link } from 'react-router'

import { ErrorState } from '@/components/ErrorState'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'

import { fetchAdminReports, setReportState, type AdminReport, type ReportState } from './adminApi'
import { editPath } from './content/documents'
import { Pager } from './Pager'

const PAGE_SIZE = 25

const dateTimeFormat = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' })

const stateLabels: Record<ReportState, string> = { open: 'Aberto', resolved: 'Resolvido', dismissed: 'Descartado' }
const kindLabels: Record<AdminReport['kind'], string> = {
  lesson: 'Lição',
  quiz: 'Quiz',
  library: 'Biblioteca',
  glossary: 'Glossário',
  timeline: 'Linha do tempo',
}
const problemLabels: Record<AdminReport['problem'], string> = {
  doctrinal: 'Doutrinário',
  historical: 'Histórico',
  typo: 'Erro de digitação',
  other: 'Outro',
}
const actions: Record<ReportState, { state: ReportState; label: string }[]> = {
  open: [
    { state: 'resolved', label: 'Resolver' },
    { state: 'dismissed', label: 'Descartar' },
  ],
  resolved: [{ state: 'open', label: 'Reabrir' }],
  dismissed: [{ state: 'open', label: 'Reabrir' }],
}

// Página pública do item (só onde a rota não depende do catálogo) e arquivo no CMS.
const publicPaths: Partial<Record<AdminReport['kind'], string>> = {
  library: '/biblioteca/',
  glossary: '/glossario/',
  timeline: '/linha-do-tempo/',
}
const contentPaths: Record<AdminReport['kind'], (id: string) => string> = {
  lesson: (id) => `lessons/${id}.md`,
  quiz: (id) => `quizzes/${id}.yaml`,
  library: (id) => `library/${id}.md`,
  glossary: (id) => `glossary/${id}.md`,
  timeline: (id) => `timeline/${id}.md`,
}

const field = 'type-ui block min-h-12 border-[1.5px] border-foreground bg-background px-3 py-3 text-foreground'
const actionButton =
  'type-ui inline-flex min-h-11 items-center border-[1.5px] border-foreground px-3 font-bold text-foreground hover:bg-foreground hover:text-background disabled:opacity-40'
const linkClass = 'type-ui inline-flex min-h-11 items-center font-bold text-primary hover:underline'

function ReportItem({ report, onChange, busy }: { report: AdminReport; onChange: (state: ReportState, note: string) => void; busy: boolean }) {
  const [note, setNote] = useState('')
  const publicBase = publicPaths[report.kind]
  return (
    <li className="space-y-3 border-t border-border py-4">
      <p className="type-ui text-muted-foreground">
        {dateTimeFormat.format(new Date(report.createdAt))} · {kindLabels[report.kind]} · {problemLabels[report.problem]}
      </p>
      <p className="type-ui font-bold text-foreground">
        <span className="sr-only">Estado: </span>
        {stateLabels[report.state]} · <span className="break-all">{report.itemId}</span>
      </p>
      <p className="type-body max-w-[640px] whitespace-pre-line text-body">{report.body}</p>
      {report.email ? <p className="type-ui text-muted-foreground">Retorno: {report.email}</p> : null}
      {report.note ? <p className="type-ui text-foreground">Nota: {report.note}</p> : null}
      <div className="flex flex-wrap items-center gap-x-4">
        {publicBase ? (
          <Link to={`${publicBase}${encodeURIComponent(report.itemId)}`} className={linkClass}>
            Ver página <span className="sr-only">de {report.itemId}</span>
          </Link>
        ) : null}
        <Link to={editPath(contentPaths[report.kind](report.itemId))} className={linkClass}>
          Abrir no editor <span className="sr-only">{report.itemId}</span>
        </Link>
      </div>
      <div className="flex flex-wrap items-end gap-4">
        <div className="space-y-2">
          <label htmlFor={`note-${report.id}`} className="type-label block text-foreground">
            Nota (opcional) <span className="sr-only">do reporte {report.id}</span>
          </label>
          <input
            id={`note-${report.id}`}
            type="text"
            maxLength={1000}
            value={note}
            onChange={(event) => setNote(event.target.value)}
            className={`${field} w-80 max-w-full`}
          />
        </div>
        {actions[report.state].map((a) => (
          <button
            key={a.state}
            type="button"
            className={actionButton}
            disabled={busy}
            aria-label={`${a.label} reporte ${report.id}`}
            onClick={() => onChange(a.state, note.trim())}
          >
            {a.label}
          </button>
        ))}
      </div>
    </li>
  )
}

export default function ReportsPage() {
  useDocumentTitle('Reportes', 'Administração')
  const queryClient = useQueryClient()
  const [state, setState] = useState<ReportState | ''>('')
  const [kind, setKind] = useState<AdminReport['kind'] | ''>('')
  const [page, setPage] = useState(1)
  const [error, setError] = useState<string | null>(null)

  const reports = useQuery({
    queryKey: ['admin', 'reports', state, kind, page],
    queryFn: () => fetchAdminReports({ state: state || undefined, kind: kind || undefined, page, pageSize: PAGE_SIZE }),
  })

  const change = useMutation({
    mutationFn: ({ id, next, note }: { id: number; next: ReportState; note: string }) => setReportState(id, next, note),
    onMutate: () => setError(null),
    onError: () => setError('Não foi possível mudar o estado do reporte. O estado anterior foi mantido.'),
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: ['admin', 'reports'] })
      void queryClient.invalidateQueries({ queryKey: ['admin', 'audit'] })
    },
  })

  const data = reports.data

  return (
    <section className="space-y-8">
      <h1 className="type-headline text-foreground">Reportes</h1>

      <div className="flex flex-wrap items-end gap-4">
        <div className="space-y-2">
          <label htmlFor="reports-state" className="type-label block text-foreground">
            Estado
          </label>
          <select
            id="reports-state"
            value={state}
            onChange={(event) => {
              setState(event.target.value as ReportState | '')
              setPage(1)
            }}
            className={field}
          >
            <option value="">Todos</option>
            {Object.entries(stateLabels).map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </div>
        <div className="space-y-2">
          <label htmlFor="reports-kind" className="type-label block text-foreground">
            Tipo de conteúdo
          </label>
          <select
            id="reports-kind"
            value={kind}
            onChange={(event) => {
              setKind(event.target.value as AdminReport['kind'] | '')
              setPage(1)
            }}
            className={field}
          >
            <option value="">Todos</option>
            {Object.entries(kindLabels).map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </div>
      </div>

      {error ? (
        <p role="alert" className="type-ui border-l-4 border-rule pl-4 text-foreground">
          {error}
        </p>
      ) : null}

      {reports.isPending ? (
        <Skeleton label="Carregando reportes…" variant="list" />
      ) : reports.isError || !data ? (
        <ErrorState error={reports.error} onRetry={() => void reports.refetch()} />
      ) : data.items.length === 0 ? (
        <p className="type-body text-body">Nenhum reporte encontrado.</p>
      ) : (
        <ul>
          {data.items.map((report) => (
            <ReportItem
              key={report.id}
              report={report}
              busy={change.isPending}
              onChange={(next, note) => change.mutate({ id: report.id, next, note })}
            />
          ))}
        </ul>
      )}

      {data ? <Pager page={data.page} pageSize={data.pageSize} total={data.total} onPage={setPage} /> : null}
    </section>
  )
}
