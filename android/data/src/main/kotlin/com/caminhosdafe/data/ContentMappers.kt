package com.caminhosdafe.data

import com.caminhosdafe.domain.*
import com.caminhosdafe.api.models.Editorial as EditorialDto
import com.caminhosdafe.api.models.EditorialNature as NatureDto
import com.caminhosdafe.api.models.Favorite as FavoriteDto
import com.caminhosdafe.api.models.FavoriteKind as FavoriteKindDto
import com.caminhosdafe.api.models.Glossary as GlossaryDto
import com.caminhosdafe.api.models.GlossaryTerm as GlossaryTermDto
import com.caminhosdafe.api.models.Lesson as LessonDto
import com.caminhosdafe.api.models.Library as LibraryDto
import com.caminhosdafe.api.models.LibraryEntry as LibraryEntryDto
import com.caminhosdafe.api.models.Prayer as PrayerDto
import com.caminhosdafe.api.models.PrayerList as PrayerListDto
import com.caminhosdafe.api.models.Devotion as DevotionDto
import com.caminhosdafe.api.models.DevotionList as DevotionListDto
import com.caminhosdafe.api.models.DevotionStep as DevotionStepDto
import com.caminhosdafe.api.models.MysteryGroup as MysteryGroupDto
import com.caminhosdafe.api.models.Saint as SaintDto
import com.caminhosdafe.api.models.SaintList as SaintListDto
import com.caminhosdafe.api.models.Sin as SinDto
import com.caminhosdafe.api.models.SinList as SinListDto
import com.caminhosdafe.api.models.Virtue as VirtueDto
import com.caminhosdafe.api.models.VirtueGroup as VirtueGroupDto
import com.caminhosdafe.api.models.VirtueList as VirtueListDto
import com.caminhosdafe.domain.Sin
import com.caminhosdafe.domain.SinItem
import com.caminhosdafe.domain.SinVirtue
import com.caminhosdafe.domain.Virtue
import com.caminhosdafe.domain.VirtueGroup
import com.caminhosdafe.domain.VirtueItem
import com.caminhosdafe.domain.VirtuePractice
import com.caminhosdafe.api.models.Quiz as QuizDto
import com.caminhosdafe.api.models.QuizAttemptResult as AttemptResultDto
import com.caminhosdafe.api.models.QuizQuestion as QuizQuestionDto
import com.caminhosdafe.api.models.Reference as ReferenceDto
import com.caminhosdafe.api.models.RelatedItem as RelatedItemDto
import com.caminhosdafe.api.models.RelatedKind as RelatedKindDto
import com.caminhosdafe.api.models.ReportKind as ReportKindDto
import com.caminhosdafe.api.models.ReportProblem as ReportProblemDto
import com.caminhosdafe.api.models.SearchResultKind as SearchKindDto
import com.caminhosdafe.api.models.SearchResults as SearchResultsDto
import com.caminhosdafe.api.models.Timeline as TimelineDto
import com.caminhosdafe.api.models.TimelineEvent as TimelineEventDto

internal fun NatureDto.toDomain() = when (this) {
    NatureDto.doutrinaria -> Nature.Doutrinaria
    NatureDto.historica -> Nature.Historica
    NatureDto.interpretativa -> Nature.Interpretativa
}

private fun ReferenceDto.toDomain() = Reference(
    when (kind) {
        ReferenceDto.Kind.catecismo -> RefKind.Catecismo
        ReferenceDto.Kind.biblia -> RefKind.Biblia
        ReferenceDto.Kind.concilio -> RefKind.Concilio
        ReferenceDto.Kind.magisterio -> RefKind.Magisterio
        ReferenceDto.Kind.outra -> RefKind.Outra
    },
    citation, url,
)

internal fun EditorialDto.toDomain() = Editorial(nature.toDomain(), references.map { it.toDomain() }, editor, publishedOn, lastReviewedOn)

private fun RelatedItemDto.toDomain() = RelatedItem(
    when (kind) {
        RelatedKindDto.glossary -> ContentKind.Glossary
        RelatedKindDto.library -> ContentKind.Library
        RelatedKindDto.timeline -> ContentKind.Timeline
        RelatedKindDto.prayer -> ContentKind.Prayer
        RelatedKindDto.saint -> ContentKind.Saint
    },
    id, title, path,
)

internal fun LessonDto.toDomain() = LessonContent(id, title, bodyMarkdown, readingMinutes, quizId, editorial.toDomain(), related.map { it.toDomain() })

internal fun QuizDto.toDomain() = Quiz(
    id, lessonId, pass,
    questions.map { q ->
        QuizQuestion(q.id, q.type == QuizQuestionDto.Type.true_false, q.prompt, q.options.map { QuizOption(it.id, it.text) })
    },
    editorial.toDomain(),
)

internal fun AttemptResultDto.toDomain() = AttemptResult(
    correct, total, pass, passed, lessonCompleted, saved, xpAwarded,
    results.map { QuestionResult(it.questionId, it.chosenOptionId, it.correctOptionId, it.isCorrect, it.explanation) },
)

