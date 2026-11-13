import { Link, Route, Routes } from 'react-router'

import { CoursePage } from '@/pages/CoursePage'
import { HomePage } from '@/pages/HomePage'
import { LessonPage } from '@/pages/LessonPage'
import { ModulePage } from '@/pages/ModulePage'
import { TrailPage } from '@/pages/TrailPage'

function App() {
  return (
    <div className="min-h-svh bg-background text-foreground">
      <header className="border-b">
        <div className="mx-auto flex max-w-3xl items-center px-6 py-4">
          <Link
            to="/"
            className="font-heading text-lg font-semibold text-foreground"
          >
            Caminhos da Fé
          </Link>
        </div>
      </header>
      <main className="mx-auto max-w-3xl px-6 py-10">
        <Routes>
          <Route index element={<HomePage />} />
          <Route path="trilhas/:trailId">
            <Route index element={<TrailPage />} />
            <Route path="cursos/:courseId">
              <Route index element={<CoursePage />} />
              <Route path="modulos/:moduleId">
                <Route index element={<ModulePage />} />
                <Route path="licoes/:lessonId" element={<LessonPage />} />
              </Route>
            </Route>
          </Route>
        </Routes>
      </main>
    </div>
  )
}

export default App
