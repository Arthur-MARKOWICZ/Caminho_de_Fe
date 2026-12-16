package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.caminhosdafe.app.R
import com.caminhosdafe.app.theme.MinTarget
import com.caminhosdafe.app.ui.ActionLink
import com.caminhosdafe.app.ui.ErrorState
import com.caminhosdafe.app.ui.LoadingSkeleton
import com.caminhosdafe.app.ui.LocalOpen
import com.caminhosdafe.app.ui.PrimaryButton
import com.caminhosdafe.app.ui.SecondaryButton
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.Outcome
import com.caminhosdafe.data.SessionState
import com.caminhosdafe.domain.FavoriteKind
import com.caminhosdafe.domain.ReportKind
import com.caminhosdafe.domain.ReportProblem
import kotlinx.coroutines.launch

/** Catálogo e progresso para as telas de trilha, curso, módulo, lição e Revisar; recarregam quando o progresso muda. */
@Composable
fun CatalogPage(repo: AppRepository, content: @Composable (HomeState.Ready) -> Unit) {
    val vm = viewModel(key = "catalog") { HomeViewModel(repo, withFavorites = false) }
    val state by vm.state.collectAsStateWithLifecycle()
    when (val s = state) {
        HomeState.Loading -> LoadingSkeleton(stringResource(R.string.loading_catalog))
        is HomeState.Error -> ErrorState(s.kind, vm::retry)
        is HomeState.Ready -> content(s)
    }
}

/** Favoritar: marca o estado na hora e desfaz se a chamada falhar; visitante vê o convite para entrar. */
@Composable
fun FavoriteToggle(repo: AppRepository, kind: FavoriteKind, id: String) {
    val session by repo.session.collectAsStateWithLifecycle()
    val open = LocalOpen.current
    if (session !is SessionState.SignedIn) {
        ActionLink("☆ " + stringResource(R.string.favorite_sign_in), { open("/entrar") })
        return
    }
    val revision by repo.revision.collectAsStateWithLifecycle()
    var on by remember(kind, id) { mutableStateOf<Boolean?>(null) }
    var busy by remember { mutableStateOf(false) }
    var failed by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    LaunchedEffect(kind, id, revision) {
        if (!busy) (repo.favorites() as? Outcome.Ok)?.let { r -> on = r.value.any { it.kind == kind && it.id == id } }
    }
    val pressed = on == true
    val pressedText = stringResource(R.string.favorite_pressed)
    Column {
        TextButton(
            {
                val was = on ?: return@TextButton
                on = !was; busy = true; failed = false
                scope.launch {
                    val r = if (was) repo.removeFavorite(kind, id) else repo.addFavorite(kind, id)
                    if (r is Outcome.Failed) { on = was; failed = true }
                    busy = false
                }
            },
            Modifier.heightIn(min = MinTarget).semantics { if (pressed) stateDescription = pressedText },
            enabled = on != null && !busy,
        ) {
            Text((if (pressed) "★ " else "☆ ") + stringResource(R.string.favorite_action), style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onBackground)
        }
        if (failed) Text("✕ " + stringResource(R.string.favorite_error), style = MaterialTheme.typography.labelLarge)
    }
}

private const val MAX_REPORT = 2000

/** "Reportar um problema": abre o formulário (vale também para visitante) e confirma o envio. */
@Composable
fun ReportButton(repo: AppRepository, kind: ReportKind, id: String) {
    var open by rememberSaveable { mutableStateOf(false) }
    var sent by remember { mutableStateOf(false) }
    Column {
        ActionLink(stringResource(R.string.report_action), { sent = false; open = true })
        if (sent) Text(stringResource(R.string.report_sent), style = MaterialTheme.typography.labelLarge)
    }
    if (open) ReportDialog(repo, kind, id, onDismiss = { open = false }, onSent = { open = false; sent = true })
}

@Composable
private fun ReportDialog(repo: AppRepository, kind: ReportKind, id: String, onDismiss: () -> Unit, onSent: () -> Unit) {
    var problem by rememberSaveable { mutableStateOf(ReportProblem.Typo) }
    var body by rememberSaveable { mutableStateOf("") }
    var email by rememberSaveable { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<Int?>(null) }
    var failure by remember { mutableStateOf<com.caminhosdafe.domain.FailureKind?>(null) }
    val scope = rememberCoroutineScope()
    AlertDialog(
        onDismissRequest = onDismiss,
        modifier = Modifier.padding(16.dp),
        properties = androidx.compose.ui.window.DialogProperties(usePlatformDefaultWidth = false),
        shape = RoundedCornerShape(0.dp),
        title = { Text(stringResource(R.string.report_action), style = MaterialTheme.typography.titleLarge) },
        text = {
            Column(Modifier.verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text(stringResource(R.string.report_kind_label).uppercase(), style = MaterialTheme.typography.labelSmall)
                ReportProblem.entries.forEach { p ->
                    Row(
                        Modifier.fillMaxWidth().heightIn(min = MinTarget).selectable(problem == p, role = Role.RadioButton) { problem = p },
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        RadioButton(problem == p, null)
                        Text(p.label, Modifier.padding(start = 8.dp), style = MaterialTheme.typography.labelLarge)
                    }
                }
                OutlinedTextField(
                    body, { body = it.take(MAX_REPORT) }, Modifier.fillMaxWidth(), shape = RoundedCornerShape(0.dp), minLines = 4,
                    label = { Text(stringResource(R.string.report_body_label), style = MaterialTheme.typography.labelSmall) },
                    supportingText = { Text("${body.length}/$MAX_REPORT") },
                )
                OutlinedTextField(
                    email, { email = it.take(254) }, Modifier.fillMaxWidth(), shape = RoundedCornerShape(0.dp), singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email),
                    label = { Text(stringResource(R.string.report_email_label), style = MaterialTheme.typography.labelSmall) },
                )
                Text(stringResource(R.string.report_privacy), style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
                error?.let { Text("✕ " + stringResource(it), style = MaterialTheme.typography.labelLarge) }
                failure?.let { Text("✕ " + com.caminhosdafe.app.ui.failureText(it), style = MaterialTheme.typography.labelLarge) }
            }
        },
        confirmButton = {
            PrimaryButton(
                stringResource(if (busy) R.string.report_sending else R.string.report_send),
                {
                    busy = true; error = null; failure = null
                    scope.launch {
                        when (val r = repo.report(kind, id, problem, body.trim(), email.trim())) {
                            is Outcome.Ok -> onSent()
                            is Outcome.Failed -> when (r.status) {
                                400 -> error = R.string.report_error_400
                                404 -> error = R.string.report_error_404
                                else -> failure = com.caminhosdafe.domain.failureKindOf(r.status)
                            }
                        }
                        busy = false
                    }
                },
                enabled = !busy && body.isNotBlank(),
            )
        },
        dismissButton = { SecondaryButton(stringResource(R.string.cancel), onDismiss) },
    )
}
