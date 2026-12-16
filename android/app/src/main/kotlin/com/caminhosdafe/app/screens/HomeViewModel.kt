package com.caminhosdafe.app.screens

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.Outcome
import com.caminhosdafe.data.SessionState
import com.caminhosdafe.domain.Catalog
import com.caminhosdafe.domain.FailureKind
import com.caminhosdafe.domain.Progress
import com.caminhosdafe.domain.failureKindOf
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch

sealed interface HomeState {
    data object Loading : HomeState
    data class Error(val kind: FailureKind) : HomeState
    data class Ready(val catalog: Catalog, val progress: Progress, val signedIn: Boolean, val favorites: Int?) : HomeState
}

/** Mesmas chamadas da web (catálogo, progresso, favoritos); recarrega quando a sessão entra ou sai. */
class HomeViewModel(private val repo: AppRepository, private val withFavorites: Boolean = true) : ViewModel() {
    private val _state = MutableStateFlow<HomeState>(HomeState.Loading)
    val state: StateFlow<HomeState> = _state
    private var job: Job? = null
    private var signedIn = false

    init {
        viewModelScope.launch {
            repo.session.map { it is SessionState.SignedIn }.distinctUntilChanged().collect { signedIn = it; load() }
        }
        // Progresso ou favoritos mudaram (lição concluída, quiz, favorito): recarrega sem piscar o esqueleto.
        viewModelScope.launch { repo.revision.drop(1).collect { load(silent = true) } }
    }

    fun retry() = load()

    private fun load(silent: Boolean = false) {
        job?.cancel()
        if (!silent || _state.value !is HomeState.Ready) _state.value = HomeState.Loading
        val withProgress = signedIn
        job = viewModelScope.launch {
            val catalog = when (val c = repo.catalog()) {
                is Outcome.Ok -> c.value
                is Outcome.Failed -> return@launch fail(c.status, silent)
            }
            val progress = if (!withProgress) Progress.Anonymous else when (val p = repo.progress()) {
                is Outcome.Ok -> p.value
                is Outcome.Failed -> return@launch fail(p.status, silent)
            }
            // A contagem de favoritos é um extra: se falhar, só some do rodapé.
            val favorites = if (withProgress && withFavorites) (repo.favoriteCount() as? Outcome.Ok)?.value else null
            _state.value = HomeState.Ready(catalog, progress, withProgress, favorites)
        }
    }

    private fun fail(status: Int?, silent: Boolean = false) {
        if (silent && _state.value is HomeState.Ready) return
        _state.value = HomeState.Error(failureKindOf(status))
    }
}
