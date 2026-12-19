package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.selection.selectable
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import com.caminhosdafe.app.R
import com.caminhosdafe.app.theme.MinTarget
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
import com.caminhosdafe.app.ui.PrimaryButton
import com.caminhosdafe.app.ui.Rule
import com.caminhosdafe.app.ui.SecondaryButton
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.domain.Crumb
import com.caminhosdafe.domain.Devotion
import com.caminhosdafe.domain.flattenDevotion
import com.caminhosdafe.domain.groupOfWeekday
import com.caminhosdafe.domain.weekdayOf

/** Dia da semana de hoje (0 domingo); os testes o trocam. */
val LocalWeekday = compositionLocalOf { weekdayOf() }

/** Devoções: lista alfabética (a ordem vem da API). */
@Composable
fun DevotionsScreen(repo: AppRepository) {
    val open = LocalOpen.current
    val vm = rememberLoad("devotions") { repo.devotions() }
    Page {
        PageTitle(stringResource(R.string.devotions_title))
        Loaded(vm, stringResource(R.string.devotions_loading)) { devotions ->
            if (devotions.isEmpty()) Text(stringResource(R.string.devotions_empty), style = MaterialTheme.typography.bodyMedium)
            else Column {
                Rule()
                devotions.forEach { d ->
                    ListRow(d.title, description = d.summary, status = d.nature.label, onClick = { open("/devocoes/${java.net.URLEncoder.encode(d.id, "UTF-8")}") })
                    Rule(thick = false)
                }
            }
        }
    }
}

/** Devoção: explicação, guia passo a passo e fontes. Sem favorito, reporte nem XP; nada é guardado. */
@Composable
fun DevotionScreen(repo: AppRepository, devotionId: String) {
    val open = LocalOpen.current
    val vm = rememberLoad("devotion") { repo.devotion(devotionId) }
    Page {
        Crumbs(listOf(Crumb(stringResource(R.string.devotions_title), "/devocoes"), Crumb(stringResource(R.string.devotion_crumb), "")))
        Loaded(vm, stringResource(R.string.devotion_loading), notFound = {
            NotFoundBody(stringResource(R.string.devotion_not_found), stringResource(R.string.back_to_devotions), "/devocoes")
        }) { devotion ->
            NatureBadge(devotion.editorial.nature)
            Text(devotion.title, style = MaterialTheme.typography.titleLarge)
            Text(devotion.summary, style = MaterialTheme.typography.titleMedium)
            MarkdownBody(devotion.bodyMarkdown, omitTitle = devotion.title)
            DevotionGuide(devotion)
            EditorialBlock(devotion.editorial)
            ActionLink("← " + stringResource(R.string.back_to_devotions), { open("/devocoes") })
        }
    }
}

/** O guia: uma posição por vez; trocar de grupo recomeça pela abertura. A posição só vive na tela. */
@Composable
private fun DevotionGuide(devotion: Devotion) {
    val open = LocalOpen.current
    val today = LocalWeekday.current
    val todays = groupOfWeekday(devotion.groups, today)
    var groupId by remember { mutableStateOf((todays ?: devotion.groups.firstOrNull())?.id) }
    var index by remember { mutableIntStateOf(0) }
    val group = devotion.groups.firstOrNull { it.id == groupId }
    val positions = remember(devotion, group) { flattenDevotion(devotion, group) }
    val position = positions.getOrNull(index) ?: return
    val last = index == positions.lastIndex

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Rule()
        Text(stringResource(R.string.devotion_guide).uppercase(), style = MaterialTheme.typography.labelSmall)
        if (devotion.groups.isNotEmpty()) Column {
            Text(stringResource(R.string.devotion_groups).uppercase(), style = MaterialTheme.typography.labelSmall)
            devotion.groups.forEach { g ->
                Row(
                    Modifier.fillMaxWidth().heightIn(min = MinTarget)
                        .selectable(g.id == groupId, role = Role.RadioButton, onClick = { groupId = g.id; index = 0 }),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    RadioButton(g.id == groupId, onClick = null)
                    Text(
                        g.name + if (g.id == todays?.id) " " + stringResource(R.string.devotion_today) else "",
                        Modifier.padding(start = 8.dp), style = MaterialTheme.typography.bodyMedium,
                    )
                }
            }
        }
        // A região viva anuncia a posição e o passo a cada mudança.
        Column(Modifier.semantics { liveRegion = LiveRegionMode.Polite }, verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(position.label, style = MaterialTheme.typography.labelSmall)
            Text(stringResource(R.string.devotion_step_of, index + 1, positions.size), style = MaterialTheme.typography.labelSmall)
            position.mystery?.let { m ->
                Text(m.title, style = MaterialTheme.typography.titleMedium)
                Text(m.reference, style = MaterialTheme.typography.labelSmall)
            }
            val prayer = position.step.prayer
            if (prayer != null) {
                Text(prayer.title, style = MaterialTheme.typography.titleMedium)
                MarkdownBody(prayer.bodyMarkdown, keepLineBreaks = true)
            } else Text(position.step.instruction.orEmpty(), style = MaterialTheme.typography.titleMedium)
        }
        position.step.prayer?.let { p ->
            ActionLink(stringResource(R.string.devotion_open_prayer), { open("/oracoes/${java.net.URLEncoder.encode(p.id, "UTF-8")}") })
        }
        SecondaryButton(stringResource(R.string.devotion_previous), { index-- }, enabled = index > 0)
        PrimaryButton(stringResource(R.string.devotion_next), { index++ }, enabled = !last)
        if (last) SecondaryButton(stringResource(R.string.devotion_restart), { index = 0 })
    }
}
