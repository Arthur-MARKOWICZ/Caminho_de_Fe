package com.caminhosdafe.domain

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

// Espelha web/src/lib/catalog.test.ts.
class CatalogTest {
    private fun lesson(id: String, title: String = "Lição ${id.uppercase()}") = Lesson(id, title, 5)

    private val multi = Catalog(
        listOf(
            Trail("t1", "História da Igreja", listOf(Course("c1", "História da Igreja", listOf(
                Module("m1", "Origens", listOf(lesson("a"), lesson("b"))),
                Module("vazio", "Vazio", emptyList()),
                Module("m3", "Idade Média", listOf(lesson("c"), lesson("d"))),
            )))),
            Trail("t2", "Sacramentos", listOf(
                Course("c2", "Iniciação", listOf(Module("m4", "Batismo", listOf(lesson("e"))))),
                Course("c3", "Cura", listOf(Module("m5", "Penitência", listOf(lesson("f"))))),
            )),
        ),
    )

    private fun at(id: String) = multi.firstLessonLocation(id)!!.path
    private fun loc(id: String) = multi.firstLessonLocation(id)!!
    private fun progress(vararg done: String, last: String? = null, quizzes: List<QuizProgress> = emptyList()) =
        Progress.Anonymous.copy(completedLessonIds = done.toList(), lastActivity = last?.let(::at), quizzes = quizzes)

    @Test fun reviewMarksFailedAndPassedWithErrorsOnly() {
        fun q(state: QuizState) = QuizProgress("q", "l", state, 1, 2)
        assertTrue(q(QuizState.Failed).needsReview())
        assertTrue(q(QuizState.PassedWithErrors).needsReview())
        assertFalse(q(QuizState.Perfect).needsReview())
    }

    @Test fun firstLessonLocationFindsOrReturnsNull() {
        assertEquals("Lição C", multi.firstLessonLocation("c")?.title)
        assertNull(multi.firstLessonLocation("fora"))
    }

    @Test fun nextLessonStartsAtUntouchedModule() {
        assertEquals("a", multi.nextLesson(progress(), NextLessonScope("t1", moduleId = "m1"))?.path?.lessonId)
    }

    @Test fun nextLessonPicksFirstIncompleteInCatalogOrder() {
        val scope = NextLessonScope("t1", "c1", "m1")
        assertEquals("b", multi.nextLesson(progress("a"), scope)?.path?.lessonId)
        assertEquals("a", multi.nextLesson(progress("b"), scope)?.path?.lessonId)
    }

    @Test fun nextLessonSkipsEmptyModules() {
        assertEquals(loc("c"), multi.nextLesson(progress("a", "b"), NextLessonScope("t1", "c1", "m1")))
        assertEquals("c", multi.nextLesson(progress(), NextLessonScope("t1", moduleId = "vazio"))?.path?.lessonId)
    }

    @Test fun nextLessonWrapsAndCrossesCoursesButNotTrails() {
        assertEquals("a", multi.nextLesson(progress("c", "d"), NextLessonScope("t1", "c1", "m3"))?.path?.lessonId)
        assertEquals("f", multi.nextLesson(progress("e"), NextLessonScope("t2", "c2", "m4"))?.path?.lessonId)
        assertNull(multi.nextLesson(progress("e", "f"), NextLessonScope("t2", "c2", "m4")))
        assertNull(multi.nextLesson(progress("a", "b", "c", "d"), NextLessonScope("t1")))
    }

    @Test fun nextLessonUnknownScopeIsNull() {
        assertNull(multi.nextLesson(progress(), NextLessonScope("x")))
        assertNull(multi.nextLesson(progress(), NextLessonScope("t1", moduleId = "x")))
    }

    @Test fun continueNothingWithoutLastActivity() {
        assertNull(multi.continueTarget(progress()))
    }

    @Test fun continueLastLessonWhileIncomplete() {
        assertEquals(ContinueTarget(ContinueTarget.Kind.Continue, loc("b")), multi.continueTarget(progress("a", last = "b")))
    }

    @Test fun continueNextOnceLastIsComplete() {
        assertEquals(ContinueTarget(ContinueTarget.Kind.Next, loc("c")), multi.continueTarget(progress("a", "b", last = "b")))
        assertEquals(ContinueTarget(ContinueTarget.Kind.Next, loc("a")), multi.continueTarget(progress("c", "d", last = "c")))
    }

    @Test fun continueNextTrailWhenTrailFinished() {
        assertEquals(ContinueTarget(ContinueTarget.Kind.Next, loc("e")), multi.continueTarget(progress("a", "b", "c", "d", last = "d")))
    }

    @Test fun continueNothingWhenEverythingComplete() {
        assertNull(multi.continueTarget(progress("a", "b", "c", "d", "e", "f", last = "f")))
    }

    @Test fun continueFallsBackWhenLastActivityIsGone() {
        val gone = Progress.Anonymous.copy(lastActivity = ActivityPath("t1", "c1", "m1", "sumiu"))
        assertEquals(ContinueTarget(ContinueTarget.Kind.Next, loc("a")), multi.continueTarget(gone))
    }

    @Test fun continuePrefersTrailNotStartedThenFollowingTrails() {
        fun single(id: String, vararg lessons: String) =
            Trail(id, "Trilha $id", listOf(Course("c-$id", "Curso $id", listOf(Module("m-$id", "Módulo $id", lessons.map { lesson(it) })))))
        val three = Catalog(listOf(single("t1", "p", "q"), single("t2", "r"), single("t3", "s", "t")))
        fun p(vararg done: String) = Progress.Anonymous.copy(
            completedLessonIds = done.toList(), lastActivity = three.firstLessonLocation("r")!!.path,
        )
        assertEquals(three.firstLessonLocation("s"), three.continueTarget(p("p", "r"))?.lesson)
        assertEquals(three.firstLessonLocation("t"), three.continueTarget(p("p", "r", "s"))?.lesson)
    }

    @Test fun failureKindsFollowTheWebRule() {
        assertEquals(FailureKind.RateLimited, failureKindOf(429))
        assertEquals(FailureKind.Server, failureKindOf(503))
        assertEquals(FailureKind.NoConnection, failureKindOf(null))
        assertEquals(FailureKind.NoConnection, failureKindOf(404))
    }
}
