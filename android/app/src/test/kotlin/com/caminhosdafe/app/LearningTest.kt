package com.caminhosdafe.app

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.onNodeWithText
import io.ktor.http.HttpStatusCode
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

private val NC = HttpStatusCode.NoContent

@RunWith(RobolectricTestRunner::class)
class LearningTest {
    @get:Rule val tmp = TemporaryFolder()
    @get:Rule val rule = newRule()
    private val fake by lazy { Fake(tmp).apply { serve(); reply("PUT /api/v1/activity", NC, "") } }

    private fun toModule() {
        rule.show(fake)
        rule.go("Fundamentos")
        rule.seen("1 módulo · 2 lições.")
        rule.go("Origens")
    }

    private fun toLesson(title: String) { toModule(); rule.go(title) }

    // ---- 1.6 blocos compartilhados

    @Test fun relatedItemOpensTheNativeGlossaryAtThatTerm() {
        fake.lesson("a", "Lição A", related = "[${related("glossary", "inspiracao", "Inspiração", "/glossario/inspiracao")}]")
        fake.reply("GET /api/v1/glossary", OK, """{"terms":[
            {"id":"graca","term":"Graça","definitionMarkdown":"Dom de Deus.","editorial":$ED},
            {"id":"inspiracao","term":"Inspiração","definitionMarkdown":"Ação do Espírito. Segunda frase.","editorial":$ED}]}""")
        toLesson("Lição A")
        rule.seen("Para aprofundar".uppercase())
        rule.go("Inspiração")
        rule.seen("Glossário")
        rule.seen("Ação do Espírito. Segunda frase.")
        
    }

    @Test fun unknownTrailShowsNotFoundWithWayHome() {
        fake.lesson("a", "Lição A", related = "[${related("library", "x", "Fora", "/trilhas/zzz")}]")
        toLesson("Lição A")
        rule.go("Fora")
        rule.seen("Trilha não encontrada.")
        rule.go("Voltar ao início")
        rule.seen("TRILHAS")
    }

    // ---- 2.1 trilha, curso e módulo

    @Test fun moduleListsLessonsWithStatusAndCounts() {
        fake.signedIn(progress(last = "a", done = "\"a\""))
        toModule()
        rule.seen("2 lições · 1 concluída · ~9 min")
        rule.seen("Concluída")
        rule.seen("Próxima lição")
        rule.seen("Começar lição 02", substring = true)
    }

    // ---- 2.2 lição

    @Test fun lessonOpensAndLearnerActivityIsRecorded() {
        fake.signedIn(progress())
        fake.lesson("a", "Lição A", "qa", body = "Corpo da lição A.")
        fake.reply("GET /api/v1/quizzes/qa", OK, QUIZ)
        toLesson("Lição A")
        rule.seen("Corpo da lição A.")
        rule.seen("5 min")
        rule.seen("Próxima lição →")
        rule.seen("Lição B")
        assertEquals(1, fake.count("PUT /api/v1/activity"))
    }

    @Test fun visitorOpensLessonWithoutSendingActivity() {
        fake.lesson("a", "Lição A", "qa", body = "Corpo da lição A.")
        fake.reply("GET /api/v1/quizzes/qa", OK, QUIZ)
        toLesson("Lição A")
        rule.seen("Corpo da lição A.")
        assertEquals(0, fake.count("PUT /api/v1/activity"))
    }

    @Test fun lessonNotListedUnderThatPathIsNotFound() {
        fake.lesson("a", "Lição A", related = "[${related("library", "x", "Fantasma", "/trilhas/t1/cursos/c1/modulos/m1/licoes/zzz")}]")
        toLesson("Lição A")
        rule.go("Fantasma")
        rule.seen("Lição não encontrada.")
    }

    // ---- 2.3 concluir

    @Test fun learnerCompletesLessonWithoutQuiz() {
        fake.signedIn(progress())
        fake.lesson("b", "Lição B")
        var done = false
        fake.replies["POST /api/v1/lessons/b/complete"] = { done = true; NC to "" }
        fake.replies["GET /api/v1/progress"] = { OK to progress(last = "b", done = if (done) "\"b\"" else "", xp = if (done) 10 else 0) }
        toLesson("Lição B")
        rule.go("Marcar como concluída", substring = true)
        rule.seen("✓ Concluída")
        assertEquals(1, fake.count("POST /api/v1/lessons/b/complete"))
    }

    @Test fun serverSaysLessonNeedsItsQuiz() {
        fake.signedIn(progress())
        fake.lesson("b", "Lição B")
        fake.reply("POST /api/v1/lessons/b/complete", HttpStatusCode.Conflict, "{}")
        toLesson("Lição B")
        rule.go("Marcar como concluída", substring = true)
        rule.seen("✕ Esta lição é concluída pela aprovação no quiz.")
    }

