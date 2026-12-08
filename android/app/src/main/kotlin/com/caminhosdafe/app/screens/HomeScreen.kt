package com.caminhosdafe.app.screens

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.caminhosdafe.app.R
import com.caminhosdafe.app.theme.LocalExtraColors
import com.caminhosdafe.app.theme.MinTarget
import com.caminhosdafe.app.ui.ActionLink
import com.caminhosdafe.app.ui.ErrorState
import com.caminhosdafe.app.ui.LoadingSkeleton
import com.caminhosdafe.app.ui.Rule
import com.caminhosdafe.app.ui.SegmentedProgress
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.domain.Catalog
import com.caminhosdafe.domain.ContinueTarget
import com.caminhosdafe.domain.Progress
import com.caminhosdafe.domain.Xp
import com.caminhosdafe.domain.continueTarget
import com.caminhosdafe.domain.firstLessonLocation
import com.caminhosdafe.domain.needsReview

/** Início, como a web (HomePage.tsx). Destinos de changes futuras abrem o "em breve". */
@Composable
fun HomeScreen(
    repo: AppRepository,
    onSignIn: () -> Unit,
    onSignUp: () -> Unit,
    onAccount: () -> Unit,
    onSoon: (title: String) -> Unit,
    onTab: (graph: String) -> Unit,
) {
    val vm = viewModel { HomeViewModel(repo) }
    val state by vm.state.collectAsStateWithLifecycle()
    Column {
        Row(Modifier.fillMaxWidth().padding(start = 24.dp, end = 12.dp, top = 12.dp), verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Text(stringResource(R.string.brand_line1), style = MaterialTheme.typography.titleLarge)
                Text(stringResource(R.string.brand_line2), style = MaterialTheme.typography.titleLarge)
            }
            ActionLink(stringResource(R.string.account_action), onAccount)
        }
        Rule(Modifier.padding(top = 8.dp))
        when (val s = state) {
            HomeState.Loading -> LoadingSkeleton(stringResource(R.string.loading_catalog))
            is HomeState.Error -> ErrorState(s.kind, vm::retry)
            is HomeState.Ready -> HomeContent(s, onSignIn, onSignUp, onSoon, onTab)
        }
    }
}

@Composable
private fun HomeContent(
    s: HomeState.Ready,
    onSignIn: () -> Unit,
    onSignUp: () -> Unit,
    onSoon: (String) -> Unit,
    onTab: (String) -> Unit,
) {
    val target = s.catalog.continueTarget(s.progress)
    val reviews = s.progress.quizzes.filter { it.needsReview() }
    val completed = s.progress.completedLessonIds.toSet()
    val currentTrail = s.progress.lastActivity?.trailId

    LazyColumn(contentPadding = androidx.compose.foundation.layout.PaddingValues(24.dp), verticalArrangement = Arrangement.spacedBy(32.dp)) {
        if (target != null || s.progress.lastActivity == null) {
            item { if (target != null) ContinueBlock(s.catalog, target, onSoon) else WelcomeBlock(s.catalog, onSoon) }
        }
        item { if (s.signedIn) LevelCard(s.progress.xp) else SignInInvite(onSignIn, onSignUp) }
        if (reviews.isNotEmpty()) item { ReviewStrip(s.catalog, s.progress, reviews.size) { onTab("revisar") } }
        item {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(stringResource(R.string.home_trails).uppercase(), style = MaterialTheme.typography.labelSmall)
                Rule()
                s.catalog.trails.forEachIndexed { index, trail ->
                    val lessons = trail.courses.flatMap { c -> c.modules }.flatMap { it.lessons }
                    val done = lessons.count { it.id in completed }
                    TrailRow(
                        number = index + 1, title = trail.title,
                        description = trail.courses.flatMap { c -> c.modules }.joinToString(" · ") { it.title },
                        done = done, total = lessons.size, current = trail.id == currentTrail,
                    ) { onSoon(trail.title) }
                    Rule(thick = false)
                }
            }
        }
        if (s.signedIn) item { Footer(reviews.size, s.favorites, onTab) }
    }
}

@Composable
private fun ContinueBlock(catalog: Catalog, target: ContinueTarget, onSoon: (String) -> Unit) {
    val lesson = target.lesson
    val trail = catalog.trails.firstOrNull { it.id == lesson.path.trailId }
    val mod = trail?.courses?.firstOrNull { it.id == lesson.path.courseId }?.modules?.firstOrNull { it.id == lesson.path.moduleId }
    val index = mod?.lessons?.indexOfFirst { it.id == lesson.path.lessonId } ?: -1
    val resume = target.kind == ContinueTarget.Kind.Continue
    val parts = listOfNotNull(
        trail?.title,
        mod?.title,
        if (mod != null && index >= 0) stringResource(R.string.home_lesson_position, index + 1, mod.lessons.size) else null,
        if (mod != null && index >= 0) stringResource(R.string.home_minutes, mod.lessons[index].readingMinutes) else null,
    )
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Rule(Modifier.padding(bottom = 4.dp))
        Text(stringResource(if (resume) R.string.home_continue_label else R.string.home_next_label).uppercase(), style = MaterialTheme.typography.labelSmall)
        Text(lesson.title, style = MaterialTheme.typography.headlineLarge)
        Text(parts.joinToString(" · "), style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
        ActionLink(
            stringResource(if (resume) R.string.home_resume else R.string.home_begin) + " →",
            { onSoon(lesson.title) },
        )
    }
}

