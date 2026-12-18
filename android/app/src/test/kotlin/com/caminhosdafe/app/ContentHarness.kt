package com.caminhosdafe.app

import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.isSelectable
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onFirst
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.printToString
import io.ktor.http.HttpStatusCode

const val ED = """{"nature":"doutrinaria","references":[{"kind":"catecismo","citation":"CIC §1","url":null}],"status":"published","editor":"Ana","publishedOn":"2026-01-02","lastReviewedOn":null,"theme":null}"""

fun lessonJson(id: String, title: String, quizId: String? = null, related: String = "[]", body: String = "Texto da lição $id.") =
    """{"id":"$id","title":"$title","bodyMarkdown":"$body","readingMinutes":5,"quizId":${quizId?.let { "\"$it\"" } ?: "null"},"editorial":$ED,"related":$related}"""

fun related(kind: String, id: String, title: String, path: String) = """{"kind":"$kind","id":"$id","title":"$title","path":"$path"}"""

const val QUIZ = """{"id":"qa","lessonId":"a","pass":1,"editorial":$ED,"questions":[
 {"id":"q1","type":"multiple_choice","prompt":"Quantos livros?","options":[{"id":"o1","text":"Setenta e três"},{"id":"o2","text":"Sessenta"}]},
 {"id":"q2","type":"true_false","prompt":"A Bíblia é inspirada?","options":[{"id":"true","text":"Verdadeiro"},{"id":"false","text":"Falso"}]}]}"""

fun attempt(correct: Int, passed: Boolean, saved: Boolean = true, xp: Int = 10) =
    """{"id":1,"submittedAt":"x","correct":$correct,"total":2,"pass":1,"passed":$passed,"lessonCompleted":$passed,"saved":$saved,"xpAwarded":$xp,
 "results":[{"questionId":"q1","chosenOptionId":"o1","correctOptionId":"o1","isCorrect":${correct >= 1},"explanation":"Explicação um."},
 {"questionId":"q2","chosenOptionId":"true","correctOptionId":"true","isCorrect":${correct == 2},"explanation":"Explicação dois."}]}"""

fun Fake.lesson(id: String, title: String, quizId: String? = null, related: String = "[]", body: String = "Texto da lição $id.") =
    reply("GET /api/v1/lessons/$id", HttpStatusCode.OK, lessonJson(id, title, quizId, related, body))


/** Toca no primeiro nó com o texto, rolando até ele quando está numa página rolável. */
fun Rule.go(text: String, substring: Boolean = false) {
    dump("go $text") { await(text, substring) }
    val node = onAllNodesWithText(text, substring).onFirst()
    runCatching { node.performScrollTo() }.getOrNull()
    node.performClick()
}

fun Rule.tab(label: String) {
    // espera a barra de abas existir: em máquina carregada ela compõe depois do primeiro frame
    waitUntil(4_000) { onAllNodes(hasText(label) and isSelectable()).fetchSemanticsNodes().isNotEmpty() }
    onNode(hasText(label) and isSelectable()).performClick()
}

fun Rule.seen(text: String, substring: Boolean = false) = dump("seen $text") { await(text, substring) }

/** Em falha mostra o que a tela tinha, para o teste não ser um chute. */
fun Rule.dump(what: String, block: () -> Unit) = try { block() } catch (e: Throwable) {
    println("=== FALHOU: $what\n" + onRoot().printToString(maxDepth = 12).take(6000))
    throw e
}
