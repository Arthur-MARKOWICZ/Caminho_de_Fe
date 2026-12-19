package com.caminhosdafe.domain

import java.time.LocalDate

data class DevotionItem(val id: String, val title: String, val summary: String, val nature: Nature)
data class DevotionPrayer(val id: String, val title: String, val bodyMarkdown: String)

/** Um passo traz uma oração (repetida [times] vezes) ou uma instrução, nunca as duas. */
data class DevotionStep(val prayer: DevotionPrayer?, val times: Int, val instruction: String?)
data class Mystery(val title: String, val reference: String)
data class MysteryGroup(val id: String, val name: String, val weekdays: List<Int>, val mysteries: List<Mystery>)
data class Devotion(
    val id: String, val title: String, val summary: String, val bodyMarkdown: String,
    val opening: List<DevotionStep>, val decade: List<DevotionStep>, val closing: List<DevotionStep>,
    val groups: List<MysteryGroup>, val editorial: Editorial,
)

enum class GuideSection { Opening, Decade, Closing }

/** Uma posição do guia: uma repetição de oração ou uma instrução (mesma função e mesmo exemplo da web). */
data class GuidePosition(
    val section: GuideSection, val step: DevotionStep, val repetition: Int, val repetitions: Int, val mystery: Mystery?, val label: String,
)

private fun stepLabel(step: DevotionStep, repetition: Int): String {
    val prayer = step.prayer ?: return "Instrução"
    return if (step.times > 1) "${prayer.title} $repetition de ${step.times}" else prayer.title
}

private fun positionsOf(steps: List<DevotionStep>, section: GuideSection, prefix: String, mystery: Mystery? = null) =
    steps.flatMap { step ->
        val n = if (step.prayer != null) step.times else 1
        (1..n).map { GuidePosition(section, step, it, n, mystery, "$prefix, ${stepLabel(step, it)}") }
    }

/** Abertura, a dezena uma vez por mistério do grupo (sem grupo, sem dezenas) e o encerramento. */
fun flattenDevotion(devotion: Devotion, group: MysteryGroup?): List<GuidePosition> {
    val mysteries = group?.mysteries.orEmpty()
    return positionsOf(devotion.opening, GuideSection.Opening, "Abertura") +
        mysteries.flatMapIndexed { i, m -> positionsOf(devotion.decade, GuideSection.Decade, "Dezena ${i + 1} de ${mysteries.size}", m) } +
        positionsOf(devotion.closing, GuideSection.Closing, "Encerramento")
}

/** O grupo cujos dias incluem [day] (0 domingo a 6 sábado), ou null. */
fun groupOfWeekday(groups: List<MysteryGroup>, day: Int): MysteryGroup? = groups.firstOrNull { day in it.weekdays }

/** Dia da semana de hoje no fuso do aparelho, como na web (0 domingo). */
fun weekdayOf(date: LocalDate = LocalDate.now()): Int = date.dayOfWeek.value % 7
