package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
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
import com.caminhosdafe.domain.FavoriteKind
import com.caminhosdafe.domain.ReportKind
import com.caminhosdafe.domain.groupByCentury

@Composable
fun TimelineScreen(repo: AppRepository) {
    val open = LocalOpen.current
    val vm = rememberLoad("timeline") { repo.timeline() }
    Page {
        PageTitle(stringResource(R.string.timeline_title))
        Loaded(vm, stringResource(R.string.timeline_loading)) { events ->
            if (events.isEmpty()) Text(stringResource(R.string.timeline_empty), style = MaterialTheme.typography.bodyMedium)
            groupByCentury(events).forEach { (century, group) ->
                Column {
                    Rule()
                    Text(century.label, Modifier.padding(vertical = 8.dp), style = MaterialTheme.typography.titleLarge)
                    group.forEach { e ->
                        ListRow(e.title, description = e.summary, aside = e.dateLabel, onClick = { open("/linha-do-tempo/${java.net.URLEncoder.encode(e.id, "UTF-8")}") })
                        Rule(thick = false)
                    }
                }
            }
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun TimelineEventScreen(repo: AppRepository, eventId: String) {
    val open = LocalOpen.current
    val vm = rememberLoad("event") { repo.timelineEvent(eventId) }
    Page {
        Crumbs(listOf(Crumb(stringResource(R.string.timeline_title), "/linha-do-tempo"), Crumb(stringResource(R.string.event_crumb), "")))
        Loaded(vm, stringResource(R.string.event_loading), notFound = {
            NotFoundBody(stringResource(R.string.event_not_found), stringResource(R.string.back_to_timeline), "/linha-do-tempo")
        }) { event ->
            FlowRow(horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                ReportButton(repo, ReportKind.Timeline, event.id)
                FavoriteToggle(repo, FavoriteKind.Timeline, event.id)
            }
            NatureBadge(event.editorial.nature)
            Text(event.dateLabel, style = MaterialTheme.typography.headlineLarge)
            Text(event.title, style = MaterialTheme.typography.titleLarge)
            MarkdownBody(event.bodyMarkdown, article = true, omitTitle = event.title)
            EditorialBlock(event.editorial)
            RelatedBlock(event.related)
            ActionLink("← " + stringResource(R.string.back_to_timeline), { open("/linha-do-tempo") })
        }
    }
}
