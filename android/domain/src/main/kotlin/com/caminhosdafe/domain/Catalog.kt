package com.caminhosdafe.domain

// Port de web/src/lib/catalog.ts (a lógica da Home); mantenha os dois iguais.

data class LessonLocation(val path: ActivityPath, val title: String)

data class ContinueTarget(val kind: Kind, val lesson: LessonLocation) {
    enum class Kind { Continue, Next }
}

/** Onde nextLesson começa a procurar: um trilho inteiro, um curso ou um módulo. */
data class NextLessonScope(val trailId: String, val courseId: String? = null, val moduleId: String? = null)

fun Catalog.findTrail(id: String): Trail? = trails.firstOrNull { it.id == id }

fun Catalog.lessonTitle(path: ActivityPath): String? =
    findTrail(path.trailId)?.courses?.firstOrNull { it.id == path.courseId }
        ?.modules?.firstOrNull { it.id == path.moduleId }
        ?.lessons?.firstOrNull { it.id == path.lessonId }?.title

fun QuizProgress.needsReview(): Boolean = state == QuizState.Failed || state == QuizState.PassedWithErrors

fun Catalog.firstLessonLocation(lessonId: String): LessonLocation? {
    for (trail in trails) for (course in trail.courses) for (mod in course.modules) {
        val lesson = mod.lessons.firstOrNull { it.id == lessonId } ?: continue
        return LessonLocation(ActivityPath(trail.id, course.id, mod.id, lessonId), lesson.title)
    }
    return null
}

fun Catalog.nextLesson(progress: Progress, from: NextLessonScope): LessonLocation? {
    val trail = findTrail(from.trailId) ?: return null
    val modules = trail.courses.flatMap { course -> course.modules.map { course to it } }
    var start = 0
    if (from.courseId != null || from.moduleId != null) {
        start = modules.indexOfFirst { (course, mod) ->
            (from.courseId == null || course.id == from.courseId) && (from.moduleId == null || mod.id == from.moduleId)
        }
        if (start < 0) return null
    }
    val completed = progress.completedLessonIds.toSet()
    for ((course, mod) in modules.drop(start) + modules.take(start)) {
        val lesson = mod.lessons.firstOrNull { it.id !in completed } ?: continue
        return LessonLocation(ActivityPath(trail.id, course.id, mod.id, lesson.id), lesson.title)
    }
    return null
}

/** A única sugestão de "próximo passo" da Home; regras 1 a 5 em web/src/lib/catalog.ts. */
fun Catalog.continueTarget(progress: Progress): ContinueTarget? {
    val last = progress.lastActivity ?: return null
    val completed = progress.completedLessonIds.toSet()
    val title = lessonTitle(last)
    if (title != null) {
        if (last.lessonId !in completed) return ContinueTarget(ContinueTarget.Kind.Continue, LessonLocation(last, title))
        nextLesson(progress, NextLessonScope(last.trailId, last.courseId, last.moduleId))
            ?.let { return ContinueTarget(ContinueTarget.Kind.Next, it) }
    }
    val index = if (title == null) -1 else trails.indexOfFirst { it.id == last.trailId }
    val others = if (index < 0) trails else trails.drop(index + 1) + trails.take(index)
    val started = { trail: Trail ->
        trail.courses.any { c -> c.modules.any { m -> m.lessons.any { it.id in completed } } }
    }
    for (pass in listOf(others.filterNot(started), others)) {
        for (trail in pass) {
            nextLesson(progress, NextLessonScope(trail.id))?.let { return ContinueTarget(ContinueTarget.Kind.Next, it) }
        }
    }
    return null
}
