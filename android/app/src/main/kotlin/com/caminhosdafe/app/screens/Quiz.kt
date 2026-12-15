package com.caminhosdafe.app.screens

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.selection.selectable
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.compose.viewModel
import com.caminhosdafe.app.R
import com.caminhosdafe.app.theme.MinTarget
import com.caminhosdafe.app.ui.ActionLink
import com.caminhosdafe.app.ui.Crumbs
import com.caminhosdafe.app.ui.ListRow
import com.caminhosdafe.app.ui.LocalOpen
import com.caminhosdafe.app.ui.NatureBadge
import com.caminhosdafe.app.ui.NotFound
import com.caminhosdafe.app.ui.NotFoundBody
import com.caminhosdafe.app.ui.Page
import com.caminhosdafe.app.ui.PageTitle
import com.caminhosdafe.app.ui.PrimaryButton
import com.caminhosdafe.app.ui.Rule
import com.caminhosdafe.app.ui.SecondaryButton
import com.caminhosdafe.app.ui.SegmentedProgress
import com.caminhosdafe.app.ui.SignInInvite
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.Outcome
import com.caminhosdafe.domain.*
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

data class QuizUi(
    val step: Int = 0,
    val answers: Map<String, String> = emptyMap(),
    val result: AttemptResult? = null,
    val submitting: Boolean = false,
    val error: Boolean = false,
)

/** As respostas e o passo vivem aqui, não na rota: sair do quiz as descarta e o passo nunca passa da primeira pergunta sem resposta. */
class QuizViewModel(private val repo: AppRepository, val quiz: Quiz) : ViewModel() {
    private val _ui = MutableStateFlow(QuizUi())
    val ui: StateFlow<QuizUi> = _ui

    private fun firstUnanswered(u: QuizUi) = quiz.questions.indexOfFirst { it.id !in u.answers }.let { if (it < 0) quiz.questions.size else it }

    fun answer(optionId: String) {
        val u = _ui.value
        val q = quiz.questions.getOrNull(u.step) ?: return
        if (u.submitting || u.result != null) return
        _ui.value = u.copy(answers = u.answers + (q.id to optionId), error = false)
    }

    fun previous() { _ui.value = _ui.value.let { if (it.step > 0 && it.result == null) it.copy(step = it.step - 1) else it } }

    fun next() {
        val u = _ui.value
        val q = quiz.questions.getOrNull(u.step) ?: return
        if (q.id !in u.answers || u.submitting) return
        if (u.step < quiz.questions.lastIndex) {
            _ui.value = u.copy(step = minOf(u.step + 1, firstUnanswered(u)))
            return
        }
        _ui.value = u.copy(submitting = true, error = false)
        viewModelScope.launch {
            val sent = quiz.questions.map { it.id to u.answers.getValue(it.id) }
            when (val r = repo.submitAttempt(quiz.id, sent)) {
                is Outcome.Ok -> _ui.value = _ui.value.copy(result = r.value, submitting = false)
                is Outcome.Failed -> _ui.value = _ui.value.copy(submitting = false, error = true)
            }
        }
    }

    /** "Tentar de novo" começa da pergunta 1 sem respostas guardadas. */
    fun retry() { _ui.value = QuizUi() }
}

@Composable
fun QuizScreen(repo: AppRepository, path: ActivityPath) = CatalogPage(repo) { s ->
    if (!s.catalog.isLessonListed(path)) return@CatalogPage NotFound(stringResource(R.string.lesson_not_found))
    val open = LocalOpen.current
    val lessonVm = rememberLoad("lesson") { repo.lesson(path.lessonId) }
    Page {
        Crumbs(s.catalog.breadcrumbsFor(CrumbPath(path.trailId, path.courseId, path.moduleId, path.lessonId, quiz = true)))
        ActionLink("← " + stringResource(R.string.back_to_lesson), { open(lessonPath(path)) })
        Loaded(lessonVm, stringResource(R.string.loading_quiz), notFound = { NotFoundBody(stringResource(R.string.lesson_not_found)) }) { lesson ->
            val quizId = lesson.quizId
            if (quizId == null) Text(stringResource(R.string.no_quiz), style = MaterialTheme.typography.titleLarge)
            else {
                val quizVm = rememberLoad("quiz") { repo.quiz(quizId) }
                Loaded(quizVm, stringResource(R.string.loading_quiz), notFound = { NotFoundBody(stringResource(R.string.no_quiz)) }) { quiz ->
                    QuizRunner(repo, path, lesson.title, quiz, s)
                }
            }
        }
    }
}

