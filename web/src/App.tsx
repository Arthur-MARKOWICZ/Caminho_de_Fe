import { lazy, Suspense, type MouseEvent } from 'react'
import { Route, Routes, useLocation } from 'react-router'

import { ErrorBoundary } from '@/components/ErrorBoundary'
import { NotFound } from '@/components/NotFound'
import { RouteFocus } from '@/components/RouteFocus'
import { SiteFooter } from '@/components/SiteFooter'
import { SiteHeader } from '@/components/SiteHeader'
import { Skeleton } from '@/components/Skeleton'
import { SessionSync } from '@/lib/session'

import { AuthPage } from '@/pages/AuthPage'
import { CoursePage } from '@/pages/CoursePage'
import { DevotionPage } from '@/pages/DevotionPage'
import { DevotionsPage } from '@/pages/DevotionsPage'
import { FavoritesPage } from '@/pages/FavoritesPage'
import { GlossaryPage } from '@/pages/GlossaryPage'
import { HomePage } from '@/pages/HomePage'
import { LessonPage } from '@/pages/LessonPage'
import { LibraryEntryPage } from '@/pages/LibraryEntryPage'
import { LibraryPage } from '@/pages/LibraryPage'
import { ModulePage } from '@/pages/ModulePage'
import { PrayerPage } from '@/pages/PrayerPage'
import { PrayersPage } from '@/pages/PrayersPage'
import { PrivacyPage } from '@/pages/PrivacyPage'
import { QuizPage } from '@/pages/QuizPage'
import { SaintPage } from '@/pages/SaintPage'
import { SaintsPage } from '@/pages/SaintsPage'
import { SearchPage } from '@/pages/SearchPage'
import { SinPage } from '@/pages/SinPage'
import { SinsPage } from '@/pages/SinsPage'
import { ReviewPage } from '@/pages/ReviewPage'
import { TimelineEventPage } from '@/pages/TimelineEventPage'
import { TimelinePage } from '@/pages/TimelinePage'
import { TrailPage } from '@/pages/TrailPage'
import { VirtuePage } from '@/pages/VirtuePage'
import { VirtuesPage } from '@/pages/VirtuesPage'

// A área administrativa fica fora do pacote inicial: só carrega em /admin/*.
const AdminArea = lazy(() => import('@/admin/AdminArea'))

function focusMain(event: MouseEvent<HTMLAnchorElement>) {
  event.preventDefault()
  document.getElementById('conteudo')?.focus()
}

function App() {
  const location = useLocation()
  return (
    <div className="min-h-svh bg-background text-foreground">
      <a
        href="#conteudo"
        onClick={focusMain}
        className="type-ui sr-only z-50 bg-primary px-4 py-3 font-bold text-primary-foreground focus:not-sr-only focus:fixed focus:top-2 focus:left-2"
      >
        Pular para o conteúdo
      </a>
      <SessionSync />
      <SiteHeader />
      <RouteFocus />
      <main
        id="conteudo"
        tabIndex={-1}
        className="page-grid py-8 outline-none md:py-10"
      >
        <div className="col-span-12 min-w-0">
          <ErrorBoundary key={location.pathname}>
            <Routes>
              <Route index element={<HomePage />} />
              <Route path="entrar" element={<AuthPage mode="login" />} />
              <Route path="criar-conta" element={<AuthPage mode="register" />} />
              <Route path="revisar" element={<ReviewPage />} />
              <Route path="favoritos" element={<FavoritesPage />} />
              <Route path="privacidade" element={<PrivacyPage />} />
              <Route path="busca" element={<SearchPage />} />
              <Route path="biblioteca" element={<LibraryPage />} />
              <Route path="biblioteca/:entryId" element={<LibraryEntryPage />} />
              <Route path="glossario/:termId?" element={<GlossaryPage />} />
              <Route path="linha-do-tempo" element={<TimelinePage />} />
              <Route path="linha-do-tempo/:eventId" element={<TimelineEventPage />} />
              <Route path="oracoes" element={<PrayersPage />} />
              <Route path="oracoes/:prayerId" element={<PrayerPage />} />
              <Route path="santos" element={<SaintsPage />} />
              <Route path="santos/:saintId" element={<SaintPage />} />
              <Route path="pecados-capitais" element={<SinsPage />} />
              <Route path="pecados-capitais/:sinId" element={<SinPage />} />
              <Route path="devocoes" element={<DevotionsPage />} />
              <Route path="devocoes/:devotionId" element={<DevotionPage />} />
              <Route path="virtudes" element={<VirtuesPage />} />
              <Route path="virtudes/:virtueId" element={<VirtuePage />} />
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
              <Route
                path="admin/*"
                element={
                  <Suspense fallback={<Skeleton />}>
                    <AdminArea />
                  </Suspense>
                }
              />
              <Route path="*" element={<NotFound />} />
            </Routes>
          </ErrorBoundary>
        </div>
      </main>
      <SiteFooter />
    </div>
  )
}

export default App
