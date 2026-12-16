package com.caminhosdafe.domain

data class Account(val id: String, val email: String)

data class Lesson(val id: String, val title: String, val readingMinutes: Int, val hasQuiz: Boolean = false)
data class Module(val id: String, val title: String, val lessons: List<Lesson>)
data class Course(val id: String, val title: String, val modules: List<Module>)
data class Trail(val id: String, val title: String, val courses: List<Course>)
data class Catalog(val trails: List<Trail>)

data class ActivityPath(val trailId: String, val courseId: String, val moduleId: String, val lessonId: String)

enum class QuizState { Failed, PassedWithErrors, Perfect }
data class QuizProgress(val quizId: String, val lessonId: String, val state: QuizState, val bestCorrect: Int, val bestTotal: Int)

data class Xp(val total: Int, val level: Int, val levelStart: Int, val nextLevelAt: Int)

data class Progress(
    val completedLessonIds: List<String>,
    val lastActivity: ActivityPath?,
    val quizzes: List<QuizProgress>,
    val xp: Xp,
) {
    companion object {
        /** Sem sessão não há progresso: o catálogo aparece intocado (como na web). */
        val Anonymous = Progress(emptyList(), null, emptyList(), Xp(0, 1, 0, 100))
    }
}

/** Como uma falha de carregamento é descrita ao usuário (mesma regra de web/src/lib/errors.ts). */
enum class FailureKind { NoConnection, RateLimited, Server }

fun failureKindOf(status: Int?): FailureKind = when {
    status == 429 -> FailureKind.RateLimited
    status != null && status >= 500 -> FailureKind.Server
    else -> FailureKind.NoConnection
}
