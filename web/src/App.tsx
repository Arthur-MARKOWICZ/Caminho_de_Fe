import { Link, Route, Routes } from 'react-router'

import { CoursePage } from '@/pages/CoursePage'
import { HomePage } from '@/pages/HomePage'
import { LessonPage } from '@/pages/LessonPage'
import { ModulePage } from '@/pages/ModulePage'
import { QuizPage } from '@/pages/QuizPage'
import { ReviewPage } from '@/pages/ReviewPage'
import { TrailPage } from '@/pages/TrailPage'

function App() {
  return (
    <div className="min-h-svh bg-background text-foreground">
      <header className="border-b">
        <nav className="mx-auto flex max-w-3xl items-center justify-between px-6 py-4">
          <Link
            to="/"
            className="font-heading text-lg font-semibold text-foreground"
          >
            Caminhos da Fé
          </Link>
          <Link
            to="/revisar"
            className="text-sm font-medium text-muted-foreground hover:text-foreground"
          >
            Para revisar
          </Link>
        </nav>
      </header>
      <main className="mx-auto max-w-3xl px-6 py-10">
        <Routes>
          <Route index element={<HomePage />} />
          <Route path="revisar" element={<ReviewPage />} />
          <Route path="trilhas/:trailId">
            <Route index element={<TrailPage />} />
            <Route path="cursos/:courseId">
              <Route index element={<CoursePage />} />
              <Route path="modulos/:moduleId">
                <Route index element={<ModulePage />} />
                <Route path="licoes/:lessonId" element={<LessonPage />} />
                <Route
                  path="licoes/:lessonId/quiz"
                  element={<QuizPage />}
                />
              </Route>
            </Route>
          </Route>
        </Routes>
      </main>
    </div>
  )
}

export default App
