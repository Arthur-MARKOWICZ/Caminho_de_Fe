package com.caminhosdafe.domain

import org.commonmark.node.*
import org.commonmark.parser.Parser

/** Trecho de texto com a mesma formatação; [href] marca um link. */
data class Span(val text: String, val bold: Boolean = false, val italic: Boolean = false, val code: Boolean = false, val href: String? = null)

/** Modelo pequeno do Markdown do conteúdo: o app desenha cada bloco; HTML e imagens nunca chegam aqui como marcação. */
sealed interface MdBlock {
    data class Heading(val level: Int, val spans: List<Span>, val number: Int? = null) : MdBlock
    data class Paragraph(val spans: List<Span>, val lead: Boolean = false) : MdBlock
    data class Items(val ordered: Boolean, val items: List<List<MdBlock>>) : MdBlock
    data class Quote(val blocks: List<MdBlock>) : MdBlock
    /** "Para guardar": o título e o que vem até o próximo título. */
    data class Summary(val title: List<Span>, val blocks: List<MdBlock>) : MdBlock
    data object Rule : MdBlock
}

private const val SUMMARY_HEADING = "Para guardar"
private val parser: Parser = Parser.builder().build()

private fun norm(text: String) = text.replace(Regex("\\s+"), " ").trim().lowercase()

/**
 * Lê o Markdown como o MarkdownBody da web: sem GFM (tabelas viram parágrafos), HTML cru vira texto inerte, imagens somem.
 * [article] dá forma de lição: primeiro parágrafo como abertura, seções `##` numeradas e "Para guardar" como bloco.
 * [omitTitle] tira um `#` inicial igual ao título da página. [keepLineBreaks] mantém um verso por linha (orações).
 */
fun parseMarkdown(markdown: String, article: Boolean = false, omitTitle: String? = null, keepLineBreaks: Boolean = false): List<MdBlock> {
    var blocks = blocks(parser.parse(markdown), keepLineBreaks)
    val first = blocks.firstOrNull()
    if (omitTitle != null && first is MdBlock.Heading && first.level == 1 && norm(first.spans.joinToString("") { it.text }) == norm(omitTitle)) {
        blocks = blocks.drop(1)
    }
    return if (article) shapeArticle(blocks) else blocks
}

private fun shapeArticle(blocks: List<MdBlock>): List<MdBlock> {
    val shaped = mutableListOf<MdBlock>()
    var section = 0
    var summaryTitle: List<Span>? = null
    var summary = mutableListOf<MdBlock>()
    var seenHeading = false
    fun closeSummary() {
        summaryTitle?.let { shaped += MdBlock.Summary(it, summary) }
        summaryTitle = null
        summary = mutableListOf()
    }
    for (block in blocks) {
        val isH12 = block is MdBlock.Heading && block.level <= 2
        if (isH12) closeSummary()
        if (summaryTitle != null) { summary += block; continue }
        when {
            block is MdBlock.Heading && block.level == 2 -> {
                seenHeading = true
                if (norm(block.spans.joinToString("") { it.text }) == norm(SUMMARY_HEADING)) { summaryTitle = block.spans; continue }
                shaped += block.copy(number = ++section)
            }
            block is MdBlock.Heading && block.level == 1 -> { seenHeading = true; shaped += block }
            block is MdBlock.Paragraph && !seenHeading && shaped.isEmpty() -> shaped += block.copy(lead = true)
            else -> shaped += block
        }
    }
    closeSummary()
    return shaped
}

private fun blocks(parent: Node, keep: Boolean): List<MdBlock> {
    val out = mutableListOf<MdBlock>()
    var node = parent.firstChild
    while (node != null) {
        when (node) {
            is Heading -> out += MdBlock.Heading(node.level, spans(node, keep))
            is Paragraph -> spans(node, keep).takeIf { it.isNotEmpty() }?.let { out += MdBlock.Paragraph(it) }
            is BulletList -> out += MdBlock.Items(false, items(node, keep))
            is OrderedList -> out += MdBlock.Items(true, items(node, keep))
            is BlockQuote -> out += MdBlock.Quote(blocks(node, keep))
            is ThematicBreak -> out += MdBlock.Rule
            is HtmlBlock -> out += MdBlock.Paragraph(listOf(Span(node.literal.trim())))
            is FencedCodeBlock -> out += MdBlock.Paragraph(listOf(Span(node.literal.trimEnd(), code = true)))
            is IndentedCodeBlock -> out += MdBlock.Paragraph(listOf(Span(node.literal.trimEnd(), code = true)))
        }
        node = node.next
    }
    return out
}

private fun items(list: Node, keep: Boolean): List<List<MdBlock>> {
    val out = mutableListOf<List<MdBlock>>()
    var item = list.firstChild
    while (item != null) { out += blocks(item, keep); item = item.next }
    return out
}

private fun spans(parent: Node, keep: Boolean, bold: Boolean = false, italic: Boolean = false, href: String? = null): List<Span> {
    val out = mutableListOf<Span>()
    var node = parent.firstChild
    while (node != null) {
        when (node) {
            is Text -> out += Span(node.literal, bold, italic, href = href)
            is Code -> out += Span(node.literal, bold, italic, code = true, href = href)
            is Emphasis -> out += spans(node, keep, bold, true, href)
            is StrongEmphasis -> out += spans(node, keep, true, italic, href)
            is Link -> out += spans(node, keep, bold, italic, node.destination)
            is HtmlInline -> out += Span(node.literal, bold, italic, href = href)
            is SoftLineBreak -> out += Span(if (keep) "\n" else " ", bold, italic, href = href)
            is HardLineBreak -> out += Span("\n", bold, italic, href = href)
            is Image -> Unit
        }
        node = node.next
    }
    return out
}
