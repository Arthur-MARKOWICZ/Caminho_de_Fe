package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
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
import com.caminhosdafe.domain.matchesQuery

/** Santos: lista alfabética (a ordem vem da API) com filtro pelo nome, sem acento nem maiúscula. */
@Composable
fun SaintsScreen(repo: AppRepository) {
    val open = LocalOpen.current
    val vm = rememberLoad("saints") { repo.saints() }
    var query by rememberSaveable { mutableStateOf("") }
    Page {
        PageTitle(stringResource(R.string.saints_title))
        Loaded(vm, stringResource(R.string.saints_loading)) { saints ->
            if (saints.isEmpty()) {
                Text(stringResource(R.string.saints_empty), style = MaterialTheme.typography.bodyMedium)
                return@Loaded
            }
            OutlinedTextField(
                query, { query = it }, Modifier.fillMaxWidth(), singleLine = true, shape = RoundedCornerShape(0.dp),
                label = { Text(stringResource(R.string.saints_search_label), style = MaterialTheme.typography.labelSmall) },
                placeholder = { Text(stringResource(R.string.saints_search_hint)) },
            )
            val shown = saints.filter { matchesQuery(query, it.title) }
            if (shown.isEmpty()) Text(stringResource(R.string.saints_none_found), style = MaterialTheme.typography.bodyMedium)
            else Column {
                Rule()
                shown.forEach { s ->
                    ListRow(s.title, description = s.summary, status = s.nature.label, onClick = { open("/santos/${java.net.URLEncoder.encode(s.id, "UTF-8")}") })
                    Rule(thick = false)
                }
            }
        }
    }
}

/**
 * Santo: época, patronato, vida, "Segundo a tradição" à parte, obras e oração só descritas (nunca o texto),
 * cada parte só quando existe. Sem reporte nem favorito (o contrato não os tem para santo).
 */
@Composable
fun SaintScreen(repo: AppRepository, saintId: String) {
    val open = LocalOpen.current
    val vm = rememberLoad("saint") { repo.saint(saintId) }
    Page {
        Crumbs(listOf(Crumb(stringResource(R.string.saints_title), "/santos"), Crumb(stringResource(R.string.saint_crumb), "")))
        Loaded(vm, stringResource(R.string.saint_loading), notFound = {
            NotFoundBody(stringResource(R.string.saint_not_found), stringResource(R.string.back_to_saints), "/santos")
        }) { saint ->
            NatureBadge(saint.editorial.nature)
            Text(saint.title, style = MaterialTheme.typography.titleLarge)
            if (!saint.epoch.isNullOrBlank()) Text(saint.epoch!!, style = MaterialTheme.typography.labelSmall)
            Text(saint.knownFor, style = MaterialTheme.typography.titleMedium)
            if (saint.patronage.isNotEmpty()) Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(stringResource(R.string.saint_patronage).uppercase(), style = MaterialTheme.typography.labelSmall)
                Text(saint.patronage.joinToString(" · "), style = MaterialTheme.typography.bodyMedium)
            }
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Rule()
                Text(stringResource(R.string.saint_life).uppercase(), style = MaterialTheme.typography.labelSmall)
                MarkdownBody(saint.bodyMarkdown, article = true, omitTitle = saint.title)
            }
            if (!saint.tradition.isNullOrBlank()) Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Rule()
                Text(stringResource(R.string.saint_tradition).uppercase(), style = MaterialTheme.typography.labelSmall)
                MarkdownBody(saint.tradition!!)
            }
            if (saint.works.isNotEmpty()) Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Rule()
                Text(stringResource(R.string.saint_works).uppercase(), style = MaterialTheme.typography.labelSmall)
                saint.works.forEach { w ->
                    Text(w.title, style = MaterialTheme.typography.titleMedium)
                    Text(w.about, style = MaterialTheme.typography.bodyMedium)
                }
            }
            saint.prayer?.let { p ->
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Rule()
                    Text(stringResource(R.string.saint_prayer).uppercase(), style = MaterialTheme.typography.labelSmall)
                    Text(p.name, style = MaterialTheme.typography.titleMedium)
                    Text(p.about, style = MaterialTheme.typography.bodyMedium)
                }
            }
            EditorialBlock(saint.editorial)
            RelatedBlock(saint.related)
            ActionLink("← " + stringResource(R.string.back_to_saints), { open("/santos") })
        }
    }
}
