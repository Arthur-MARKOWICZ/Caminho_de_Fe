/**
 * ContentListPage — conteúdo (`/admin/conteudo`): a fila "Em revisão" (mais
 * antigo primeiro) e as listas por tipo, com estado, autor e canal da última
 * edição.
 */
import { useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router'

import { ErrorState } from '@/components/ErrorState'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'

import { fetchContentItems } from '../adminApi'
import { editPath, oldestFirst, typeLabels, type ItemType } from './documents'
import { buttonPrimary, dateTimeFormat } from './styles'
import { StateTag } from './ui'

type Tab = { key: string; label: string; type?: ItemType }

const tabs: Tab[] = [
  { key: 'revisao', label: 'Em revisão' },
  { key: 'lesson', label: 'Lições', type: 'lesson' },
  { key: 'quiz', label: 'Quizzes', type: 'quiz' },
  { key: 'glossary', label: 'Glossário', type: 'glossary' },
  { key: 'library', label: 'Biblioteca', type: 'library' },
  { key: 'timeline', label: 'Linha do tempo', type: 'timeline' },
  { key: 'prayer', label: 'Orações', type: 'prayer' },
  { key: 'saint', label: 'Santos', type: 'saint' },
  { key: 'devotion', label: 'Devoções', type: 'devotion' },
  { key: 'virtue', label: 'Virtudes', type: 'virtue' },
  { key: 'sin', label: 'Pecados capitais', type: 'sin' },
  { key: 'catalog', label: 'Catálogo', type: 'catalog' },
  { key: 'library_categories', label: 'Categorias', type: 'library_categories' },
]

export default function ContentListPage() {
  useDocumentTitle('Conteúdo', 'Administração')
  const [params] = useSearchParams()
  const tab = tabs.find((t) => t.key === params.get('tipo')) ?? tabs[0]
  const queue = tab.key === 'revisao'

  const items = useQuery({
    queryKey: ['admin', 'content', 'items', tab.key],
    queryFn: () => fetchContentItems(queue ? { state: 'in_review' } : { type: tab.type }),
  })

  const rows = items.data ? (queue ? oldestFirst(items.data) : items.data) : []

  return (
    <section className="space-y-8">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <h1 className="type-headline text-foreground">Conteúdo</h1>
        <Link to="/admin/conteudo/novo" className={buttonPrimary}>
          Novo documento
        </Link>
      </div>

      <nav aria-label="Tipos de conteúdo" className="flex flex-wrap gap-x-6 border-b border-border">
        {tabs.map((t) => (
          <Link
            key={t.key}
            to={`/admin/conteudo?tipo=${t.key}`}
            aria-current={t.key === tab.key ? 'page' : undefined}
            className="type-ui inline-flex min-h-11 items-center border-b-[3px] border-transparent text-muted-foreground hover:text-foreground aria-[current=page]:border-primary aria-[current=page]:text-foreground"
          >
            {t.label}
          </Link>
        ))}
      </nav>

      {queue ? (
        <p className="type-ui max-w-[640px] text-muted-foreground">
          Itens enviados para revisão, do mais antigo para o mais novo. Abra um para ver o que mudou, publicar ou devolver com uma nota.
        </p>
      ) : null}

      {items.isPending ? (
        <Skeleton label="Carregando conteúdo…" variant="list" />
      ) : items.isError ? (
        <ErrorState error={items.error} onRetry={() => void items.refetch()} />
      ) : rows.length === 0 ? (
        <p className="type-body text-body">
          {queue ? 'Nada esperando revisão.' : 'Nenhum documento deste tipo ainda.'}
        </p>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full border-t-2 border-rule text-left">
            <caption className="sr-only">{queue ? 'Itens em revisão' : tab.label}</caption>
            <thead>
              <tr className="type-label text-foreground">
                <th scope="col" className="py-3 pr-4">Documento</th>
                <th scope="col" className="py-3 pr-4">Tipo</th>
                <th scope="col" className="py-3 pr-4">Estado</th>
                <th scope="col" className="py-3 pr-4">Autor</th>
                <th scope="col" className="py-3 pr-4">Canal</th>
                <th scope="col" className="py-3">{queue ? 'Enviado em' : 'Atualizado em'}</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr key={row.path} className="type-ui border-t border-border align-middle">
                  <th scope="row" className="py-3 pr-4 font-bold break-all text-foreground">
                    <Link to={editPath(row.path)} className="inline-flex min-h-11 items-center underline decoration-1 underline-offset-4 hover:decoration-2">
                      {row.path}
                    </Link>
                  </th>
                  <td className="py-3 pr-4">{typeLabels[row.type]}</td>
                  <td className="py-3 pr-4">
                    <StateTag state={row.state} />
                  </td>
                  <td className="py-3 pr-4 break-all" title={row.authorId}>
                    {row.authorId ? row.authorId.slice(0, 8) : '—'}
                  </td>
                  <td className="py-3 pr-4">{row.channel ?? '—'}</td>
                  <td className="py-3">{dateTimeFormat.format(new Date(row.updatedAt))}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
