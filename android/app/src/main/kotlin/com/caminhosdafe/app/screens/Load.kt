package com.caminhosdafe.app.screens

import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.res.stringResource
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import androidx.lifecycle.viewmodel.compose.viewModel
import com.caminhosdafe.app.R
import com.caminhosdafe.app.ui.ErrorState
import com.caminhosdafe.app.ui.LoadingSkeleton
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.Outcome
import com.caminhosdafe.domain.FailureKind
import com.caminhosdafe.domain.failureKindOf
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.launch

sealed interface Load<out T> {
    data object Loading : Load<Nothing>
    data class Error(val kind: FailureKind, val status: Int?) : Load<Nothing>
    data class Ready<T>(val value: T) : Load<T>
}

/**
 * Carrega uma vez e de novo em "Tentar de novo". Com [reloadOnChanges] recarrega, sem piscar o esqueleto,
 * quando o repositório avisa que progresso ou favoritos mudaram.
 */
class LoadViewModel<T>(repo: AppRepository?, private val fetch: suspend () -> Outcome<T>) : ViewModel() {
    private val _state = MutableStateFlow<Load<T>>(Load.Loading)
    val state: StateFlow<Load<T>> = _state
    private var job: Job? = null

    init {
        load(silent = false)
        if (repo != null) viewModelScope.launch { repo.revision.drop(1).collect { load(silent = true) } }
    }

    fun retry() = load(silent = false)

    private fun load(silent: Boolean) {
        job?.cancel()
        if (!silent || _state.value !is Load.Ready) _state.value = Load.Loading
        job = viewModelScope.launch {
            when (val r = fetch()) {
                is Outcome.Ok -> _state.value = Load.Ready(r.value)
                is Outcome.Failed -> if (!silent || _state.value !is Load.Ready) _state.value = Load.Error(failureKindOf(r.status), r.status)
            }
        }
    }
}

@Composable
fun <T> rememberLoad(key: String, repo: AppRepository? = null, fetch: suspend () -> Outcome<T>): LoadViewModel<T> =
    viewModel(key = key) { LoadViewModel(repo, fetch) }

/** Esqueleto, erro com "Tentar de novo" ou o conteúdo; 404 vai para [notFound] quando houver. */
@Composable
fun <T> Loaded(vm: LoadViewModel<T>, label: String, notFound: (@Composable () -> Unit)? = null, content: @Composable (T) -> Unit) {
    val state by vm.state.collectAsStateWithLifecycle()
    when (val s = state) {
        Load.Loading -> LoadingSkeleton(label)
        is Load.Error -> if (s.status == 404 && notFound != null) notFound() else ErrorState(s.kind, vm::retry)
        is Load.Ready -> content(s.value)
    }
}
