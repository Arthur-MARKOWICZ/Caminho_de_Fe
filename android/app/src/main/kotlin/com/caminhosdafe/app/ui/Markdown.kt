package com.caminhosdafe.app.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.background
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.withLink
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import com.caminhosdafe.app.theme.LocalExtraColors
import com.caminhosdafe.domain.MdBlock
import com.caminhosdafe.domain.Span
import com.caminhosdafe.domain.parseMarkdown

/** Texto Markdown do conteúdo desenhado em Compose: sem HTML, sem imagens; links vão por [LocalOpen]. */
@Composable
fun MarkdownBody(markdown: String, modifier: Modifier = Modifier, article: Boolean = false, omitTitle: String? = null, keepLineBreaks: Boolean = false) {
    val blocks = remember(markdown, article, omitTitle, keepLineBreaks) { parseMarkdown(markdown, article, omitTitle, keepLineBreaks) }
    Blocks(blocks, modifier)
}

@Composable
private fun Blocks(blocks: List<MdBlock>, modifier: Modifier = Modifier) {
    Column(modifier, verticalArrangement = Arrangement.spacedBy(16.dp)) {
        blocks.forEach { Block(it) }
    }
}

@Composable
private fun Block(block: MdBlock) {
    val body = LocalExtraColors.current.body
    when (block) {
        is MdBlock.Heading -> Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            block.number?.let {
                Text(it.toString().padStart(2, '0'), style = MaterialTheme.typography.titleMedium, color = MaterialTheme.colorScheme.primary)
            }
            Text(
                spans(block.spans),
                style = if (block.level <= 2) MaterialTheme.typography.titleMedium else MaterialTheme.typography.labelLarge.copy(fontWeight = FontWeight.Bold),
            )
        }
        is MdBlock.Paragraph -> Text(
            spans(block.spans),
            style = if (block.lead) MaterialTheme.typography.bodyLarge else MaterialTheme.typography.bodyMedium,
            color = body,
        )
        is MdBlock.Items -> Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            block.items.forEachIndexed { i, item ->
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(if (block.ordered) "${i + 1}." else "•", style = MaterialTheme.typography.bodyMedium, color = body)
                    Blocks(item, Modifier.weight(1f))
                }
            }
        }
        is MdBlock.Quote -> Row(Modifier.fillMaxWidth()) {
            Column(Modifier.width(4.dp).height(24.dp).background(MaterialTheme.colorScheme.outline)) {}
            Blocks(block.blocks, Modifier.padding(start = 12.dp))
        }
        is MdBlock.Summary -> Column(
            Modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surfaceContainer).padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Text(spans(block.title).text.uppercase(), style = MaterialTheme.typography.labelSmall)
            Blocks(block.blocks)
        }
        MdBlock.Rule -> Rule(thick = false)
    }
}

@Composable
private fun spans(spans: List<Span>): AnnotatedString {
    val open = LocalOpen.current
    val linkColor = MaterialTheme.colorScheme.primary
    return buildAnnotatedString {
        for (s in spans) {
            val style = SpanStyle(
                fontWeight = if (s.bold) FontWeight.Bold else null,
                fontStyle = if (s.italic) FontStyle.Italic else null,
                fontFamily = if (s.code) FontFamily.Monospace else null,
            )
            if (s.href != null) {
                val href = s.href!!
                withLink(LinkAnnotation.Clickable("link", TextLinkStyles(SpanStyle(color = linkColor, textDecoration = TextDecoration.Underline))) { open(href) }) {
                    withStyle(style) { append(s.text) }
                }
            } else withStyle(style) { append(s.text) }
        }
    }
}
