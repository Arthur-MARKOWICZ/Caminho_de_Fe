package com.caminhosdafe.data

import com.caminhosdafe.api.models.CatalogLesson
import com.caminhosdafe.domain.*
import com.caminhosdafe.api.models.Account as AccountDto
import com.caminhosdafe.api.models.ActivityPath as ActivityPathDto
import com.caminhosdafe.api.models.Catalog as CatalogDto
import com.caminhosdafe.api.models.Progress as ProgressDto
import com.caminhosdafe.api.models.QuizState as QuizStateDto

internal fun AccountDto.toDomain() = Account(id, email)

internal fun CatalogDto.toDomain() = Catalog(
    trails.map { t ->
        Trail(t.id, t.title, t.courses.map { c ->
            Course(c.id, c.title, c.modules.map { m -> Module(m.id, m.title, m.lessons.map(CatalogLesson::toDomain)) })
        })
    },
)

private fun CatalogLesson.toDomain() = Lesson(id, title, readingMinutes, hasQuiz)

private fun ActivityPathDto.toDomain() = ActivityPath(trailId, courseId, moduleId, lessonId)

internal fun ProgressDto.toDomain() = Progress(
    completedLessonIds,
    lastActivity?.toDomain(),
    quizzes.map {
        QuizProgress(
            it.quizId, it.lessonId,
            when (it.state) {
                QuizStateDto.failed -> QuizState.Failed
                QuizStateDto.passed_with_errors -> QuizState.PassedWithErrors
                QuizStateDto.perfect -> QuizState.Perfect
            },
            it.bestCorrect, it.bestTotal,
        )
    },
    Xp(xp.total, xp.level, xp.levelStart, xp.nextLevelAt),
)
