/**
 * Problem — erro de uma ação do CMS, em linguagem de quem edita.
 *
 * Props
 * - error: unknown — o erro lançado pela API (AdminError) ou outro.
 * - yourText?: string — o texto local que ainda não foi salvo (mostrado no 409).
 * - onReload?: () => void — recarrega a versão mais nova (409).
 * - reloading?: boolean
 */
import { AdminError, type ContentIssue } from '../adminApi'
import { buttonPrimary } from './styles'

export function IssueList({ issues, title }: { issues: ContentIssue[]; title: string }) {
  if (issues.length === 0) {
    return null
  }
  return (
    <section aria-label={title} className="space-y-3 border-l-[3px] border-foreground pl-4">
      <h3 className="type-section text-foreground">{title}</h3>
      <ul className="space-y-2">
        {issues.map((issue, index) => (
          <li key={`${issue.code}-${index}`} className="type-ui text-foreground">
            {issue.field ? <code className="mr-2 font-mono text-[0.8125rem] font-bold">{issue.field}</code> : null}
            {issue.message}
          </li>
        ))}
      </ul>
    </section>
  )
}

export function Problem({
  error,
  yourText,
  onReload,
  reloading,
}: {
  error: unknown
  yourText?: string
  onReload?: () => void
  reloading?: boolean
}) {
  if (!error) {
    return null
  }
  if (error instanceof AdminError && error.code === 'conflict') {
    const base = error.details?.baseVersionId
    const current = error.details?.currentVersionId
    return (
      <section role="alert" className="space-y-4 border-2 border-foreground p-5">
        <h2 className="type-title text-foreground">Outra edição foi salva antes da sua</h2>
        <p className="type-body max-w-[640px] text-body">
          Alguém salvou este documento depois de você abri-lo
          {base !== undefined && current !== undefined ? ` (você partiu da versão ${base}; a mais recente é a ${current})` : ''}
          . Seu texto ainda não foi salvo, para não apagar o trabalho da outra pessoa.
        </p>
        {onReload ? (
          <button type="button" onClick={onReload} disabled={reloading} className={buttonPrimary}>
            Recarregar a versão mais nova
          </button>
        ) : null}
        {yourText ? (
          <details className="type-ui">
            <summary className="min-h-11 cursor-pointer py-2 font-bold text-foreground">
              Ver o texto que você escreveu (para copiar antes de recarregar)
            </summary>
            <textarea
              readOnly
              value={yourText}
              rows={10}
              aria-label="Seu texto não salvo"
              className="mt-2 block w-full border-[1.5px] border-border bg-background p-3 font-mono text-[0.875rem]"
            />
          </details>
        ) : null}
      </section>
    )
  }
  if (error instanceof AdminError && error.code === 'validation_failed') {
    return (
      <div role="alert" className="space-y-3">
        <p className="type-title text-foreground">
          <span aria-hidden="true">✕ </span>O conteúdo não passou na validação
        </p>
        <p className="type-ui text-body">Corrija os pontos abaixo e tente de novo. Nada foi alterado.</p>
        <IssueList issues={error.details?.issues ?? []} title="O que corrigir" />
      </div>
    )
  }
  const message =
    error instanceof AdminError && error.details?.message
      ? error.details.message
      : 'Não foi possível concluir a ação. Tente de novo.'
  return (
    <p role="alert" className="type-ui text-foreground">
      <span aria-hidden="true">✕ </span>
      {message}
    </p>
  )
}
