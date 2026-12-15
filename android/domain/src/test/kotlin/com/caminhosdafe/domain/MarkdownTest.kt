package com.caminhosdafe.domain

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

class MarkdownTest {
    private fun plain(spans: List<Span>) = spans.joinToString("") { it.text }

    @Test fun realLessonBodyIsShapedLikeTheWeb() {
        val body = File("../../content/lessons/a-biblia.md").readText().substringAfter("\n---\n")
        val blocks = parseMarkdown(body, article = true, omitTitle = "A Bíblia e sua importância")
        assertTrue("primeiro parágrafo é a abertura", (blocks.first() as MdBlock.Paragraph).lead)
        val numbers = blocks.filterIsInstance<MdBlock.Heading>().filter { it.level == 2 }.map { it.number }
        assertTrue(numbers.isNotEmpty())
        assertEquals((1..numbers.size).toList(), numbers)
        assertTrue(blocks.none { it is MdBlock.Heading && it.level == 1 })
    }

    @Test fun paraGuardarBecomesSummaryUntilNextHeading() {
        val blocks = parseMarkdown("Abertura.\n\n## Um\n\nTexto\n\n## Para guardar\n\n- a\n- b\n\n## Dois\n\nFim", article = true)
        val summary = blocks.filterIsInstance<MdBlock.Summary>().single()
        assertEquals("Para guardar", plain(summary.title))
        assertEquals(MdBlock.Items(false, listOf(listOf(MdBlock.Paragraph(listOf(Span("a")))), listOf(MdBlock.Paragraph(listOf(Span("b")))))), summary.blocks.single())
        assertEquals(listOf(1, 2), blocks.filterIsInstance<MdBlock.Heading>().map { it.number })
    }

    @Test fun rawHtmlIsInertTextAndImagesAreDropped() {
        val blocks = parseMarkdown("Olá <script>alert(1)</script> ![x](http://e/i.png) fim\n\n<div onclick=\"x()\">oi</div>")
        val text = blocks.filterIsInstance<MdBlock.Paragraph>().joinToString("|") { plain(it.spans) }
        assertTrue(text.contains("<script>"))
        assertFalse(text.contains("i.png"))
        assertTrue(blocks.none { it is MdBlock.Heading })
    }

    @Test fun inlineEmphasisLinksAndListsAreKept() {
        val p = parseMarkdown("Um **forte**, *ênfase* e [link](/biblioteca/x).").single() as MdBlock.Paragraph
        assertTrue(p.spans.any { it.bold && it.text == "forte" })
        assertTrue(p.spans.any { it.italic && it.text == "ênfase" })
        assertEquals("/biblioteca/x", p.spans.single { it.href != null }.href)
        val list = parseMarkdown("1. a\n2. b").single() as MdBlock.Items
        assertTrue(list.ordered)
        assertEquals(2, list.items.size)
    }

    @Test fun pipeTablesStayPlainParagraphsLikeTheWeb() {
        val blocks = parseMarkdown("| a | b |\n|---|---|\n| 1 | 2 |")
        assertTrue(blocks.single() is MdBlock.Paragraph)
    }

    @Test fun prayersKeepOneVersePerLine() {
        val p = parseMarkdown("Pai nosso\nque estais no céu", keepLineBreaks = true).single() as MdBlock.Paragraph
        assertEquals("Pai nosso\nque estais no céu", plain(p.spans))
    }
}