    @Test fun visitorSeesInviteInsteadOfCompleteButton() {
        fake.lesson("b", "Lição B")
        toLesson("Lição B")
        rule.seen("Entre para salvar seu progresso e ganhar XP.")
        rule.missing("Marcar como concluída", substring = true)
    }

    // ---- 2.4 quiz

    private fun toQuiz() {
        fake.lesson("a", "Lição A", "qa")
        fake.reply("GET /api/v1/quizzes/qa", OK, QUIZ)
        toLesson("Lição A")
        rule.go("Fazer o quiz (2 perguntas)", substring = true)
        rule.seen("Quantos livros?")
    }

    @Test fun quizAsksOneQuestionAtATimeAndNeverSkips() {
        fake.signedIn(progress())
        toQuiz()
        rule.missing("A Bíblia é inspirada?")
        rule.go("Próxima", substring = true) // sem resposta: nada acontece
        rule.seen("Quantos livros?")
        rule.go("Setenta e três")
        rule.go("Próxima", substring = true)
        rule.seen("A Bíblia é inspirada?")
        rule.back()
        rule.seen("Quantos livros?")
    }

    @Test fun passingSendsOneAttemptAndOffersNextLesson() {
        fake.signedIn(progress())
        fake.reply("POST /api/v1/quizzes/qa/attempts", HttpStatusCode.Created, attempt(2, true))
        toQuiz()
        rule.go("Setenta e três"); rule.go("Próxima", substring = true)
        rule.go("Verdadeiro"); rule.go("Enviar respostas", substring = true)
        rule.seen("Aprovado.")
        rule.seen("Próxima lição: Lição B", substring = true)
        assertEquals(1, fake.count("POST /api/v1/quizzes/qa/attempts"))
    }

    @Test fun failingAndRetryingClearsAnswers() {
        fake.signedIn(progress())
        fake.reply("POST /api/v1/quizzes/qa/attempts", HttpStatusCode.Created, attempt(0, false, xp = 0))
        toQuiz()
        rule.go("Setenta e três"); rule.go("Próxima", substring = true)
        rule.go("Verdadeiro"); rule.go("Enviar respostas", substring = true)
        rule.seen("Ainda não foi desta vez.")
        rule.go("Tentar de novo", substring = true)
        rule.seen("Quantos livros?")
        // sem resposta guardada: "Próxima" fica desabilitada e a pergunta 2 não aparece
        rule.go("Próxima", substring = true)
        rule.missing("A Bíblia é inspirada?")
    }

    @Test fun quizRouteOfALessonWithoutQuizSaysSo() {
        fake.lesson("a", "Lição A", related = "[${related("library", "x", "Quiz fantasma", "/trilhas/t1/cursos/c1/modulos/m1/licoes/b/quiz")}]")
        fake.lesson("b", "Lição B")
        toLesson("Lição A")
        rule.go("Quiz fantasma")
        rule.seen("Esta lição não tem quiz.")
    }

    // ---- 2.5 revisar

    @Test fun reviewListsLessonsToReviewAndLinksToThem() {
        fake.signedIn(progress(done = "\"a\"", quizzes = """{"quizId":"qa","lessonId":"a","state":"passed_with_errors","bestCorrect":1,"bestTotal":2}"""))
        fake.lesson("a", "Lição A", "qa", body = "Corpo da lição A.")
        fake.reply("GET /api/v1/quizzes/qa", OK, QUIZ)
        rule.show(fake)
        rule.tab("Revisar")
        rule.seen("Aprovado com erros · melhor resultado 1/2")
        rule.go("Lição A")
        rule.seen("Corpo da lição A.")
    }

    @Test fun reviewEmptyStateSuggestsNextStepAndVisitorGetsInvite() {
        fake.signedIn(progress(last = "a", done = "\"a\""))
        rule.show(fake)
        rule.tab("Revisar")
        rule.seen("Quando você passar num quiz sem acertar tudo, a lição aparece aqui.")
        rule.seen("Continuar Fundamentos", substring = true)
    }

    @Test fun reviewVisitorInvite() {
        rule.show(fake)
        rule.tab("Revisar")
        rule.seen("Entre para acompanhar o que revisar.")
    }

    // ---- 2.6 nível e XP

    @Test fun levelCardChangesAfterACompletedLesson() {
        fake.signedIn(progress(xp = 0))
        fake.lesson("b", "Lição B")
        var done = false
        fake.replies["POST /api/v1/lessons/b/complete"] = { done = true; NC to "" }
        fake.replies["GET /api/v1/progress"] = { OK to progress(last = "b", done = if (done) "\"b\"" else "", xp = if (done) 10 else 0) }
        rule.show(fake)
        rule.seen("0/100 XP · falta 100")
        rule.go("Fundamentos")
        rule.go("Origens")
        rule.go("Lição B")
        rule.go("Marcar como concluída", substring = true)
        rule.seen("✓ Concluída")
        repeat(3) { rule.back() }
        rule.seen("10/100 XP · falta 90")
    }
}
