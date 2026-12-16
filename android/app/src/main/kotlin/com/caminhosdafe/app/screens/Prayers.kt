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

@Composable
fun PrayersScreen(repo: AppRepository) {
    val open = LocalOpen.current
    val vm = rememberLoad("prayers") { repo.prayers() }
    Page {
        PageTitle(stringResource(R.string.prayers_title))
        Loaded(vm, stringResource(R.string.prayers_loading)) { prayers ->
            if (prayers.isEmpty()) Text(stringResource(R.string.prayers_empty), style = MaterialTheme.typography.bodyMedium)
            else Column {
                Rule()
                prayers.forEach { p ->
                    ListRow(p.title, description = p.summary, status = p.nature.label, onClick = { open("/oracoes/${java.net.URLEncoder.encode(p.id, "UTF-8")}") })
                    Rule(thick = false)
                }
            }
        }
    }
}

/** Oração: texto com um verso por linha, "Em latim" e "Origem" só quando existem. Sem reporte nem favorito (o contrato não os tem para oração). */
@Composable
fun PrayerScreen(repo: AppRepository, prayerId: String) {
    val open = LocalOpen.current
    val vm = rememberLoad("prayer") { repo.prayer(prayerId) }
    Page {
        Crumbs(listOf(Crumb(stringResource(R.string.prayers_title), "/oracoes"), Crumb(stringResource(R.string.prayer_crumb), "")))
        Loaded(vm, stringResource(R.string.prayer_loading), notFound = {
            NotFoundBody(stringResource(R.string.prayer_not_found), stringResource(R.string.back_to_prayers), "/oracoes")
        }) { prayer ->
            NatureBadge(prayer.editorial.nature)
            Text(prayer.title, style = MaterialTheme.typography.titleLarge)
            MarkdownBody(prayer.bodyMarkdown, omitTitle = prayer.title, keepLineBreaks = true)
            if (!prayer.latin.isNullOrBlank()) Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Rule()
                Text(stringResource(R.string.prayer_latin).uppercase(), style = MaterialTheme.typography.labelSmall)
                Text(prayer.latin!!, style = MaterialTheme.typography.bodyMedium)
            }
            if (!prayer.origin.isNullOrBlank()) Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Rule()
                Text(stringResource(R.string.prayer_origin).uppercase(), style = MaterialTheme.typography.labelSmall)
                MarkdownBody(prayer.origin!!)
            }
            EditorialBlock(prayer.editorial)
            RelatedBlock(prayer.related)
            ActionLink("← " + stringResource(R.string.back_to_prayers), { open("/oracoes") })
        }
    }
}
