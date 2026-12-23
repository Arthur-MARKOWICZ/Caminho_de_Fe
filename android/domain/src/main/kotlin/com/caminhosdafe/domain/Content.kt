package com.caminhosdafe.domain

enum class Nature(val label: String, val glyph: String) {
    Doutrinaria("Doutrinária", "■"), Historica("Histórica", "▲"), Interpretativa("Interpretativa", "●"),
}

/** Ordem da hierarquia de fontes: Catecismo primeiro. */
enum class RefKind(val label: String) { Catecismo("Catecismo"), Biblia("Bíblia"), Concilio("Concílio"), Magisterio("Magistério"), Outra("Outras") }

data class Reference(val kind: RefKind, val citation: String, val url: String?)

data class Editorial(
    val nature: Nature,
    val references: List<Reference>,
    val editor: String?,
    val publishedOn: String?,
    val lastReviewedOn: String?,
)

/** Fontes agrupadas por tipo na ordem da hierarquia, sem grupos vazios (como web/src/lib/editorial.ts). */
fun Editorial.groupedReferences(): List<Pair<RefKind, List<Reference>>> =
    RefKind.entries.map { k -> k to references.filter { it.kind == k } }.filter { it.second.isNotEmpty() }

/** AAAA-MM-DD vira DD/MM/AAAA. */
fun formatEditorialDate(date: String): String = date.split('-').let { if (it.size == 3) "${it[2]}/${it[1]}/${it[0]}" else date }

/** Tipos de conteúdo que a busca e o "Para aprofundar" apontam; o rótulo é o da web. */
enum class ContentKind(val label: String) {
    Lesson("Lição"), Library("Biblioteca"), Glossary("Glossário"), Timeline("Linha do tempo"), Prayer("Oração"), Saint("Santo"), Devotion("Devoção"), Virtue("Virtude"), Sin("Pecado capital"),
}

data class RelatedItem(val kind: ContentKind, val id: String, val title: String, val path: String)

data class LessonContent(
    val id: String, val title: String, val bodyMarkdown: String, val readingMinutes: Int,
    val quizId: String?, val editorial: Editorial, val related: List<RelatedItem>,
)

data class QuizOption(val id: String, val text: String)
data class QuizQuestion(val id: String, val trueFalse: Boolean, val prompt: String, val options: List<QuizOption>) {
    /** V/F nas de verdadeiro ou falso, A, B, C… nas demais. */
    fun letter(optionId: String, index: Int): String = when {
        trueFalse && optionId == "true" -> "V"
        trueFalse && optionId == "false" -> "F"
        else -> ('A' + index).toString()
    }
}
data class Quiz(val id: String, val lessonId: String, val pass: Int, val questions: List<QuizQuestion>, val editorial: Editorial)

data class QuestionResult(val questionId: String, val chosenOptionId: String, val correctOptionId: String, val isCorrect: Boolean, val explanation: String)
data class AttemptResult(
    val correct: Int, val total: Int, val pass: Int, val passed: Boolean, val lessonCompleted: Boolean,
    val saved: Boolean, val xpAwarded: Int, val results: List<QuestionResult>,
)

data class SearchHit(val kind: ContentKind, val id: String, val title: String, val snippet: String, val path: String)
data class SearchResults(val results: List<SearchHit>, val total: Int)

data class LibraryCategory(val id: String, val title: String)
data class LibraryItem(val id: String, val title: String, val categoryId: String, val summary: String, val nature: Nature)
data class Library(val categories: List<LibraryCategory>, val entries: List<LibraryItem>)
data class LibraryEntry(
    val id: String, val title: String, val categoryId: String, val summary: String, val bodyMarkdown: String,
    val editorial: Editorial, val related: List<RelatedItem>,
)

data class GlossaryTerm(val id: String, val term: String, val definitionMarkdown: String, val editorial: Editorial)

data class TimelineItem(val id: String, val title: String, val summary: String, val year: Int, val dateLabel: String)
data class TimelineEvent(
    val id: String, val title: String, val dateLabel: String, val bodyMarkdown: String,
    val editorial: Editorial, val related: List<RelatedItem>,
)

data class PrayerItem(val id: String, val title: String, val summary: String, val nature: Nature)
data class Prayer(
    val id: String, val title: String, val bodyMarkdown: String, val origin: String?, val latin: String?,
    val editorial: Editorial, val related: List<RelatedItem>,
)

data class SaintItem(val id: String, val title: String, val summary: String, val nature: Nature)
data class SaintWork(val title: String, val about: String)
data class SaintPrayer(val name: String, val about: String)
data class Saint(
    val id: String, val title: String, val knownFor: String, val bodyMarkdown: String, val epoch: String?, val tradition: String?,
    val patronage: List<String>, val works: List<SaintWork>, val prayer: SaintPrayer?,
    val editorial: Editorial, val related: List<RelatedItem>,
)

data class SinItem(val id: String, val title: String, val summary: String, val nature: Nature)
data class SinVirtue(val name: String, val about: String)
/** `dailyLife`, `steps` e `examination` são sugestões práticas, não doutrina. */
data class Sin(
    val id: String, val title: String, val summary: String, val bodyMarkdown: String, val temptation: String, val virtue: SinVirtue,
    val dailyLife: List<String>, val steps: List<String>, val examination: List<String>,
    val editorial: Editorial, val related: List<RelatedItem>,
)

enum class VirtueGroup { Cardinal, Theological }
data class VirtueItem(val id: String, val title: String, val summary: String, val group: VirtueGroup, val nature: Nature)
data class VirtuePractice(val area: String, val example: String)
data class Virtue(
    val id: String, val title: String, val summary: String, val group: VirtueGroup, val bodyMarkdown: String, val practices: List<VirtuePractice>,
    val lack: String?, val excess: String?, val purpose: String, val examination: List<String>,
    val editorial: Editorial, val related: List<RelatedItem>,
)

enum class FavoriteKind(val label: String) { Lesson("Lições"), Library("Biblioteca"), Glossary("Glossário"), Timeline("Linha do tempo") }
data class Favorite(val kind: FavoriteKind, val id: String, val title: String?, val available: Boolean, val lessonPath: ActivityPath?)

/** Onde um favorito disponível abre; nulo quando não há tela (saiu do conteúdo, lição fora do catálogo). */
fun Favorite.path(): String? {
    if (!available) return null
    return when (kind) {
        FavoriteKind.Lesson -> lessonPath?.let(::lessonPath)
        FavoriteKind.Library -> "/biblioteca/$id"
        FavoriteKind.Timeline -> "/linha-do-tempo/$id"
        FavoriteKind.Glossary -> "/glossario/$id"
    }
}

/** Tipos de conteúdo que aceitam reporte (o contrato não tem oração). */
enum class ReportKind { Lesson, Library, Glossary, Timeline, Quiz }
enum class ReportProblem(val label: String) {
    Doctrinal("Erro doutrinário"), Historical("Erro histórico"), Typo("Erro de digitação"), Other("Outro problema"),
}