internal fun SearchResultsDto.toDomain() = SearchResults(
    results.map { r ->
        SearchHit(
            when (r.kind) {
                SearchKindDto.lesson -> ContentKind.Lesson
                SearchKindDto.library -> ContentKind.Library
                SearchKindDto.glossary -> ContentKind.Glossary
                SearchKindDto.timeline -> ContentKind.Timeline
                SearchKindDto.prayer -> ContentKind.Prayer
                SearchKindDto.saint -> ContentKind.Saint
                SearchKindDto.sin -> ContentKind.Sin
            },
            r.id, r.title, r.snippet, r.path,
        )
    },
    total,
)

internal fun LibraryDto.toDomain() = Library(
    categories.map { LibraryCategory(it.id, it.title) },
    propertyEntries.map { LibraryItem(it.id, it.title, it.categoryId, it.summary, it.nature.toDomain()) },
)

internal fun LibraryEntryDto.toDomain() = LibraryEntry(id, title, categoryId, summary, bodyMarkdown, editorial.toDomain(), related.map { it.toDomain() })

internal fun GlossaryDto.toDomain() = terms.map { it.toDomain() }

private fun GlossaryTermDto.toDomain() = GlossaryTerm(id, term, definitionMarkdown, editorial.toDomain())

internal fun TimelineDto.toDomain() = events.map { TimelineItem(it.id, it.title, it.summary, it.year, it.dateLabel) }

internal fun TimelineEventDto.toDomain() = TimelineEvent(id, title, dateLabel, bodyMarkdown, editorial.toDomain(), related.map { it.toDomain() })

internal fun PrayerListDto.toDomain() = prayers.map { PrayerItem(it.id, it.title, it.summary, it.nature.toDomain()) }

internal fun PrayerDto.toDomain() = Prayer(id, title, bodyMarkdown, origin, latin, editorial.toDomain(), related.map { it.toDomain() })

internal fun SaintListDto.toDomain() = saints.map { SaintItem(it.id, it.title, it.summary, it.nature.toDomain()) }

internal fun SaintDto.toDomain() = Saint(
    id, title, knownFor, bodyMarkdown, epoch, tradition, patronage, works.map { SaintWork(it.title, it.about) },
    prayer?.let { SaintPrayer(it.name, it.about) }, editorial.toDomain(), related.map { it.toDomain() },
)

internal fun SinListDto.toDomain() = sins.map { SinItem(it.id, it.title, it.summary, it.nature.toDomain()) }

internal fun SinDto.toDomain() = Sin(
    id, title, summary, bodyMarkdown, temptation, SinVirtue(virtue.name, virtue.about), dailyLife, steps, examination,
    editorial.toDomain(), related.map { it.toDomain() },
)

private fun VirtueGroupDto.toDomain() = when (this) {
    VirtueGroupDto.cardeal -> VirtueGroup.Cardinal
    VirtueGroupDto.teologal -> VirtueGroup.Theological
}

internal fun VirtueListDto.toDomain() = virtues.map { VirtueItem(it.id, it.title, it.summary, it.group.toDomain(), it.nature.toDomain()) }

internal fun VirtueDto.toDomain() = Virtue(
    id, title, summary, group.toDomain(), bodyMarkdown, practices.map { VirtuePractice(it.area, it.example) },
    opposites?.lack, opposites?.excess, purpose, examination, editorial.toDomain(), related.map { it.toDomain() },
)

internal fun FavoriteKind.toDto() = when (this) {
    FavoriteKind.Lesson -> FavoriteKindDto.lesson
    FavoriteKind.Library -> FavoriteKindDto.library
    FavoriteKind.Glossary -> FavoriteKindDto.glossary
    FavoriteKind.Timeline -> FavoriteKindDto.timeline
}

internal fun FavoriteDto.toDomain() = Favorite(
    when (kind) {
        FavoriteKindDto.lesson -> FavoriteKind.Lesson
        FavoriteKindDto.library -> FavoriteKind.Library
        FavoriteKindDto.glossary -> FavoriteKind.Glossary
        FavoriteKindDto.timeline -> FavoriteKind.Timeline
    },
    id, title, available, lessonPath?.let { ActivityPath(it.trailId, it.courseId, it.moduleId, it.lessonId) },
)

internal fun ReportKind.toDto() = when (this) {
    ReportKind.Lesson -> ReportKindDto.lesson
    ReportKind.Library -> ReportKindDto.library
    ReportKind.Glossary -> ReportKindDto.glossary
    ReportKind.Timeline -> ReportKindDto.timeline
    ReportKind.Quiz -> ReportKindDto.quiz
}

internal fun ReportProblem.toDto() = when (this) {
    ReportProblem.Doctrinal -> ReportProblemDto.doctrinal
    ReportProblem.Historical -> ReportProblemDto.historical
    ReportProblem.Typo -> ReportProblemDto.typo
    ReportProblem.Other -> ReportProblemDto.other
}

internal fun DevotionListDto.toDomain() = devotions.map { DevotionItem(it.id, it.title, it.summary, it.nature.toDomain()) }

private fun DevotionStepDto.toDomain() = DevotionStep(prayer?.let { DevotionPrayer(it.id, it.title, it.bodyMarkdown) }, times, instruction)

private fun MysteryGroupDto.toDomain() = MysteryGroup(id, name, weekdays, mysteries.map { Mystery(it.title, it.reference) })

internal fun DevotionDto.toDomain() = Devotion(
    id, title, summary, bodyMarkdown, opening.map { it.toDomain() }, decade.map { it.toDomain() }, closing.map { it.toDomain() },
    groups.map { it.toDomain() }, editorial.toDomain(),
)
