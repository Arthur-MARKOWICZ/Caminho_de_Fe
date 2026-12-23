package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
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
import com.caminhosdafe.app.ui.NotFoundBody
import com.caminhosdafe.app.ui.Page
import com.caminhosdafe.app.ui.PageTitle
import com.caminhosdafe.app.ui.RelatedBlock
import com.caminhosdafe.app.ui.Rule
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.domain.Crumb

/** Pecados capitais: na ordem tradicional, que vem da API. */
@Composable
fun SinsScreen(repo: AppRepository) {
    val open = LocalOpen.current
    val vm = rememberLoad("sins") { repo.sins() }
    Page {
        PageTitle(stringResource(R.string.sins_title))
        Loaded(vm, stringResource(R.string.sins_loading)) { sins ->
            if (sins.isEmpty()) Text(stringResource(R.string.sins_empty), style = MaterialTheme.typography.bodyMedium)
            else Column {
                Rule()
                sins.forEach { s ->
                    ListRow(s.title, description = s.summary, status = s.nature.label, onClick = { open("/pecados-capitais/${java.net.URLEncoder.encode(s.id, "UTF-8")}") })
                    Rule(thick = false)
                }
            }
        }
    }
}

/** Pecado capital: o ensino primeiro; as sugestões práticas à parte. Nada é marcado, favoritado ou reportado. */
@Composable
fun SinScreen(repo: AppRepository, sinId: String) {
    val open = LocalOpen.current
    val vm = rememberLoad("sin") { repo.sin(sinId) }
    Page {
        Crumbs(listOf(Crumb(stringResource(R.string.sins_title), "/pecados-capitais"), Crumb(stringResource(R.string.sin_crumb), "")))
        Loaded(vm, stringResource(R.string.sin_loading), notFound = {
            NotFoundBody(stringResource(R.string.sin_not_found), stringResource(R.string.back_to_sins), "/pecados-capitais")
        }) { sin ->
            NatureBadge(sin.editorial.nature)
            Text(sin.title, style = MaterialTheme.typography.titleLarge)
            Text(sin.summary, style = MaterialTheme.typography.titleMedium)
            MarkdownBody(sin.bodyMarkdown, article = true, omitTitle = sin.title)
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Rule()
                Label(stringResource(R.string.sin_temptation))
                Text(sin.temptation, style = MaterialTheme.typography.bodyMedium)
                Rule()
                Label(stringResource(R.string.sin_virtue))
                Text(sin.virtue.name, style = MaterialTheme.typography.titleMedium)
                Text(sin.virtue.about, style = MaterialTheme.typography.bodyMedium)
                Rule()
                Label(stringResource(R.string.sin_suggestions))
                Text(stringResource(R.string.sin_suggestions_note), style = MaterialTheme.typography.bodyMedium)
                listOf(R.string.sin_daily_life to sin.dailyLife, R.string.sin_steps to sin.steps, R.string.sin_examination to sin.examination).forEach { (label, items) ->
                    Label(stringResource(label))
                    items.forEach { Text("• $it", style = MaterialTheme.typography.bodyMedium) }
                }
            }
            EditorialBlock(sin.editorial)
            RelatedBlock(sin.related)
            ActionLink("← " + stringResource(R.string.back_to_sins), { open("/pecados-capitais") })
        }
    }
}