@Composable
private fun QuizRunner(repo: AppRepository, path: ActivityPath, lessonTitle: String, quiz: Quiz, s: HomeState.Ready) {
    val vm = viewModel(key = "run-${quiz.id}") { QuizViewModel(repo, quiz) }
    val ui by vm.ui.collectAsStateWithLifecycle()
    // Voltar na pergunta 2 em diante vai à anterior; na primeira (ou no resultado) sai da tela.
    BackHandler(enabled = ui.result == null && ui.step > 0) { vm.previous() }
    NatureBadge(quiz.editorial.nature)
    val result = ui.result
    if (result != null) QuizResultView(repo, path, lessonTitle, quiz, result, s, vm::retry)
    else if (quiz.questions.isEmpty()) Text(stringResource(R.string.quiz_empty), style = MaterialTheme.typography.titleLarge)
    else QuestionStep(lessonTitle, quiz, ui, vm)
}

@Composable
private fun QuestionStep(lessonTitle: String, quiz: Quiz, ui: QuizUi, vm: QuizViewModel) {
    val total = quiz.questions.size
    val question = quiz.questions[ui.step]
    val answer = ui.answers[question.id]
    val pass = if (quiz.pass == total) stringResource(R.string.quiz_pass_all) else stringResource(R.string.quiz_pass_some, quiz.pass, total)
    Column(verticalArrangement = Arrangement.spacedBy(20.dp)) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
            Text(stringResource(R.string.quiz_header, lessonTitle).uppercase(), Modifier.weight(1f), style = MaterialTheme.typography.labelSmall)
            Text(stringResource(R.string.quiz_step, ui.step + 1, total), style = MaterialTheme.typography.labelSmall)
        }
        SegmentedProgress(ui.step, total)
        Text(pass, style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Text(question.prompt, style = MaterialTheme.typography.titleMedium)
        Column {
            Rule(thick = false)
            question.options.forEachIndexed { i, option ->
                val selected = answer == option.id
                Row(
                    Modifier.fillMaxWidth().heightIn(min = MinTarget).selectable(selected, role = Role.RadioButton) { vm.answer(option.id) }.padding(vertical = 12.dp),
                    horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.Top,
                ) {
                    Text(question.letter(option.id, i), Modifier.padding(horizontal = 4.dp), style = MaterialTheme.typography.labelLarge, color = if (selected) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onBackground)
                    Text(option.text, style = MaterialTheme.typography.labelLarge.copy(fontWeight = if (selected) androidx.compose.ui.text.font.FontWeight.Bold else androidx.compose.ui.text.font.FontWeight.Medium))
                }
                Rule(thick = selected, modifier = Modifier)
            }
        }
        if (ui.step > 0) SecondaryButton("← " + stringResource(R.string.previous), vm::previous)
        PrimaryButton(stringResource(if (ui.step == total - 1) R.string.quiz_submit else R.string.next), vm::next, enabled = answer != null && !ui.submitting)
        if (ui.error) Text("✕ " + stringResource(R.string.quiz_submit_error), style = MaterialTheme.typography.labelLarge)
    }
}

