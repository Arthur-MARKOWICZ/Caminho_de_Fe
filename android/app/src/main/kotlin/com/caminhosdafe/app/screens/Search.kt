package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import com.caminhosdafe.app.ui.countText
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.compose.viewModel
import com.caminhosdafe.app.R
import com.caminhosdafe.app.ui.ErrorState
import com.caminhosdafe.app.ui.ListRow
import com.caminhosdafe.app.ui.LoadingSkeleton
import com.caminhosdafe.app.ui.LocalOpen
import com.caminhosdafe.app.ui.Page
import com.caminhosdafe.app.ui.PageTitle
import com.caminhosdafe.app.ui.Rule
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.Outcome
import com.caminhosdafe.domain.FailureKind
import com.caminhosdafe.domain.SearchResults
import com.caminhosdafe.domain.failureKindOf
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch

private const val MIN_QUERY = 2

sealed interface SearchUi {
    data object Hint : SearchUi
    data object Loading : SearchUi
    data class Error(val kind: FailureKind) : SearchUi
    data class Done(val query: String, val results: SearchResults) : SearchUi
}

/** Busca com 300 ms de espera e mínimo de 2 caracteres; resultados ficam ao voltar de um item (o ViewModel vive na pilha da aba). */
@OptIn(FlowPreview::class)
class SearchViewModel(private val repo: AppRepository) : ViewModel() {
    val query = MutableStateFlow("")
    private val _ui = MutableStateFlow<SearchUi>(SearchUi.Hint)
    val ui: StateFlow<SearchUi> = _ui

    init {
        // Dispatchers.Default: a espera não depende do relógio da tela.
        viewModelScope.launch(Dispatchers.Default) {
            query.debounce(300).distinctUntilChanged().collectLatest { run(it.trim()) }
        }
    }

    fun set(text: String) { query.value = text }

    fun retry() { viewModelScope.launch(Dispatchers.Default) { run(query.value.trim()) } }

    private suspend fun run(q: String) {
        if (q.codePointCount(0, q.length) < MIN_QUERY) { _ui.value = SearchUi.Hint; return }
        _ui.value = SearchUi.Loading
        _ui.value = when (val r = repo.search(q)) {
            is Outcome.Ok -> SearchUi.Done(q, r.value)
            is Outcome.Failed -> SearchUi.Error(failureKindOf(r.status))
        }
    }
}

@Composable
fun SearchScreen(repo: AppRepository) {
    val vm = viewModel { SearchViewModel(repo) }
    val query by vm.query.collectAsStateWithLifecycle()
    val ui by vm.ui.collectAsStateWithLifecycle()
    val open = LocalOpen.current
    Page {
        PageTitle(stringResource(R.string.search_title))
        OutlinedTextField(
            query, vm::set, Modifier.fillMaxWidth(), singleLine = true, shape = RoundedCornerShape(0.dp),
            label = { Text(stringResource(R.string.search_label), style = MaterialTheme.typography.labelSmall) },
            keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
        )
        when (val s = ui) {
            SearchUi.Hint -> Text(stringResource(R.string.search_hint, MIN_QUERY), style = MaterialTheme.typography.bodyMedium)
            SearchUi.Loading -> LoadingSkeleton(stringResource(R.string.search_loading))
            is SearchUi.Error -> ErrorState(s.kind, vm::retry)
            is SearchUi.Done -> if (s.results.results.isEmpty()) {
                Text(stringResource(R.string.search_none, s.query), style = MaterialTheme.typography.bodyMedium)
            } else Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                val total = s.results.total
                val shown = s.results.results.size
                Text(
                    if (total > shown) stringResource(R.string.search_truncated, total, shown) else countText(R.plurals.search_total, total),
                    style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Rule()
                s.results.results.forEach { r ->
                    ListRow(r.title, description = r.snippet, status = r.kind.label, onClick = { open(r.path) })
                    Rule(thick = false)
                }
            }
        }
    }
}