@Composable
private fun WelcomeBlock(catalog: Catalog, onSoon: (String) -> Unit) {
    val first = catalog.trails.firstOrNull()
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Rule()
        Text(stringResource(R.string.home_welcome_label).uppercase(), style = MaterialTheme.typography.labelSmall)
        Text(stringResource(R.string.home_welcome_start) + if (first != null) ":" else ".", style = MaterialTheme.typography.bodyLarge, color = LocalExtraColors.current.body)
        if (first != null) ActionLink(first.title, { onSoon(first.title) })
    }
}

@Composable
private fun SignInInvite(onSignIn: () -> Unit, onSignUp: () -> Unit) {
    Column {
        Rule()
        Text(stringResource(R.string.invite_default), Modifier.padding(top = 12.dp), style = MaterialTheme.typography.bodyMedium, color = LocalExtraColors.current.body)
        Row {
            ActionLink(stringResource(R.string.sign_in), onSignIn)
            ActionLink(stringResource(R.string.sign_up), onSignUp)
        }
    }
}

@Composable
private fun LevelCard(xp: Xp) {
    var open by remember { mutableStateOf(false) }
    val missing = maxOf(0, xp.nextLevelAt - xp.total)
    val level = xp.level.toString().padStart(2, '0')
    Column {
        Rule()
        Row(Modifier.padding(top = 4.dp), verticalAlignment = Alignment.CenterVertically) {
            Text(
                stringResource(R.string.level_label).uppercase() + " " + level,
                Modifier.semantics { contentDescription = "Nível $level" },
                style = MaterialTheme.typography.labelSmall,
            )
            val help = stringResource(R.string.level_help)
            TextButton({ open = !open }, Modifier.heightIn(min = MinTarget).semantics { contentDescription = help }) { Text("?", style = MaterialTheme.typography.labelSmall) }
            Text(stringResource(R.string.level_xp, xp.total, xp.nextLevelAt, missing), style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        if (open) {
            Text(stringResource(R.string.level_explain, missing, xp.level + 1), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}

@Composable
private fun ReviewStrip(catalog: Catalog, progress: Progress, count: Int, onReview: () -> Unit) {
    val reviews = progress.quizzes.filter { it.needsReview() }
    val summary = reviews.take(2).joinToString("") { q ->
        " · ${catalog.firstLessonLocation(q.lessonId)?.title ?: q.lessonId} (${q.bestCorrect}/${q.bestTotal})"
    } + if (count > 2) " · " + stringResource(R.string.home_review_and_more, count - 2) else ""
    Column {
        Rule(thick = false)
        Text(
            stringResource(R.string.home_review_title, pluralStringResource(R.plurals.lessons_count, count, count)) + summary,
            Modifier.padding(top = 12.dp),
            style = MaterialTheme.typography.labelLarge,
        )
        ActionLink(stringResource(R.string.home_review_action), onReview)
        Rule(thick = false)
    }
}

@Composable
private fun TrailRow(number: Int, title: String, description: String, done: Int, total: Int, current: Boolean, onClick: () -> Unit) {
    val complete = total > 0 && done >= total
    val status = when {
        current -> stringResource(R.string.trail_current)
        complete -> stringResource(R.string.trail_done)
        else -> null
    }
    val progressText = stringResource(R.string.trail_progress_a11y, done, total)
    Column(
        Modifier.fillMaxWidth().heightIn(min = MinTarget).clickable(role = Role.Button, onClick = onClick)
            .semantics(mergeDescendants = true) { contentDescription = listOfNotNull("${number.toString().padStart(2, '0')}. $title", progressText, status).joinToString(", ") }
            .padding(vertical = 12.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.Top) {
            Text(
                number.toString().padStart(2, '0'), style = MaterialTheme.typography.titleLarge,
                color = if (current) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onBackground,
            )
            Column(Modifier.weight(1f)) {
                Text(title, style = MaterialTheme.typography.titleMedium)
                if (description.isNotEmpty()) Text(description, style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            Text(
                stringResource(R.string.trail_progress, done, total) + if (current) " →" else if (complete) " ✓" else "",
                style = MaterialTheme.typography.labelLarge,
                color = if (current) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        SegmentedProgress(done, total)
    }
}

@Composable
private fun Footer(reviewCount: Int, favorites: Int?, onTab: (String) -> Unit) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        TextButton({ onTab("revisar") }, Modifier.heightIn(min = MinTarget)) {
            Text(
                stringResource(R.string.home_review_title, pluralStringResource(R.plurals.lessons_count, reviewCount, reviewCount)),
                style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        if (favorites != null) {
            Text("·", color = MaterialTheme.colorScheme.onSurfaceVariant)
            TextButton({ onTab("favoritos") }, Modifier.heightIn(min = MinTarget)) {
                Text(pluralStringResource(R.plurals.favorites_count, favorites, favorites), style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
    }
}
