package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.caminhosdafe.app.R
import com.caminhosdafe.app.ui.ActionLink
import com.caminhosdafe.app.ui.Crumbs
import com.caminhosdafe.app.ui.EditorialBlock
import com.caminhosdafe.app.ui.FilterTag
import com.caminhosdafe.app.ui.ListRow
import com.caminhosdafe.app.ui.LocalOpen
import com.caminhosdafe.app.ui.MarkdownBody
import com.caminhosdafe.app.ui.NatureBadge
import com.caminhosdafe.app.ui.NotFoundBody
import com.caminhosdafe.app.ui.Page
import com.caminhosdafe.app.ui.PageTitle
import com.caminhosdafe.app.ui.RelatedBlock
import com.caminhosdafe.app.ui.Rule
import com.caminhosdafe.app.ui.Tag
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.Outcome
import com.caminhosdafe.domain.Crumb
import com.caminhosdafe.domain.FavoriteKind
import com.caminhosdafe.domain.ReportKind
import com.caminhosdafe.domain.matchesQuery

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun LibraryScreen(repo: AppRepository) {
    val open = LocalOpen.current
    val vm = rememberLoad("library") { repo.library() }
    var query by rememberSaveable { mutableStateOf("") }
    var requested by rememberSaveable { mutableStateOf("") }
    Page {
        PageTitle(stringResource(R.string.library_title))
        Column {
            Rule()
            ListRow(stringResource(R.string.glossary_title), onClick = { open("/glossario") })
            Rule(thick = false)
            ListRow(stringResource(R.string.timeline_title), onClick = { open("/linha-do-tempo") })
            Rule(thick = false)
            ListRow(stringResource(R.string.prayers_title), onClick = { open("/oracoes") })
            Rule(thick = false)
            ListRow(stringResource(R.string.saints_title), onClick = { open("/santos") })
            Rule(thick = false)
            ListRow(stringResource(R.string.sins_title), onClick = { open("/pecados-capitais") })
            Rule(thick = false)
            ListRow(stringResource(R.string.devotions_title), onClick = { open("/devocoes") })
            Rule(thick = false)
            ListRow(stringResource(R.string.virtues_title), onClick = { open("/virtudes") })
            Rule(thick = false)
        }
        Loaded(vm, stringResource(R.string.library_loading)) { library ->
            val category = if (library.categories.any { it.id == requested }) requested else ""
            val titles = library.categories.associate { it.id to it.title }
            OutlinedTextField(
                query, { query = it }, Modifier.fillMaxWidth(), singleLine = true, shape = RoundedCornerShape(0.dp),
                label = { Text(stringResource(R.string.library_search_label), style = MaterialTheme.typography.labelSmall) },
                placeholder = { Text(stringResource(R.string.library_search_hint)) },
            )
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                FilterTag(stringResource(R.string.library_all), category == "") { requested = "" }
                library.categories.forEach { c -> FilterTag(c.title, category == c.id) { requested = c.id } }
            }
            val entries = library.entries.filter { (category == "" || it.categoryId == category) && matchesQuery(query, it.title, it.summary) }
            if (entries.isEmpty()) Text(stringResource(R.string.nothing_found), style = MaterialTheme.typography.bodyMedium)
            else Column {
                Rule()
                entries.forEach { e ->
                    ListRow(
                        e.title, description = e.summary,
                        status = (if (category == "") (titles[e.categoryId] ?: e.categoryId) + " · " else "") + e.nature.label,
                        onClick = { open("/biblioteca/${java.net.URLEncoder.encode(e.id, "UTF-8")}") },
                    )
                    Rule(thick = false)
                }
            }
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun LibraryEntryScreen(repo: AppRepository, entryId: String) {
    val open = LocalOpen.current
    val vm = rememberLoad("entry") { repo.libraryEntry(entryId) }
    val categories by produceState<Map<String, String>>(emptyMap()) { (repo.library() as? Outcome.Ok)?.let { r -> value = r.value.categories.associate { it.id to it.title } } }
    Page {
        Crumbs(listOf(Crumb(stringResource(R.string.library_title), "/biblioteca"), Crumb(stringResource(R.string.entry_crumb), "")))
        Loaded(vm, stringResource(R.string.entry_loading), notFound = {
            NotFoundBody(stringResource(R.string.entry_not_found), stringResource(R.string.back_to_library), "/biblioteca")
        }) { entry ->
            FlowRow(horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                ReportButton(repo, ReportKind.Library, entry.id)
                FavoriteToggle(repo, FavoriteKind.Library, entry.id)
            }
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                NatureBadge(entry.editorial.nature)
                Tag(categories[entry.categoryId] ?: entry.categoryId)
            }
            Text(entry.title, style = MaterialTheme.typography.titleLarge)
            MarkdownBody(entry.bodyMarkdown, article = true, omitTitle = entry.title)
            EditorialBlock(entry.editorial)
            RelatedBlock(entry.related)
            ActionLink("← " + stringResource(R.string.back_to_library), { open("/biblioteca") })
        }
    }
}
