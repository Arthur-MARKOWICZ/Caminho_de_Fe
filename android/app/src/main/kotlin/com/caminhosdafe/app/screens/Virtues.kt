package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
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
import com.caminhosdafe.domain.VirtueGroup

/** Virtudes: cardeais e teologais à parte, na ordem da API. */
@Composable
fun VirtuesScreen(repo: AppRepository) {
    val open = LocalOpen.current
    val vm = rememberLoad("virtues") { repo.virtues() }
    Page {
        PageTitle(stringResource(R.string.virtues_title))
        Loaded(vm, stringResource(R.string.virtues_loading)) { virtues ->
            if (virtues.isEmpty()) Text(stringResource(R.string.virtues_empty), style = MaterialTheme.typography.bodyMedium)
            listOf(VirtueGroup.Cardinal to R.string.virtues_cardinal, VirtueGroup.Theological to R.string.virtues_theological).forEach { (group, label) ->
                val items = virtues.filter { it.group == group }
                if (items.isNotEmpty()) Column {
                    Label(stringResource(label))
                    Rule()
                    items.forEach { v ->
                        ListRow(v.title, description = v.summary, status = v.nature.label, onClick = { open("/virtudes/${java.net.URLEncoder.encode(v.id, "UTF-8")}") })
                        Rule(thick = false)
                    }
                }
            }
        }
    }
}

/** Virtude: o ensino primeiro; as sugestões práticas à parte. Nada é marcado, favoritado ou reportado. */
@Composable
fun VirtueScreen(repo: AppRepository, virtueId: String) {
    val open = LocalOpen.current
    val vm = rememberLoad("virtue") { repo.virtue(virtueId) }
    Page {
        Crumbs(listOf(Crumb(stringResource(R.string.virtues_title), "/virtudes"), Crumb(stringResource(R.string.virtue_crumb), "")))
        Loaded(vm, stringResource(R.string.virtue_loading), notFound = {
            NotFoundBody(stringResource(R.string.virtue_not_found), stringResource(R.string.back_to_virtues), "/virtudes")
        }) { virtue ->
            NatureBadge(virtue.editorial.nature)
            Text(virtue.title, style = MaterialTheme.typography.titleLarge)
            Text(virtue.summary, style = MaterialTheme.typography.titleMedium)
            MarkdownBody(virtue.bodyMarkdown, article = true, omitTitle = virtue.title)
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Rule()
                Label(stringResource(R.string.virtue_practices))
                virtue.practices.forEach { p -> Titled(p.area, p.example) }
                if (virtue.lack != null) {
                    Label(stringResource(R.string.virtue_opposites))
                    Titled(stringResource(R.string.virtue_lack), virtue.lack!!)
                    virtue.excess?.let { Titled(stringResource(R.string.virtue_excess), it) }
                }
                Label(stringResource(R.string.virtue_purpose))
                Text(virtue.purpose, style = MaterialTheme.typography.bodyMedium)
                Label(stringResource(R.string.virtue_examination))
                virtue.examination.forEach { Text("• $it", style = MaterialTheme.typography.bodyMedium) }
            }
            EditorialBlock(virtue.editorial)
            RelatedBlock(virtue.related)
            ActionLink("← " + stringResource(R.string.back_to_virtues), { open("/virtudes") })
        }
    }
}

@Composable
internal fun Label(text: String) = Text(text.uppercase(), Modifier.semantics { heading() }, style = MaterialTheme.typography.labelSmall)

@Composable
private fun Titled(title: String, text: String) = Column {
    Text(title, style = MaterialTheme.typography.titleMedium)
    Text(text, style = MaterialTheme.typography.bodyMedium)
}
