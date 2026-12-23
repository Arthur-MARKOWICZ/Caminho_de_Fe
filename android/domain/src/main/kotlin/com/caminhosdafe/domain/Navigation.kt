package com.caminhosdafe.domain

// Port de web/src/lib/catalog.ts (caminhos, migalhas, lição anterior e próxima, contagens); mantenha os dois iguais.

private fun enc(part: String) = java.net.URLEncoder.encode(part, "UTF-8").replace("+", "%20")

fun trailPath(trailId: String) = "/trilhas/${enc(trailId)}"
fun coursePath(trailId: String, courseId: String) = "${trailPath(trailId)}/cursos/${enc(courseId)}"
fun modulePath(trailId: String, courseId: String, moduleId: String) = "${coursePath(trailId, courseId)}/modulos/${enc(moduleId)}"
fun lessonPath(p: ActivityPath) = "${modulePath(p.trailId, p.courseId, p.moduleId)}/licoes/${enc(p.lessonId)}"
fun quizPath(p: ActivityPath) = "${lessonPath(p)}/quiz"

fun Trail.lessons(): List<Lesson> = courses.flatMap { c -> c.modules.flatMap { it.lessons } }
fun Trail.hasSingleCourse() = courses.size == 1
fun Trail.courseLinkPath(courseId: String) = if (hasSingleCourse()) trailPath(id) else coursePath(id, courseId)

fun Catalog.findCourse(trailId: String, courseId: String) = findTrail(trailId)?.courses?.firstOrNull { it.id == courseId }
fun Catalog.findModule(trailId: String, courseId: String, moduleId: String) =
    findCourse(trailId, courseId)?.modules?.firstOrNull { it.id == moduleId }

fun Catalog.isLessonListed(p: ActivityPath): Boolean = lessonTitle(p) != null

fun Progress.quizFor(lessonId: String): QuizProgress? = quizzes.firstOrNull { it.lessonId == lessonId }

fun QuizProgress.stateLabel(): String = when (state) {
    QuizState.Failed -> "Reprovado"
    QuizState.PassedWithErrors -> "Aprovado com erros"
    QuizState.Perfect -> "Acertou tudo"
}

fun lessonNumberLabel(position: Int) = position.toString().padStart(2, '0')

/** Toda lição da trilha, na ordem do catálogo, para "anterior" e "próxima". */
fun Catalog.trailLessons(trailId: String): List<LessonLocation> {
    val trail = findTrail(trailId) ?: return emptyList()
    return trail.courses.flatMap { c ->
        c.modules.flatMap { m -> m.lessons.map { LessonLocation(ActivityPath(trail.id, c.id, m.id, it.id), it.title) } }
    }
}

data class Neighbors(val previous: LessonLocation?, val next: LessonLocation?)

fun Catalog.neighbors(p: ActivityPath): Neighbors {
    val all = trailLessons(p.trailId)
    val i = all.indexOfFirst { it.path == p }
    return if (i < 0) Neighbors(null, null) else Neighbors(all.getOrNull(i - 1), all.getOrNull(i + 1))
}

data class Crumb(val label: String, val href: String)

/** Qualquer prefixo do caminho de uma lição; [quiz] acrescenta "Quiz". */
data class CrumbPath(
    val trailId: String,
    val courseId: String? = null,
    val moduleId: String? = null,
    val lessonId: String? = null,
    val quiz: Boolean = false,
)

/** Início / Trilha / [Curso] / Módulo / Lição NN / [Quiz]; o curso some quando tem o título da trilha, salvo se for a própria página. */
fun Catalog.breadcrumbsFor(path: CrumbPath): List<Crumb> {
    val crumbs = mutableListOf(Crumb("Início", "/"))
    val trail = findTrail(path.trailId) ?: return crumbs
    crumbs += Crumb(trail.title, trailPath(trail.id))
    val course = path.courseId?.let { id -> trail.courses.firstOrNull { it.id == id } } ?: return crumbs
    if (path.moduleId == null || course.title != trail.title) crumbs += Crumb(course.title, trail.courseLinkPath(course.id))
    val mod = path.moduleId?.let { id -> course.modules.firstOrNull { it.id == id } } ?: return crumbs
    crumbs += Crumb(mod.title, modulePath(trail.id, course.id, mod.id))
    val lessonId = path.lessonId ?: return crumbs
    val index = mod.lessons.indexOfFirst { it.id == lessonId }
    if (index < 0) return crumbs
    val lessonAt = ActivityPath(trail.id, course.id, mod.id, lessonId)
    crumbs += Crumb("Lição ${lessonNumberLabel(index + 1)}", lessonPath(lessonAt))
    if (path.quiz) crumbs += Crumb("Quiz", quizPath(lessonAt))
    return crumbs
}

/** Para onde um link do conteúdo vai: tela nativa (caminho da web), navegador (https) ou lugar nenhum. */
sealed interface LinkTarget {
    data class Native(val path: String) : LinkTarget
    data class External(val url: String) : LinkTarget
    /** Caminho interno que o app não conhece: abre "não encontrada". */
    data class Unknown(val path: String) : LinkTarget
    /** Esquema perigoso ou vazio (javascript:, http:, mailto:): não abre nada. */
    data object Inert : LinkTarget
}

private val nativePaths = listOf(
    "/", "/biblioteca", "/biblioteca/[^/]+", "/glossario", "/glossario/[^/]+", "/linha-do-tempo", "/linha-do-tempo/[^/]+",
    "/oracoes", "/oracoes/[^/]+", "/santos", "/santos/[^/]+", "/pecados-capitais", "/pecados-capitais/[^/]+", "/devocoes", "/devocoes/[^/]+", "/virtudes", "/virtudes/[^/]+", "/trilhas/[^/]+", "/trilhas/[^/]+/cursos/[^/]+", "/trilhas/[^/]+/cursos/[^/]+/modulos/[^/]+",
    "/trilhas/[^/]+/cursos/[^/]+/modulos/[^/]+/licoes/[^/]+", "/trilhas/[^/]+/cursos/[^/]+/modulos/[^/]+/licoes/[^/]+/quiz",
    "/busca", "/revisar", "/favoritos", "/entrar", "/criar-conta", "/nao-encontrada",
).map(::Regex)

fun resolveLink(href: String): LinkTarget {
    val h = href.trim()
    if (h.startsWith("https://")) return LinkTarget.External(h)
    if (!h.startsWith("/") || h.startsWith("//")) return LinkTarget.Inert
    val path = h.substringBefore('#').substringBefore('?').trimEnd('/').ifEmpty { "/" }
    return if (nativePaths.any { it.matches(path) }) LinkTarget.Native(path) else LinkTarget.Unknown(path)
}

/** Página de Privacidade do site (o app não tem tela própria): a mesma origem da API do build. */
fun privacyUrl(siteUrl: String) = siteUrl.trimEnd('/') + "/privacidade"