@Composable
private fun QuizResultView(repo: AppRepository, path: ActivityPath, lessonTitle: String, quiz: Quiz, r: AttemptResult, s: HomeState.Ready, onRetry: () -> Unit) {
    val open = LocalOpen.current
    // A lição recém-aprovada já conta como concluída, para a "próxima" nunca ser ela mesma.
    val done = if (r.passed) s.progress.copy(completedLessonIds = s.progress.completedLessonIds + path.lessonId) else s.progress
    val next = if (r.passed) s.catalog.nextLesson(done, NextLessonScope(path.trailId, path.courseId, path.moduleId)) else null
    Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
        Text(stringResource(R.string.quiz_header, lessonTitle).uppercase(), style = MaterialTheme.typography.labelSmall)
        Rule()
        Text("${r.correct}/${r.total}", style = MaterialTheme.typography.headlineLarge)
        Text(stringResource(R.string.quiz_you_got, r.correct, r.total), style = MaterialTheme.typography.labelLarge)
        PageTitle(stringResource(if (r.passed) R.string.quiz_passed else R.string.quiz_failed))
        if (r.passed && r.saved) Text(stringResource(R.string.quiz_lesson_done), style = MaterialTheme.typography.labelLarge)
        if (r.saved) {
            Text("+${r.xpAwarded} XP" + if (r.xpAwarded == 0) " — " + stringResource(R.string.quiz_xp_zero) else "", style = MaterialTheme.typography.labelLarge)
        } else SignInInvite(stringResource(R.string.quiz_not_saved))
        Text(
            when {
                r.passed && r.saved && r.correct < r.total -> stringResource(R.string.quiz_marked_review)
                r.passed -> ""
                else -> stringResource(R.string.quiz_read_explanations) + if (r.lessonCompleted) " " + stringResource(R.string.quiz_still_done) else ""
            },
            style = MaterialTheme.typography.bodyMedium,
        )
        if (r.passed) {
            if (next != null) PrimaryButton(stringResource(R.string.quiz_next_lesson, next.title), { open(lessonPath(next.path)) })
            else PrimaryButton(stringResource(R.string.quiz_back_trail), { open(trailPath(path.trailId)) })
            SecondaryButton(stringResource(R.string.quiz_retry_again), onRetry)
            if (next != null) SecondaryButton(stringResource(R.string.quiz_back_trail), { open(trailPath(path.trailId)) })
        } else {
            PrimaryButton(stringResource(R.string.quiz_retry), onRetry)
            SecondaryButton(stringResource(R.string.quiz_reread), { open(lessonPath(path)) })
            SecondaryButton(stringResource(R.string.quiz_back_trail), { open(trailPath(path.trailId)) })
        }
        Rule()
        Text(stringResource(R.string.quiz_answers).uppercase(), style = MaterialTheme.typography.labelSmall)
        quiz.questions.forEachIndexed { i, q ->
            val res = r.results.firstOrNull { it.questionId == q.id } ?: return@forEachIndexed
            var open by remember { mutableStateOf(false) }
            fun optionText(id: String) = q.options.firstOrNull { it.id == id }?.text ?: id
            fun letter(id: String) = q.options.indexOfFirst { it.id == id }.let { idx -> if (idx >= 0) q.letter(id, idx) + " · " else "" }
            Column(Modifier.fillMaxWidth().padding(vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                Text((if (res.isCorrect) "✓ " else "✕ ") + q.prompt, style = MaterialTheme.typography.labelLarge.copy(fontWeight = androidx.compose.ui.text.font.FontWeight.Bold))
                Text(stringResource(if (res.isCorrect) R.string.quiz_correct else R.string.quiz_incorrect), style = MaterialTheme.typography.labelSmall, color = if (res.isCorrect) com.caminhosdafe.app.theme.LocalExtraColors.current.correct else MaterialTheme.colorScheme.onBackground)
                ActionLink(stringResource(if (open) R.string.quiz_hide_explanation else R.string.quiz_show_explanation), { open = !open })
                if (open) {
                    Text(stringResource(R.string.quiz_your_answer, letter(res.chosenOptionId) + optionText(res.chosenOptionId)), style = MaterialTheme.typography.bodyMedium)
                    if (!res.isCorrect) Text(stringResource(R.string.quiz_right_answer, letter(res.correctOptionId) + optionText(res.correctOptionId)), style = MaterialTheme.typography.bodyMedium)
                    Text(res.explanation, style = MaterialTheme.typography.bodyMedium)
                }
            }
            Rule(thick = false)
        }
        ReportButton(repo, ReportKind.Quiz, quiz.id)
    }
}

@Composable
fun ReviewScreen(repo: AppRepository) = CatalogPage(repo) { s ->
    val open = LocalOpen.current
    val items = s.progress.quizzes.filter { it.needsReview() }
    val target = if (items.isEmpty()) s.catalog.continueTarget(s.progress) else null
    val targetTrail = target?.let { s.catalog.findTrail(it.lesson.path.trailId) }
    val firstTrail = if (items.isEmpty() && target == null && s.progress.lastActivity == null) s.catalog.trails.firstOrNull() else null
    Page {
        PageTitle(stringResource(R.string.review_title))
        when {
            !s.signedIn -> SignInInvite(stringResource(R.string.review_invite))
            items.isEmpty() -> Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Rule()
                Text(stringResource(R.string.review_empty_title), style = MaterialTheme.typography.titleLarge)
                Text(stringResource(R.string.review_empty_body), style = MaterialTheme.typography.bodyMedium)
                if (target != null && targetTrail != null) ActionLink(stringResource(R.string.review_continue, targetTrail.title) + " →", { open(lessonPath(target.lesson.path)) })
                else if (firstTrail != null) ActionLink(stringResource(R.string.review_begin, firstTrail.title) + " →", { open(trailPath(firstTrail.id)) })
            }
            else -> Column {
                Rule()
                items.forEach { q ->
                    val loc = s.catalog.firstLessonLocation(q.lessonId)
                    ListRow(
                        loc?.title ?: q.lessonId,
                        description = stringResource(R.string.review_result, q.stateLabel(), q.bestCorrect, q.bestTotal),
                        status = if (loc == null) stringResource(R.string.lesson_outside_catalog) else null,
                        onClick = loc?.let { { open(lessonPath(it.path)) } },
                    )
                    if (loc != null) ActionLink(stringResource(R.string.review_redo) + " →", { open(quizPath(loc.path)) })
                    Rule(thick = false)
                }
            }
        }
    }
}
