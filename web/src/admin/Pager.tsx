/**
 * Pager — paginação das listas administrativas.
 *
 * Props
 * - page: number — página atual, a partir de 1.
 * - pageSize: number
 * - total: number — total de registros.
 * - onPage: (page: number) => void
 */
const pagerButton =
  'type-ui inline-flex min-h-11 items-center border-[1.5px] border-foreground px-4 py-2 font-bold text-foreground hover:bg-foreground hover:text-background disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:bg-transparent disabled:hover:text-foreground'

export function Pager({
  page,
  pageSize,
  total,
  onPage,
}: {
  page: number
  pageSize: number
  total: number
  onPage: (page: number) => void
}) {
  const pages = Math.max(1, Math.ceil(total / pageSize))
  return (
    <nav aria-label="Paginação" className="flex flex-wrap items-center gap-4 border-t-2 border-rule pt-4">
      <button type="button" className={pagerButton} disabled={page <= 1} onClick={() => onPage(page - 1)}>
        ← Anterior
      </button>
      <p className="type-ui text-muted-foreground">
        Página {page} de {pages} · {total} {total === 1 ? 'registro' : 'registros'}
      </p>
      <button type="button" className={pagerButton} disabled={page >= pages} onClick={() => onPage(page + 1)}>
        Próxima →
      </button>
    </nav>
  )
}
