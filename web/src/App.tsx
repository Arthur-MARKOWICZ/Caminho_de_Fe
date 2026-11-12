import { useQuery } from '@tanstack/react-query'

import { LessonArticle } from '@/components/LessonArticle'
import { fetchLesson } from '@/lib/api'

const FIXTURE_LESSON_ID = 'primeira-licao'

function App() {
  const lessonQuery = useQuery({
    queryKey: ['lesson', FIXTURE_LESSON_ID],
    queryFn: () => fetchLesson(FIXTURE_LESSON_ID),
  })

  return (
    <div className="min-h-svh bg-background text-foreground">
      <header className="border-b">
        <div className="mx-auto flex max-w-3xl items-center px-6 py-4">
          <p className="font-heading text-lg font-semibold">Caminhos da Fé</p>
        </div>
      </header>
      <main className="mx-auto max-w-3xl px-6 py-10">
        {lessonQuery.isPending ? (
          <p className="text-muted-foreground">Carregando a lição…</p>
        ) : null}
        {lessonQuery.isError ? (
          <p className="text-destructive">
            Não foi possível carregar a lição. Confirme que a API local está no ar.
          </p>
        ) : null}
        {lessonQuery.data ? (
          <LessonArticle
            title={lessonQuery.data.title}
            bodyMarkdown={lessonQuery.data.bodyMarkdown}
          />
        ) : null}
      </main>
    </div>
  )
}

export default App
