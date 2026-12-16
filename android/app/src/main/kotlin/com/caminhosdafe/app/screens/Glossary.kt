package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.unit.dp
import com.caminhosdafe.app.R
import com.caminhosdafe.app.theme.MinTarget
import com.caminhosdafe.app.ui.EditorialBlock
import com.caminhosdafe.app.ui.MarkdownBody
import com.caminhosdafe.app.ui.NatureBadge
import com.caminhosdafe.app.ui.NotFound
import com.caminhosdafe.app.ui.PageTitle
import com.caminhosdafe.app.ui.Rule
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.domain.FavoriteKind
import com.caminhosdafe.domain.GlossaryTerm
import com.caminhosdafe.domain.ReportKind
import com.caminhosdafe.domain.firstSentence
import com.caminhosdafe.domain.groupByLetter
import com.caminhosdafe.domain.markdownText
import com.caminhosdafe.domain.matchesQuery
import kotlinx.coroutines.launch

private sealed interface GRow {
    data class Letter(val letter: Char) : GRow
    data class Term(val term: GlossaryTerm) : GRow
}

@Composable
fun GlossaryScreen(repo: AppRepository, termId: String?) {
    val vm = rememberLoad("glossary") { repo.glossary() }
    Loaded(vm, stringResource(R.string.glossary_loading)) { terms ->
        if (termId != null && terms.none { it.id == termId }) NotFound(stringResource(R.string.term_not_found), stringResource(R.string.back_to_glossary), "/glossario")
        else GlossaryList(repo, terms, termId)
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun GlossaryList(repo: AppRepository, all: List<GlossaryTerm>, termId: String?) {
    var query by rememberSaveable { mutableStateOf("") }
    // Abrir por id expande o termo e limpa uma busca que o esconderia.
    var expanded by remember(termId) { mutableStateOf(setOfNotNull(termId)) }
    val terms = all.filter { matchesQuery(query, it.term, markdownText(it.definitionMarkdown)) }
    val groups = groupByLetter(terms) { it.term }
    val rows = groups.flatMap { (letter, ts) -> listOf<GRow>(GRow.Letter(letter)) + ts.map { GRow.Term(it) } }
    val state = rememberLazyListState()
    val scope = rememberCoroutineScope()
    LaunchedEffect(termId, all) {
        if (termId != null) {
            val index = rows.indexOfFirst { it is GRow.Term && it.term.id == termId }
            if (index >= 0) state.scrollToItem(index + 1)
        }
    }
    val present = groups.map { it.first }.toSet()
    val alphabet = ('A'..'Z').toList() + if ('#' in present) listOf('#') else emptyList()
    LazyColumn(state = state, modifier = Modifier.fillMaxSize(), contentPadding = androidx.compose.foundation.layout.PaddingValues(24.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        item {
            Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
                PageTitle(stringResource(R.string.glossary_title))
                OutlinedTextField(
                    query, { query = it }, Modifier.fillMaxWidth(), singleLine = true, shape = RoundedCornerShape(0.dp),
                    label = { Text(stringResource(R.string.glossary_search_label), style = MaterialTheme.typography.labelSmall) },
                    placeholder = { Text(stringResource(R.string.glossary_search_hint)) },
                )
                FlowRow(horizontalArrangement = Arrangement.spacedBy(0.dp)) {
                    val index = stringResource(R.string.glossary_index)
                    alphabet.forEach { letter ->
                        val enabled = letter in present
                        Text(
                            letter.toString(),
                            Modifier.widthIn(min = MinTarget).heightIn(min = MinTarget)
                                .let { if (enabled) it.clickable(role = Role.Button) { scope.launch { state.scrollToItem(rows.indexOfFirst { r -> r is GRow.Letter && r.letter == letter } + 1) } } else it }
                                .semantics { contentDescription = "$index $letter" }.padding(top = 12.dp),
                            style = MaterialTheme.typography.labelLarge,
                            color = if (enabled) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.outlineVariant,
                        )
                    }
                }
                if (rows.isEmpty()) Text(stringResource(R.string.nothing_found), style = MaterialTheme.typography.bodyMedium)
            }
        }
        items(rows, key = { if (it is GRow.Letter) "l-${it.letter}" else "t-${(it as GRow.Term).term.id}" }) { row ->
            when (row) {
                is GRow.Letter -> Column(Modifier.padding(top = 16.dp)) { Rule(); Text(row.letter.toString(), style = MaterialTheme.typography.titleLarge) }
                is GRow.Term -> TermItem(repo, row.term, row.term.id in expanded) {
                    expanded = if (row.term.id in expanded) expanded - row.term.id else expanded + row.term.id
                }
            }
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun TermItem(repo: AppRepository, term: GlossaryTerm, open: Boolean, onToggle: () -> Unit) {
    val expandedText = stringResource(R.string.term_expanded)
    val collapsedText = stringResource(R.string.term_collapsed)
    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(
            Modifier.fillMaxWidth().heightIn(min = MinTarget).clickable(role = Role.Button, onClick = onToggle)
                .semantics { stateDescription = if (open) expandedText else collapsedText },
            horizontalArrangement = Arrangement.SpaceBetween,
        ) {
            Text(term.term, Modifier.weight(1f), style = MaterialTheme.typography.titleMedium)
            Text(if (open) "▴" else "▾", style = MaterialTheme.typography.titleMedium)
        }
        if (open) {
            NatureBadge(term.editorial.nature)
            MarkdownBody(term.definitionMarkdown)
            EditorialBlock(term.editorial)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                FavoriteToggle(repo, FavoriteKind.Glossary, term.id)
                ReportButton(repo, ReportKind.Glossary, term.id)
            }
        } else {
            Text(firstSentence(term.definitionMarkdown), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}
