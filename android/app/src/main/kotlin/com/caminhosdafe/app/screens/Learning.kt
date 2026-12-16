package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import com.caminhosdafe.app.ui.countText
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.caminhosdafe.app.R
import com.caminhosdafe.app.ui.ActionLink
import com.caminhosdafe.app.ui.Crumbs
import com.caminhosdafe.app.ui.EditorialBlock
import com.caminhosdafe.app.ui.ListRow
import com.caminhosdafe.app.ui.LocalOpen
import com.caminhosdafe.app.ui.MarkdownBody
import com.caminhosdafe.app.ui.NatureBadge
import com.caminhosdafe.app.ui.NotFound
import com.caminhosdafe.app.ui.NotFoundBody
import com.caminhosdafe.app.ui.Page
import com.caminhosdafe.app.ui.PrimaryButton
import com.caminhosdafe.app.ui.RelatedBlock
import com.caminhosdafe.app.ui.Rule
import com.caminhosdafe.app.ui.SecondaryButton
import com.caminhosdafe.app.ui.SegmentedProgress
import com.caminhosdafe.app.ui.SignInInvite
import com.caminhosdafe.app.ui.Tag
import com.caminhosdafe.app.theme.LocalExtraColors
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.Outcome
import com.caminhosdafe.domain.*
import kotlinx.coroutines.launch


@Composable
private fun Header(number: Int?, title: String, lead: String?) {
    Row(horizontalArrangement = Arrangement.spacedBy(16.dp), verticalAlignment = Alignment.Top) {
        if (number != null) Text(lessonNumberLabel(number), style = MaterialTheme.typography.headlineLarge, color = MaterialTheme.colorScheme.primary)
        Column(verticalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.weight(1f)) {
            Text(title, style = MaterialTheme.typography.titleLarge)
            if (lead != null) Text(lead, style = MaterialTheme.typography.bodyMedium, color = LocalExtraColors.current.body)
        }
    }
}

@Composable
private fun ModuleRows(trail: Trail, course: Course, progress: Progress) {
    val open = LocalOpen.current
    val done = progress.completedLessonIds.toSet()
    val last = progress.lastActivity
    val here = stringResource(R.string.you_are_here)
    course.modules.forEach { mod ->
        val current = last?.trailId == trail.id && last.courseId == course.id && last.moduleId == mod.id
        val count = countText(R.plurals.lessons_count, mod.lessons.size)
        ListRow(
            mod.title,
            description = if (current) "$count · $here" else count,
            aside = stringResource(R.string.trail_progress, mod.lessons.count { it.id in done }, mod.lessons.size),
            onClick = { open(modulePath(trail.id, course.id, mod.id)) },
            below = { SegmentedProgress(mod.lessons.count { it.id in done }, mod.lessons.size) },
        )
        Rule(thick = false)
    }
}

@Composable
fun TrailScreen(repo: AppRepository, trailId: String) = CatalogPage(repo) { s ->
    val trail = s.catalog.findTrail(trailId) ?: return@CatalogPage NotFound(stringResource(R.string.trail_not_found))
    val open = LocalOpen.current
    val done = s.progress.completedLessonIds.toSet()
    val single = trail.hasSingleCourse()
    val modules = trail.courses.flatMap { it.modules }
    val last = s.progress.lastActivity
    Page {
        Crumbs(s.catalog.breadcrumbsFor(CrumbPath(trail.id)))
        val first = if (single) countText(R.plurals.modules_count, modules.size) else countText(R.plurals.courses_count, trail.courses.size)
        Header(s.catalog.trails.indexOf(trail) + 1, trail.title, "$first · ${countText(R.plurals.lessons_count, trail.lessons().size)}.")
        Rule()
        if (single) ModuleRows(trail, trail.courses.first(), s.progress)
        else trail.courses.forEach { course ->
            val lessons = course.modules.flatMap { it.lessons }
            val here = last?.trailId == trail.id && last.courseId == course.id
            ListRow(
                course.title,
                description = countText(R.plurals.modules_count, course.modules.size) + if (here) " · " + stringResource(R.string.you_are_here) else "",
                aside = stringResource(R.string.trail_progress, lessons.count { it.id in done }, lessons.size),
                onClick = { open(trail.courseLinkPath(course.id)) },
                below = { SegmentedProgress(lessons.count { it.id in done }, lessons.size) },
            )
            Rule(thick = false)
        }
    }
}

