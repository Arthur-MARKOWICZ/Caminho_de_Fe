package com.caminhosdafe.domain

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

// Espelha web/src/lib/search.test.ts e century.test.ts.
class TextTest {
    @Test fun matchesIgnoresAccentsAndNeedsEveryWord() {
        assertTrue(matchesQuery("espirito santo", "Espírito", "o Santo"))
        assertFalse(matchesQuery("espirito graça", "Espírito Santo"))
        assertTrue(matchesQuery("  ", "qualquer"))
    }

    @Test fun markdownTextDropsLinkTargets() {
        assertEquals("Catecismo e imagem", markdownText("[Catecismo](https://x.y) e ![imagem](a.png)"))
    }

    @Test fun firstSentenceKeepsAbbreviations() {
        assertEquals("Isso ocorreu em c. 4 a.C. no Oriente.", firstSentence("Isso ocorreu em c. 4 a.C. no Oriente. Depois veio."))
        assertEquals("Primeira frase.", firstSentence("**Primeira** frase. Segunda frase.\n\nOutro parágrafo."))
    }

    @Test fun initialLetterStripsAccents() {
        assertEquals('A', initialLetter("Ágape"))
        assertEquals('#', initialLetter("1 Coríntios"))
    }

    @Test fun centuriesHaveNoYearZero() {
        assertEquals(Century(1, false), centuryOf(1))
        assertEquals(Century(1, false), centuryOf(100))
        assertEquals(Century(2, false), centuryOf(101))
        assertEquals(Century(1, true), centuryOf(-1))
        assertEquals("Século IV", centuryOf(325).label)
        assertEquals("Século I a.C.", centuryOf(-30).label)
    }

    @Test fun groupsKeepChronologicalOrder() {
        fun e(id: String, year: Int) = TimelineItem(id, id, "", year, "")
        val groups = groupByCentury(listOf(e("a", -30), e("b", 33), e("c", 50), e("d", 325)))
        assertEquals(listOf(Century(1, true), Century(1, false), Century(4, false)), groups.map { it.first })
        assertEquals(listOf("b", "c"), groups[1].second.map { it.id })
    }
}
