package com.caminhosdafe.app.ui

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.caminhosdafe.app.R
import com.caminhosdafe.app.theme.MinTarget
import com.caminhosdafe.domain.Crumb
import com.caminhosdafe.domain.Editorial
import com.caminhosdafe.domain.Nature
import com.caminhosdafe.domain.RelatedItem
import com.caminhosdafe.domain.formatEditorialDate
import com.caminhosdafe.domain.groupedReferences

/** Abre um caminho do site (tela nativa) ou um link https (navegador); montado em CaminhosApp. */
val LocalOpen = compositionLocalOf<(String) -> Unit> { {} }

/** Página de leitura: rolagem vertical com a margem e o ritmo do app. */
@Composable
fun Page(modifier: Modifier = Modifier, content: @Composable () -> Unit) {
    Column(modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(24.dp), verticalArrangement = Arrangement.spacedBy(24.dp)) { content() }
}

@Composable
fun PageTitle(text: String) = Text(text, Modifier.semantics { heading() }, style = MaterialTheme.typography.headlineLarge)

/** Migalhas: cada nível leva à sua tela e o último é a página atual. */
@OptIn(ExperimentalLayoutApi::class)
@Composable
fun Crumbs(items: List<Crumb>) {
    val open = LocalOpen.current
    FlowRow(verticalArrangement = Arrangement.Center, itemVerticalAlignment = Alignment.CenterVertically) {
        items.forEachIndexed { i, crumb ->
            if (i < items.lastIndex) {
                Text(
                    crumb.label,
                    Modifier.heightIn(min = MinTarget).clickable(role = Role.Button) { open(crumb.href) }.padding(end = 4.dp).padding(vertical = 14.dp),
                    style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Text("/ ", style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
            } else {
                Text(crumb.label, style = MaterialTheme.typography.labelLarge)
            }
        }
    }
}

@Composable
fun Tag(text: String, modifier: Modifier = Modifier) = Text(
    text, modifier.border(1.5.dp, MaterialTheme.colorScheme.outlineVariant).padding(horizontal = 8.dp, vertical = 3.dp),
    style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant,
)

/** Natureza dita pelo glifo e pelo texto, nunca só por cor. */
@Composable
fun NatureBadge(nature: Nature) = Text(
    "${nature.glyph} ${nature.label}",
    Modifier.border(1.5.dp, MaterialTheme.colorScheme.outline).padding(horizontal = 8.dp, vertical = 3.dp),
    style = MaterialTheme.typography.labelSmall,
)

/** Fontes agrupadas por tipo e dados de revisão; some quando não há nada a mostrar. */
@Composable
fun EditorialBlock(editorial: Editorial) {
    val open = LocalOpen.current
    val facts = listOfNotNull(
        editorial.publishedOn?.let { stringResource(R.string.editorial_published) to formatEditorialDate(it) },
        editorial.lastReviewedOn?.let { stringResource(R.string.editorial_reviewed) to formatEditorialDate(it) },
        editorial.editor?.let { stringResource(R.string.editorial_editor) to it },
    )
    if (editorial.references.isEmpty() && facts.isEmpty()) return
    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Rule()
        if (editorial.references.isNotEmpty()) {
            Text(stringResource(R.string.editorial_sources), Modifier.semantics { heading() }, style = MaterialTheme.typography.titleMedium)
            editorial.groupedReferences().forEach { (kind, refs) ->
                Text(kind.label.uppercase(), style = MaterialTheme.typography.labelSmall)
                refs.forEach { ref ->
                    if (ref.url != null) {
                        Text(
                            "${ref.citation} ↗",
                            Modifier.heightIn(min = MinTarget).clickable(role = Role.Button) { open(ref.url!!) }.padding(vertical = 12.dp),
                            style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary,
                        )
                    } else Text(ref.citation, style = MaterialTheme.typography.labelLarge)
                }
            }
        }
        facts.forEach { (label, value) ->
            Text("$label: $value", style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}

/** "Para aprofundar": cada item abre a tela nativa dele; ausente quando não há itens. */
@Composable
fun RelatedBlock(items: List<RelatedItem>) {
    if (items.isEmpty()) return
    val open = LocalOpen.current
    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Rule()
        Text(stringResource(R.string.related_title).uppercase(), Modifier.semantics { heading() }.padding(top = 8.dp), style = MaterialTheme.typography.labelSmall)
        items.forEach { item ->
            Column(
                Modifier.fillMaxWidth().heightIn(min = MinTarget).clickable(role = Role.Button) { open(item.path) }
                    .semantics(mergeDescendants = true) { contentDescription = "${item.kind.label}: ${item.title}" }.padding(vertical = 8.dp),
            ) {
                Text(item.kind.label.uppercase(), style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Text(item.title, style = MaterialTheme.typography.titleMedium)
            }
        }
    }
}

/** Tela "não encontrada" com um caminho de volta (Início ou a lista de origem). */
@Composable
fun NotFound(title: String, backLabel: String = stringResource(R.string.back_home), backPath: String = "/") =
    Page { NotFoundBody(title, backLabel, backPath) }

/** O mesmo sem rolagem própria, para quem já está dentro de uma página. */
@Composable
fun NotFoundBody(title: String, backLabel: String = stringResource(R.string.back_home), backPath: String = "/") {
    val open = LocalOpen.current
    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Rule()
        Text(title, Modifier.semantics { heading() }, style = MaterialTheme.typography.titleLarge)
        ActionLink(backLabel, { open(backPath) })
    }
}

/** Linha de lista com alvo de 48dp: título, apoio, status (texto, nunca só cor) e destaque à direita. */
@Composable
fun ListRow(
    title: String,
    modifier: Modifier = Modifier,
    description: String? = null,
    status: String? = null,
    aside: String? = null,
    onClick: (() -> Unit)? = null,
    below: @Composable () -> Unit = {},
) {
    val a11y = listOfNotNull(title, description, status, aside).joinToString(", ")
    Column(
        modifier.fillMaxWidth().heightIn(min = MinTarget)
            .let { if (onClick != null) it.clickable(role = Role.Button, onClick = onClick) else it }
            .semantics(mergeDescendants = true) { contentDescription = a11y }
            .padding(vertical = 12.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.Top) {
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(title, style = MaterialTheme.typography.titleMedium)
                if (description != null) Text(description, style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
                if (status != null) Text(status, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.primary)
            }
            if (aside != null) Text(aside, style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        below()
    }
}

/** Convite para entrar no lugar do que só existe com conta. */
@Composable
fun SignInInvite(text: String = stringResource(R.string.invite_default)) {
    val open = LocalOpen.current
    Column(Modifier.fillMaxWidth()) {
        Rule()
        Text(text, Modifier.padding(top = 12.dp), style = MaterialTheme.typography.bodyMedium)
        Row {
            ActionLink(stringResource(R.string.sign_in), { open("/entrar") })
            ActionLink(stringResource(R.string.sign_up), { open("/criar-conta") })
        }
    }
}

/** Botão de filtro em dois estados: pressionado é cheio de tinta, para o estado ler pela forma. */
@Composable
fun FilterTag(text: String, pressed: Boolean, onClick: () -> Unit) {
    val ink = MaterialTheme.colorScheme.onBackground
    Text(
        text,
        Modifier.heightIn(min = MinTarget).clickable(role = Role.Button, onClick = onClick)
            .semantics { selected = pressed }
            .border(BorderStroke(1.5.dp, ink))
            .let { if (pressed) it.background(ink) else it }
            .padding(horizontal = 12.dp, vertical = 13.dp),
        style = MaterialTheme.typography.labelSmall,
        color = if (pressed) MaterialTheme.colorScheme.background else ink,
    )
}

@Composable
// pt-BR não tem categoria "zero": 0 cairia em "one" ("0 lição"); forçar "other" dá "0 lições".
fun countText(plural: Int, count: Int) = pluralStringResource(plural, if (count == 0) 2 else count, count)

/** "Privacidade": abre a página do site no navegador, sem tela própria no app. */
@Composable
fun PrivacyLink() {
    val open = LocalOpen.current
    ActionLink(stringResource(R.string.privacy), { open("/privacidade") })
}
