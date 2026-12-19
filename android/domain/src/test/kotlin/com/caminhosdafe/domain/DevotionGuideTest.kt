package com.caminhosdafe.domain

import java.time.LocalDate
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class DevotionGuideTest {
    private fun prayer(id: String, title: String, times: Int = 1) = DevotionStep(DevotionPrayer(id, title, "Texto de $title."), times, null)

    // O mesmo exemplo de web/src/test/devotionExample.ts.
    private val example = Devotion(
        "exemplo", "Exemplo", "Resumo.", "Explicação.",
        opening = listOf(prayer("pai-nosso", "Pai-Nosso"), prayer("ave-maria", "Ave-Maria", 3)),
        decade = listOf(DevotionStep(null, 1, "Anuncie o mistério."), prayer("ave-maria", "Ave-Maria", 2), prayer("gloria", "Glória")),
        closing = listOf(prayer("salve-rainha", "Salve Rainha")),
        groups = listOf(
            MysteryGroup("g1", "Grupo 1", listOf(1, 6), listOf(Mystery("M1", "Lc 1,26-38"), Mystery("M2", "Lc 1,39-56"))),
            MysteryGroup("g2", "Grupo 2", listOf(4), emptyList()),
        ),
        editorial = Editorial(Nature.Interpretativa, emptyList(), null, null, null),
    )

    @Test fun expandsRepetitionsAndRepeatsTheDecadePerMystery() {
        val positions = flattenDevotion(example, example.groups[0])
        assertEquals(
            listOf(
                "Abertura, Pai-Nosso", "Abertura, Ave-Maria 1 de 3", "Abertura, Ave-Maria 2 de 3", "Abertura, Ave-Maria 3 de 3",
                "Dezena 1 de 2, Instrução", "Dezena 1 de 2, Ave-Maria 1 de 2", "Dezena 1 de 2, Ave-Maria 2 de 2", "Dezena 1 de 2, Glória",
                "Dezena 2 de 2, Instrução", "Dezena 2 de 2, Ave-Maria 1 de 2", "Dezena 2 de 2, Ave-Maria 2 de 2", "Dezena 2 de 2, Glória",
                "Encerramento, Salve Rainha",
            ),
            positions.map { it.label },
        )
        assertEquals(listOf(null, null, null, null, "M1", "M1", "M1", "M1", "M2", "M2", "M2", "M2", null), positions.map { it.mystery?.title })
    }

    @Test fun noGroupMeansNoDecades() {
        assertEquals(
            listOf(GuideSection.Opening, GuideSection.Opening, GuideSection.Opening, GuideSection.Opening, GuideSection.Closing),
            flattenDevotion(example, null).map { it.section },
        )
    }

    @Test fun rosaryCountIsOpeningPlusFiveDecadesPlusClosing() {
        val five = example.groups[0].copy(mysteries = List(5) { Mystery("M$it", "r") })
        assertEquals(4 + 5 * 4 + 1, flattenDevotion(example, five).size)
    }

    @Test fun aDecadeRunsTenAveMariasThenTheGloriaThenTheNextMystery() {
        val tenAves = example.copy(decade = listOf(prayer("ave-maria", "Ave-Maria", 10), prayer("gloria", "Glória")))
        val positions = flattenDevotion(tenAves, example.groups[0])
        val first = positions.indexOfFirst { it.section == GuideSection.Decade }
        assertEquals("Dezena 1 de 2, Ave-Maria 1 de 10", positions[first].label)
        assertEquals("Dezena 1 de 2, Ave-Maria 10 de 10", positions[first + 9].label)
        assertEquals("Dezena 1 de 2, Glória", positions[first + 10].label)
        assertEquals("Dezena 2 de 2, Ave-Maria 1 de 10", positions[first + 11].label)
        assertEquals(Mystery("M2", "Lc 1,39-56"), positions[first + 11].mystery)
    }

    @Test fun groupOfEachWeekday() {
        assertEquals(listOf(null, "g1", null, null, "g2", null, "g1"), (0..6).map { groupOfWeekday(example.groups, it)?.id })
        assertNull(groupOfWeekday(emptyList(), 0))
    }

    @Test fun weekdayUsesSundayAsZero() {
        assertEquals(0, weekdayOf(LocalDate.of(2026, 12, 20))) // domingo
        assertEquals(1, weekdayOf(LocalDate.of(2026, 12, 21)))
        assertEquals(6, weekdayOf(LocalDate.of(2026, 12, 19)))
    }
}
