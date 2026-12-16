package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.Column
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.res.stringResource
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caminhosdafe.app.R
import com.caminhosdafe.app.ui.ActionLink
import com.caminhosdafe.app.ui.ListRow
import com.caminhosdafe.app.ui.LocalOpen
import com.caminhosdafe.app.ui.Page
import com.caminhosdafe.app.ui.PageTitle
import com.caminhosdafe.app.ui.Rule
import com.caminhosdafe.app.ui.SignInInvite
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.SessionState
import com.caminhosdafe.domain.Favorite
import com.caminhosdafe.domain.FavoriteKind
import com.caminhosdafe.domain.path
import kotlinx.coroutines.launch

@Composable
fun FavoritesScreen(repo: AppRepository) {
    val session by repo.session.collectAsStateWithLifecycle()
    Page {
        PageTitle(stringResource(R.string.favorites_title))
        if (session !is SessionState.SignedIn) SignInInvite(stringResource(R.string.favorites_invite))
        else {
            // A lista é recarregada sozinha quando um favorito é criado ou removido em qualquer tela.
            val vm = rememberLoad("favorites", repo) { repo.favorites() }
            Loaded(vm, stringResource(R.string.favorites_loading)) { favorites ->
                if (favorites.isEmpty()) Text(stringResource(R.string.favorites_empty), style = MaterialTheme.typography.bodyMedium)
                FavoriteKind.entries.forEach { kind ->
                    val group = favorites.filter { it.kind == kind }
                    if (group.isNotEmpty()) Column {
                        Text(kind.label.uppercase(), style = MaterialTheme.typography.labelSmall)
                        Rule()
                        group.forEach { FavoriteRow(repo, it) }
                    }
                }
            }
        }
    }
}

@Composable
private fun FavoriteRow(repo: AppRepository, fav: Favorite) {
    val open = LocalOpen.current
    val scope = rememberCoroutineScope()
    val path = fav.path()
    val title = fav.title ?: fav.id
    ListRow(
        title,
        status = when {
            !fav.available -> stringResource(R.string.favorite_unavailable)
            path == null -> stringResource(R.string.lesson_outside_catalog)
            else -> null
        },
        onClick = path?.let { { open(it) } },
    )
    ActionLink("✕ " + stringResource(R.string.favorite_remove, title), { scope.launch { repo.removeFavorite(fav.kind, fav.id) } })
    Rule(thick = false)
}
