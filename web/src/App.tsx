import { Link, Route, Routes } from 'react-router'

import { CoursePage } from '@/pages/CoursePage'
import { FavoritesPage } from '@/pages/FavoritesPage'
import { GlossaryPage } from '@/pages/GlossaryPage'
import { HomePage } from '@/pages/HomePage'
import { LessonPage } from '@/pages/LessonPage'
import { LibraryEntryPage } from '@/pages/LibraryEntryPage'
import { LibraryPage } from '@/pages/LibraryPage'
import { ModulePage } from '@/pages/ModulePage'
import { QuizPage } from '@/pages/QuizPage'
import { ReviewPage } from '@/pages/ReviewPage'
import { TimelineEventPage } from '@/pages/TimelineEventPage'
import { TimelinePage } from '@/pages/TimelinePage'
import { TrailPage } from '@/pages/TrailPage'

const navLinkClass =
  'text-sm font-medium text-muted-foreground hover:text-foreground'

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
          <div className="flex items-center gap-4">
            <Link to="/biblioteca" className={navLinkClass}>
              Biblioteca
            </Link>
            <Link to="/glossario" className={navLinkClass}>
              Glossário
            </Link>
            <Link to="/linha-do-tempo" className={navLinkClass}>
              Linha do tempo
            </Link>
            <Link to="/revisar" className={navLinkClass}>
              Para revisar
            </Link>
            <Link to="/favoritos" className={navLinkClass}>
              Favoritos
            </Link>
          </div>
        </nav>
      </header>
      <main className="mx-auto max-w-3xl px-6 py-10">
        <Routes>
          <Route index element={<HomePage />} />
          <Route path="revisar" element={<ReviewPage />} />
          <Route path="favoritos" element={<FavoritesPage />} />
          <Route path="biblioteca" element={<LibraryPage />} />
          <Route path="biblioteca/:entryId" element={<LibraryEntryPage />} />
          <Route path="glossario" element={<GlossaryPage />} />
          <Route path="linha-do-tempo" element={<TimelinePage />} />
          <Route path="linha-do-tempo/:eventId" element={<TimelineEventPage />} />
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
