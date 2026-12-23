package com.caminhosdafe.domain

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

// Espelha web/src/lib/catalog.test.ts (breadcrumbsFor, courseLinkPath) e a navegação de LessonPage.
class NavigationTest {
    private fun lesson(id: String) = Lesson(id, "Lição ${id.uppercase()}", 5)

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
    private fun labels(c: List<Crumb>) = c.map { it.label }

    @Test fun listedOnlyUnderItsOwnPath() {
        assertTrue(multi.isLessonListed(at("d")))
        assertFalse(multi.isLessonListed(at("d").copy(moduleId = "m1")))
        assertFalse(multi.isLessonListed(at("d").copy(trailId = "x")))
    }

    @Test fun trailLessonsAndNeighborsCrossModulesAndCourses() {
        assertEquals(listOf("a", "b", "c", "d"), multi.trailLessons("t1").map { it.path.lessonId })
        assertEquals(Neighbors(null, multi.firstLessonLocation("b")), multi.neighbors(at("a")))
        assertEquals("c", multi.neighbors(at("b")).next?.path?.lessonId)
        assertEquals("e", multi.neighbors(at("f")).previous?.path?.lessonId)
        assertNull(multi.neighbors(at("f")).next)
        assertEquals(Neighbors(null, null), multi.neighbors(at("a").copy(lessonId = "x")))
    }

    @Test fun singleCourseLinksToTheTrail() {
        assertTrue(multi.trails[0].hasSingleCourse())
        assertFalse(multi.trails[1].hasSingleCourse())
        assertEquals("/trilhas/t1", multi.trails[0].courseLinkPath("c1"))
        assertEquals("/trilhas/t2/cursos/c3", multi.trails[1].courseLinkPath("c3"))
    }

    @Test fun breadcrumbsOmitCourseNamedLikeTrail() {
        val crumbs = multi.breadcrumbsFor(CrumbPath("t1", "c1", "m3", "d"))
        assertEquals(listOf("Início", "História da Igreja", "Idade Média", "Lição 02"), labels(crumbs))
        assertEquals(
            listOf("/", "/trilhas/t1", "/trilhas/t1/cursos/c1/modulos/m3", "/trilhas/t1/cursos/c1/modulos/m3/licoes/d"),
            crumbs.map { it.href },
        )
    }

    @Test fun breadcrumbsKeepCourseOfMultiCourseTrail() {
        assertEquals(listOf("Início", "Sacramentos", "Cura", "Penitência", "Lição 01"), labels(multi.breadcrumbsFor(CrumbPath("t2", "c3", "m5", "f"))))
        assertEquals(listOf("Início", "História da Igreja", "História da Igreja"), labels(multi.breadcrumbsFor(CrumbPath("t1", "c1"))))
    }

    @Test fun breadcrumbsAddQuizAndStopAtUnlistedLevel() {
        val quiz = multi.breadcrumbsFor(CrumbPath("t1", "c1", "m1", "a", quiz = true)).last()
        assertEquals(Crumb("Quiz", "/trilhas/t1/cursos/c1/modulos/m1/licoes/a/quiz"), quiz)
        assertEquals(listOf("Início"), labels(multi.breadcrumbsFor(CrumbPath("x"))))
        assertEquals(listOf("Início", "História da Igreja", "Origens"), labels(multi.breadcrumbsFor(CrumbPath("t1", "c1", "m1", "x"))))
    }

    @Test fun quizStateLabels() {
        assertEquals("Reprovado", QuizProgress("q", "l", QuizState.Failed, 0, 1).stateLabel())
        assertEquals("Aprovado com erros", QuizProgress("q", "l", QuizState.PassedWithErrors, 2, 3).stateLabel())
        assertEquals("Acertou tudo", QuizProgress("q", "l", QuizState.Perfect, 3, 3).stateLabel())
    }

    @Test fun quizPathIsLessonPathPlusQuiz() {
        assertEquals("/trilhas/t1/cursos/c1/modulos/m1/licoes/a/quiz", quizPath(at("a")))
    }

    // ---- 1.5 links

    @Test fun resolvesInternalPathsToNativeScreens() {
        assertEquals(LinkTarget.Native("/biblioteca/x"), resolveLink("/biblioteca/x"))
        assertEquals(LinkTarget.Native("/glossario/x"), resolveLink("/glossario/x"))
        assertEquals(LinkTarget.Native("/glossario/x"), resolveLink("/glossario/x?q=1#topo"))
        assertEquals(LinkTarget.Native("/linha-do-tempo/x"), resolveLink("/linha-do-tempo/x"))
        assertEquals(LinkTarget.Native("/oracoes/x"), resolveLink("/oracoes/x"))
        assertEquals(LinkTarget.Native("/santos"), resolveLink("/santos"))
        assertEquals(LinkTarget.Native("/santos/santa-clara"), resolveLink("/santos/santa-clara"))
        assertEquals("Santo", ContentKind.Saint.label)
        assertEquals(LinkTarget.Native("/pecados-capitais"), resolveLink("/pecados-capitais"))
        assertEquals(LinkTarget.Native("/pecados-capitais/inveja"), resolveLink("/pecados-capitais/inveja"))
        assertEquals("Pecado capital", ContentKind.Sin.label)
        assertEquals(LinkTarget.Native("/devocoes"), resolveLink("/devocoes"))
        assertEquals(LinkTarget.Native("/devocoes/terco"), resolveLink("/devocoes/terco"))
        assertEquals("Devoção", ContentKind.Devotion.label)
        assertEquals(LinkTarget.Native("/virtudes"), resolveLink("/virtudes"))
        assertEquals(LinkTarget.Native("/virtudes/prudencia"), resolveLink("/virtudes/prudencia"))
        assertEquals("Virtude", ContentKind.Virtue.label)
        assertEquals(LinkTarget.Native("/trilhas/t/cursos/c/modulos/m/licoes/l"), resolveLink("/trilhas/t/cursos/c/modulos/m/licoes/l/"))
    }

    @Test fun resolvesHttpsToTheBrowserAndRejectsOthers() {
        assertEquals(LinkTarget.External("https://www.vatican.va/x"), resolveLink("https://www.vatican.va/x"))
        assertEquals(LinkTarget.Inert, resolveLink("javascript:alert(1)"))
        assertEquals(LinkTarget.Inert, resolveLink("http://example.com"))
        assertEquals(LinkTarget.Inert, resolveLink("//evil.com/x"))
        assertEquals(LinkTarget.Unknown("/nada/aqui"), resolveLink("/nada/aqui"))
    }
}