@Composable
fun CourseScreen(repo: AppRepository, trailId: String, courseId: String) = CatalogPage(repo) { s ->
    val trail = s.catalog.findTrail(trailId)
    val course = s.catalog.findCourse(trailId, courseId)
    if (trail == null || course == null) return@CatalogPage NotFound(stringResource(R.string.course_not_found))
    Page {
        Crumbs(s.catalog.breadcrumbsFor(CrumbPath(trail.id, course.id)))
        Text(course.title, style = MaterialTheme.typography.headlineLarge)
        Rule()
        ModuleRows(trail, course, s.progress)
    }
}

@Composable
fun ModuleScreen(repo: AppRepository, trailId: String, courseId: String, moduleId: String) = CatalogPage(repo) { s ->
    val trail = s.catalog.findTrail(trailId)
    val course = s.catalog.findCourse(trailId, courseId)
    val mod = s.catalog.findModule(trailId, courseId, moduleId)
    if (trail == null || course == null || mod == null) return@CatalogPage NotFound(stringResource(R.string.module_not_found))
    val open = LocalOpen.current
    val done = s.progress.completedLessonIds.toSet()
    // A próxima lição só vale dentro deste módulo (nextLesson segue para os seguintes quando ele termina).
    val next = s.catalog.nextLesson(s.progress, NextLessonScope(trail.id, course.id, mod.id))
        ?.takeIf { it.path.courseId == course.id && it.path.moduleId == mod.id }
    val nextIndex = next?.let { n -> mod.lessons.indexOfFirst { it.id == n.path.lessonId } } ?: -1
    val last = s.progress.lastActivity
    val resuming = next != null && last == next.path
    Page {
        Crumbs(s.catalog.breadcrumbsFor(CrumbPath(trail.id, course.id, mod.id)))
        Text(mod.title, style = MaterialTheme.typography.headlineLarge)
        Text(
            stringResource(
                R.string.module_summary, countText(R.plurals.lessons_count, mod.lessons.size),
                countText(R.plurals.done_count, mod.lessons.count { it.id in done }),
                mod.lessons.sumOf { it.readingMinutes },
            ),
            style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Rule()
        mod.lessons.forEach { lesson ->
            val isNext = lesson.id == next?.path?.lessonId
            val isDone = lesson.id in done
            val quiz = s.progress.quizFor(lesson.id)
            val support = listOfNotNull(
                if (isNext) stringResource(R.string.next_short) else null,
                when {
                    quiz != null && quiz.needsReview() -> stringResource(R.string.quiz_review_short, quiz.bestCorrect, quiz.bestTotal)
                    lesson.hasQuiz && !isDone -> stringResource(R.string.with_quiz)
                    else -> null
                },
            ).joinToString(" · ").ifEmpty { null }
            ListRow(
                lesson.title, description = support, aside = stringResource(R.string.home_minutes, lesson.readingMinutes),
                status = when { isNext -> stringResource(R.string.next_lesson); isDone -> stringResource(R.string.completed); else -> null },
                onClick = { open(lessonPath(ActivityPath(trail.id, course.id, mod.id, lesson.id))) },
            )
            Rule(thick = false)
        }
        if (next != null) {
            PrimaryButton(stringResource(if (resuming) R.string.resume_lesson else R.string.start_lesson, lessonNumberLabel(nextIndex + 1)), { open(lessonPath(next.path)) })
        } else Text("✓ " + stringResource(R.string.module_all_done), style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun LessonScreen(repo: AppRepository, path: ActivityPath) = CatalogPage(repo) { s ->
    if (!s.catalog.isLessonListed(path)) return@CatalogPage NotFound(stringResource(R.string.lesson_not_found))
    val open = LocalOpen.current
    // Só quem tem conta grava a última atividade; visitante não faz a chamada.
    LaunchedEffect(s.signedIn, path) { if (s.signedIn) repo.putActivity(path) }
    val lessonVm = rememberLoad("lesson") { repo.lesson(path.lessonId) }
    val neighbors = s.catalog.neighbors(path)
    Page {
        Crumbs(s.catalog.breadcrumbsFor(CrumbPath(path.trailId, path.courseId, path.moduleId, path.lessonId)))
        FlowRow(horizontalArrangement = Arrangement.spacedBy(16.dp)) {
            ReportButton(repo, ReportKind.Lesson, path.lessonId)
            FavoriteToggle(repo, FavoriteKind.Lesson, path.lessonId)
        }
        Loaded(lessonVm, stringResource(R.string.loading_lesson), notFound = { NotFoundBody(stringResource(R.string.lesson_not_found)) }) { lesson ->
            LessonArticle(repo, path, lesson, s)
        }
        if (neighbors.previous != null || neighbors.next != null) {
            Rule()
            neighbors.previous?.let { NeighborLink(stringResource(R.string.previous_lesson), it.title, false) { open(lessonPath(it.path)) } }
            neighbors.next?.let { NeighborLink(stringResource(R.string.next_lesson_link), it.title, true) { open(lessonPath(it.path)) } }
        }
    }
}

@Composable
private fun NeighborLink(label: String, title: String, forward: Boolean, onClick: () -> Unit) {
    Column(Modifier.fillMaxWidth()) {
        ActionLink(if (forward) "$label →" else "← $label", onClick)
        Text(title, style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

@Composable
private fun LessonArticle(repo: AppRepository, path: ActivityPath, lesson: LessonContent, s: HomeState.Ready) {
    Column(verticalArrangement = Arrangement.spacedBy(24.dp)) {
        Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
            @OptIn(ExperimentalLayoutApi::class)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                NatureBadge(lesson.editorial.nature)
                Tag(stringResource(R.string.home_minutes, lesson.readingMinutes))
                val n = lesson.editorial.references.size
                if (n > 0) Tag(countText(R.plurals.sources_count, n))
            }
            Text(lesson.title, style = MaterialTheme.typography.titleLarge)
        }
        MarkdownBody(lesson.bodyMarkdown, article = true, omitTitle = lesson.title)
        EditorialBlock(lesson.editorial)
        if (lesson.quizId != null) QuizControl(repo, path, lesson.quizId!!, s.progress) else Completion(repo, path.lessonId, s)
        RelatedBlock(lesson.related)
    }
}

@Composable
private fun QuizControl(repo: AppRepository, path: ActivityPath, quizId: String, progress: Progress) {
    val open = LocalOpen.current
    val quiz = progress.quizFor(path.lessonId)
    val count by produceState<Int?>(null, quizId) { value = (repo.quiz(quizId) as? Outcome.Ok)?.value?.questions?.size }
    val questions = count ?: quiz?.bestTotal
    val done = path.lessonId in progress.completedLessonIds
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Rule()
        val verb = stringResource(if (quiz != null) R.string.quiz_redo else R.string.quiz_do)
        PrimaryButton(if (questions == null) verb else "$verb (${countText(R.plurals.questions_count, questions)})", { open(quizPath(path)) })
        Text(
            stringResource(if (done) R.string.quiz_done_note else R.string.quiz_needed_note) +
                (quiz?.let { " " + stringResource(R.string.quiz_best, it.bestCorrect, it.bestTotal, it.stateLabel()) } ?: ""),
            style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        if (quiz != null && quiz.needsReview()) Text(stringResource(R.string.quiz_review_hint), style = MaterialTheme.typography.labelLarge)
    }
}

@Composable
private fun Completion(repo: AppRepository, lessonId: String, s: HomeState.Ready) {
    val scope = rememberCoroutineScope()
    var error by remember { mutableStateOf<Int?>(null) }
    var busy by remember { mutableStateOf(false) }
    val completed = lessonId in s.progress.completedLessonIds
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Rule()
        if (!s.signedIn) SignInInvite()
        else {
            if (completed) SecondaryButton("✓ " + stringResource(R.string.completed), {}, enabled = false)
            else PrimaryButton(stringResource(R.string.complete_lesson), {
                busy = true; error = null
                scope.launch {
                    (repo.completeLesson(lessonId) as? Outcome.Failed)?.let { error = if (it.status == 409) R.string.complete_needs_quiz else R.string.complete_error }
                    busy = false
                }
            }, enabled = !busy)
        }
        error?.let { Text("✕ " + stringResource(it), style = MaterialTheme.typography.labelLarge) }
    }
}
