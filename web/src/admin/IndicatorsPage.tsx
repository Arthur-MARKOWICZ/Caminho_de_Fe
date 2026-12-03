/**
 * IndicatorsPage — indicadores de uso (`/admin/indicadores`): os mesmos três
 * agregados anônimos de `server metrics`. Contagens abaixo de 5 chegam
 * mascaradas como "<5" e as frações derivadas delas não chegam; a tela só
 * mostra o que a API entrega.
 */
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { ErrorState } from '@/components/ErrorState'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'

import {
  fetchActiveMetrics,
  fetchCompletionMetrics,
  fetchQuizMetrics,
  type MaskedCount,
} from './adminApi'

const ACTIVE_DAYS = 30
const QUIZ_LIMIT = 20

const percent = (value: number | undefined) => (value === undefined ? '—' : `${Math.round(value * 100)}%`)
const count = (value: MaskedCount) => String(value)

function Section<T>({
  title,
  query,
  render,
}: {
  title: string
  query: { isPending: boolean; isError: boolean; data: T[] | undefined; error: unknown; refetch: () => unknown }
  render: (rows: T[]) => ReactNode
}) {
  return (
    <section className="space-y-4">
      <h2 className="type-title text-foreground">{title}</h2>
      {query.isPending ? (
        <Skeleton label="Carregando…" variant="list" />
      ) : query.isError || !query.data ? (
        <ErrorState error={query.error} onRetry={() => void query.refetch()} />
      ) : query.data.length === 0 ? (
        <p className="type-body text-body">Ainda não há dados.</p>
      ) : (
        <div className="overflow-x-auto">{render(query.data)}</div>
      )}
    </section>
  )
}

const th = 'py-3 pr-4'

export default function IndicatorsPage() {
  useDocumentTitle('Indicadores', 'Administração')
  const active = useQuery({ queryKey: ['admin', 'metrics', 'active', ACTIVE_DAYS], queryFn: () => fetchActiveMetrics(ACTIVE_DAYS) })
  const completion = useQuery({ queryKey: ['admin', 'metrics', 'completion'], queryFn: fetchCompletionMetrics })
  const quiz = useQuery({ queryKey: ['admin', 'metrics', 'quiz', QUIZ_LIMIT], queryFn: () => fetchQuizMetrics(QUIZ_LIMIT) })

  return (
    <div className="space-y-10">
      <header className="space-y-2">
        <h1 className="type-headline text-foreground">Indicadores</h1>
        <p className="type-ui text-muted-foreground">
          Agregados anônimos: nunca há conta, e-mail ou id. Contagens abaixo de 5 aparecem como “&lt;5” e as taxas
          derivadas delas são omitidas.
        </p>
      </header>

      <Section
        title={`Aprendizes ativos por dia (últimos ${ACTIVE_DAYS} dias)`}
        query={active}
        render={(rows) => (
          <table className="w-full border-t-2 border-rule text-left">
            <caption className="sr-only">Aprendizes ativos por dia</caption>
            <thead>
              <tr className="type-label text-foreground">
                <th scope="col" className={th}>Dia</th>
                <th scope="col" className={th}>Ativos</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr key={row.day} className="type-ui border-t border-border">
                  <th scope="row" className="py-3 pr-4 font-normal">{row.day}</th>
                  <td className="py-3 pr-4">{count(row.active)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      />

      <Section
        title="Conclusão por trilha"
        query={completion}
        render={(rows) => (
          <table className="w-full border-t-2 border-rule text-left">
            <caption className="sr-only">Conclusão por trilha</caption>
            <thead>
              <tr className="type-label text-foreground">
                <th scope="col" className={th}>Trilha</th>
                <th scope="col" className={th}>Iniciaram</th>
                <th scope="col" className={th}>Concluíram</th>
                <th scope="col" className={th}>Taxa</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((trail) => (
                <tr key={trail.trail} className="type-ui border-t border-border align-top">
                  <th scope="row" className="py-3 pr-4 font-bold text-foreground">
                    {trail.trail}
                    <ul className="font-normal text-muted-foreground">
                      {trail.lessons.map((lesson) => (
                        <li key={lesson.lesson}>
                          {lesson.lesson}: {count(lesson.completed)} conclusões
                        </li>
                      ))}
                    </ul>
                  </th>
                  <td className="py-3 pr-4">{count(trail.started)}</td>
                  <td className="py-3 pr-4">{count(trail.completed)}</td>
                  <td className="py-3 pr-4">{percent(trail.rate)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      />

      <Section
        title="Erro por questão de quiz"
        query={quiz}
        render={(rows) => (
          <table className="w-full border-t-2 border-rule text-left">
            <caption className="sr-only">Erro por questão de quiz</caption>
            <thead>
              <tr className="type-label text-foreground">
                <th scope="col" className={th}>Quiz</th>
                <th scope="col" className={th}>Questão</th>
                <th scope="col" className={th}>Respostas</th>
                <th scope="col" className={th}>Erro</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr key={`${row.quiz}/${row.question}`} className="type-ui border-t border-border">
                  <th scope="row" className="py-3 pr-4 font-normal">{row.quiz}</th>
                  <td className="py-3 pr-4">{row.question}</td>
                  <td className="py-3 pr-4">{count(row.answers)}</td>
                  <td className="py-3 pr-4">{percent(row.wrongRate)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      />
    </div>
  )
}
