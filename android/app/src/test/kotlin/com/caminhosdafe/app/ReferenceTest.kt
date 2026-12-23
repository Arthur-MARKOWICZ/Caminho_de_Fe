package com.caminhosdafe.app

import io.ktor.http.HttpStatusCode
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

private const val LIBRARY = """{"categories":[{"id":"dogma","title":"Dogma"},{"id":"liturgia","title":"Liturgia"}],"entries":[
 {"id":"trindade","title":"Trindade","categoryId":"dogma","summary":"Um só Deus em três pessoas.","nature":"doutrinaria"},
 {"id":"missa","title":"A Missa","categoryId":"liturgia","summary":"Celebração eucarística.","nature":"historica"}]}"""

private fun entry(id: String, title: String, related: String = "[]") =
    """{"id":"$id","title":"$title","categoryId":"dogma","summary":"s","bodyMarkdown":"Corpo de $title.","editorial":$ED,"related":$related}"""

@RunWith(RobolectricTestRunner::class)
class ReferenceTest {
    @get:Rule val tmp = TemporaryFolder()
    @get:Rule val rule = newRule()
    private val fake by lazy { Fake(tmp).apply { serve() } }

    // ---- 3.1 busca

    private fun search(q: String) { rule.show(fake); rule.tab("Busca"); rule.type("Buscar", q) }

    @Test fun shortQueryShowsHintAndSendsNoRequest() {
        search("a")
        rule.seen("Digite ao menos 2 caracteres para buscar.")
        Thread.sleep(600)
        rule.waitForIdle()
        assertEquals(0, fake.count("GET /api/v1/search"))
    }

    @Test fun resultsShowKindLabelsAndOpenTheItem() {
        fake.reply("GET /api/v1/search", OK, """{"results":[
            {"kind":"library","id":"trindade","title":"Trindade","snippet":"Um só Deus.","path":"/biblioteca/trindade"},
            {"kind":"prayer","id":"ave","title":"Ave-Maria","snippet":"Ave, Maria.","path":"/oracoes/ave"}],"total":2}""")
        fake.reply("GET /api/v1/library/trindade", OK, entry("trindade", "Trindade"))
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        search("batismo")
        rule.seen("2 resultados.")
        rule.seen("Biblioteca")
        rule.seen("Oração")
        rule.go("Trindade")
        rule.seen("Corpo de Trindade.")
    }

    @Test fun truncatedResultsSayHowManyAreShown() {
        fake.reply("GET /api/v1/search", OK, """{"results":[{"kind":"lesson","id":"a","title":"Lição A","snippet":"s","path":"/x"}],"total":40}""")
        search("fé")
        rule.seen("40 resultados; mostrando os 1 primeiros.")
    }

    @Test fun noResultsMessage() {
        fake.reply("GET /api/v1/search", OK, """{"results":[],"total":0}""")
        search("zzz")
        rule.seen("Nada encontrado para “zzz”.")
    }

    @Test fun searchServerErrorShowsRetry() {
        fake.reply("GET /api/v1/search", HttpStatusCode.InternalServerError, "{}")
        search("batismo")
        rule.seen("O servidor teve um problema. Tente de novo em instantes.")
        rule.seen("Tentar de novo", substring = true)
    }

    // ---- 3.2 biblioteca

    @Test fun libraryFiltersByCategoryAndText() {
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.seen("Trindade")
        rule.seen("A Missa")
        rule.go("Liturgia")
        rule.missing("Trindade")
        rule.seen("A Missa")
        rule.go("Todas")
        rule.type("Buscar na biblioteca", "pessoas")
        rule.seen("Trindade")
        rule.missing("A Missa")
    }

    @Test fun libraryHubRowsOpenGlossaryTimelineAndPrayers() {
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        fake.reply("GET /api/v1/prayers", OK, """{"prayers":[{"id":"pai-nosso","title":"Pai-Nosso","summary":"A oração do Senhor.","nature":"doutrinaria"}]}""")
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.go("Orações")
        rule.seen("Pai-Nosso")
    }

    @Test fun unknownLibraryEntryIsNotFound() {
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        fake.reply("GET /api/v1/library/trindade", HttpStatusCode.NotFound, "{}")
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.go("Trindade")
        rule.seen("Entrada não encontrada.")
    }

    @Test fun libraryEntryShowsBodySourcesAndRelated() {
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        fake.reply("GET /api/v1/library/trindade", OK, entry("trindade", "Trindade", "[${related("timeline", "niceia", "Concílio de Niceia", "/linha-do-tempo/niceia")}]"))
        fake.reply("GET /api/v1/timeline/niceia", OK, event("niceia", "Concílio de Niceia", "325", 325))
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.go("Trindade")
        rule.seen("Corpo de Trindade.")
        rule.seen("CIC §1")
        rule.go("Concílio de Niceia")
        rule.seen("Explicação de Concílio de Niceia.")
    }

    // ---- 3.3 glossário

    private fun glossary(vararg ids: String) = """{"terms":[${ids.joinToString(",") {
        """{"id":"${it.lowercase()}","term":"${it}ermo","definitionMarkdown":"Definição de $it. Outra frase.","editorial":$ED}"""
    }}]}"""

    @Test fun glossaryIndexJumpsToALetter() {
        val letters = ('A'..'Z').map { it.toString() }.toTypedArray()
        fake.reply("GET /api/v1/glossary", OK, glossary(*letters))
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.go("Glossário")
        rule.seen("Aermo")
        rule.missing("Zermo")
        rule.go("Z")
        rule.seen("Zermo")
    }

    @Test fun glossaryOpensExpandedAtTheTermId() {
        val letters = ('A'..'Z').map { it.toString() }.toTypedArray()
        fake.reply("GET /api/v1/glossary", OK, glossary(*letters))
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        fake.lesson("a", "Lição A", related = "[${related("glossary", "y", "Yermo", "/glossario/y")}]")
        rule.show(fake)
        rule.go("Fundamentos"); rule.go("Origens"); rule.go("Lição A")
        rule.go("Yermo")
        rule.seen("Definição de Y. Outra frase.")
    }

    @Test fun glossaryUnknownTermIsNotFound() {
        fake.reply("GET /api/v1/glossary", OK, glossary("A"))
        fake.lesson("a", "Lição A", related = "[${related("glossary", "x", "Perdido", "/glossario/perdido")}]")
        rule.show(fake)
        rule.go("Fundamentos"); rule.go("Origens"); rule.go("Lição A")
        rule.go("Perdido")
        rule.seen("Termo não encontrado.")
    }

    // ---- 3.4 linha do tempo

    private fun event(id: String, title: String, label: String, year: Int) =
        """{"id":"$id","title":"$title","summary":"Resumo de $title.","year":$year,"approximate":false,"dateLabel":"$label","bodyMarkdown":"Explicação de $title.","editorial":$ED,"related":[]}"""

    @Test fun timelineListsOldestFirstWithDateLabelsAndOpensEvent() {
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        fake.reply("GET /api/v1/timeline", OK, """{"events":[
            {"id":"pentecostes","title":"Pentecostes","summary":"Resumo.","year":33,"approximate":false,"dateLabel":"c. 33"},
            {"id":"niceia","title":"Concílio de Niceia","summary":"Resumo.","year":325,"approximate":false,"dateLabel":"325"}]}""")
        fake.reply("GET /api/v1/timeline/niceia", OK, event("niceia", "Concílio de Niceia", "325", 325))
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.go("Linha do tempo")
        rule.seen("Século I")
        rule.seen("Século IV")
        rule.seen("c. 33")
        rule.go("Concílio de Niceia")
        rule.seen("Explicação de Concílio de Niceia.")
    }

    // ---- 3.5 orações

    private fun prayer(latin: String?) =
        """{"id":"ave","title":"Ave-Maria","summary":"s","bodyMarkdown":"Ave, Maria,\ncheia de graça","origin":"Lucas 1,28","latin":${latin?.let { "\"$it\"" } ?: "null"},"editorial":$ED,"related":[]}"""

    private fun openPrayer() {
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        fake.reply("GET /api/v1/prayers", OK, """{"prayers":[{"id":"ave","title":"Ave-Maria","summary":"Saudação.","nature":"doutrinaria"}]}""")
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.go("Orações")
        rule.go("Ave-Maria")
    }

    @Test fun prayerWithLatinShowsBothTexts() {
        fake.reply("GET /api/v1/prayers/ave", OK, prayer("Ave, Maria, gratia plena"))
        openPrayer()
        rule.seen("Ave, Maria,\ncheia de graça")
        rule.seen("Ave, Maria, gratia plena")
        rule.seen("Lucas 1,28")
    }

    @Test fun prayerWithoutLatinHidesTheLatinBlock() {
        fake.reply("GET /api/v1/prayers/ave", OK, prayer(null))
        openPrayer()
        rule.seen("Ave, Maria,\ncheia de graça")
        rule.missing("EM LATIM")
    }

    // ---- santos

    private fun saint(extra: String = "", body: String = "Vida narrada.") =
        """{"id":"ag","title":"Santo Agostinho","summary":"s","knownFor":"Bispo e teólogo.","bodyMarkdown":"$body","patronage":[],"works":[],"editorial":$ED,"related":[]$extra}"""

    private fun openSaints() {
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        fake.reply("GET /api/v1/saints", OK, """{"saints":[
            {"id":"cl","title":"Santa Clara","summary":"Fundadora.","nature":"historica"},
            {"id":"ag","title":"Santo Agostinho","summary":"Bispo.","nature":"historica"}]}""")
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.go("Santos")
    }

    @Test fun saintsListFiltersByNameIgnoringAccents() {
        openSaints()
        rule.seen("Santa Clara")
        rule.seen("Santo Agostinho")
        rule.type("Buscar pelo nome", "AGOSTINHO")
        rule.seen("Santo Agostinho")
        rule.missing("Santa Clara")
    }

    @Test fun saintsFilterWithNoMatchSaysSo() {
        openSaints()
        rule.type("Buscar pelo nome", "zzz")
        rule.seen("Nenhum santo encontrado.")
    }

    @Test fun saintWithEveryOptionalPartShowsThemApart() {
        fake.reply(
            "GET /api/v1/saints/ag", OK,
            saint(""","epoch":"séc. IV–V","tradition":"Conta-se algo.","prayer":{"name":"Oração de teste","about":"Pede paz."}""")
                .replace(""""patronage":[]""", """"patronage":["Teólogos"]""")
                .replace(""""works":[]""", """"works":[{"title":"Confissões","about":"Narra o caminho do autor."}]"""),
        )
        openSaints()
        rule.go("Santo Agostinho")
        rule.seen("Vida narrada.")
        rule.seen("séc. IV–V")
        rule.seen("Teólogos")
        rule.seen("SEGUNDO A TRADIÇÃO")
        rule.seen("Conta-se algo.")
        rule.seen("Confissões")
        rule.seen("Narra o caminho do autor.")
        rule.seen("Oração de teste")
        rule.seen("Pede paz.")
    }

    @Test fun saintWithNoOptionalPartShowsNoEmptyHeading() {
        fake.reply("GET /api/v1/saints/ag", OK, saint())
        openSaints()
        rule.go("Santo Agostinho")
        rule.seen("Vida narrada.")
        for (heading in listOf("PATRONO DE", "SEGUNDO A TRADIÇÃO", "OBRAS", "ORAÇÃO ASSOCIADA")) rule.missing(heading)
    }

    @Test fun unknownSaintIsNotFound() {
        fake.reply("GET /api/v1/saints/ag", HttpStatusCode.NotFound, "{}")
        openSaints()
        rule.go("Santo Agostinho")
        rule.seen("Santo não encontrado.")
    }

    // ---- devoções

    private fun devotion(groups: String = GROUPS) = """{"id":"t","title":"Como rezar","summary":"s","bodyMarkdown":"Explicação da devoção.",
        "opening":[{"prayer":{"id":"pn","title":"Pai-Nosso","bodyMarkdown":"Pai nosso."},"times":1}],
        "decade":[{"instruction":"Anuncie o mistério.","times":1},{"prayer":{"id":"am","title":"Ave-Maria","bodyMarkdown":"Ave, Maria."},"times":2}],
        "closing":[{"prayer":{"id":"sr","title":"Salve Rainha","bodyMarkdown":"Salve."},"times":1}],
        "groups":$groups,"editorial":$ED}"""

    private val GROUPS = """[
        {"id":"g1","name":"Mistérios Alfa","weekdays":[1,6],"mysteries":[{"title":"Primeiro","reference":"Lc 1"}]},
        {"id":"g2","name":"Mistérios Beta","weekdays":[2,5],"mysteries":[{"title":"Segundo","reference":"Lc 2"}]}]"""

    private fun openDevotion(day: Int = 2, body: String = devotion()) {
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        fake.reply("GET /api/v1/devotions", OK, """{"devotions":[{"id":"t","title":"Como rezar","summary":"Guia.","nature":"interpretativa"}]}""")
        fake.reply("GET /api/v1/devotions/t", OK, body)
        rule.setContent {
            androidx.compose.runtime.CompositionLocalProvider(com.caminhosdafe.app.screens.LocalWeekday provides day) {
                com.caminhosdafe.app.theme.CaminhosTheme(false) { com.caminhosdafe.app.CaminhosApp(fake.repo) }
            }
        }
        rule.tab("Biblioteca")
        rule.go("Devoções")
        rule.go("Como rezar")
    }

    @Test fun devotionPreselectsTheGroupOfTheDayAndWalksTheSteps() {
        openDevotion(day = 2) // terça: Beta
        rule.seen("Explicação da devoção.")
        rule.seen("Abertura, Pai-Nosso")
        rule.go("Avançar", substring = true)
        rule.seen("Dezena 1 de 1, Instrução")
        rule.seen("Segundo")
        rule.seen("Lc 2")
        rule.go("Avançar", substring = true)
        rule.seen("Dezena 1 de 1, Ave-Maria 1 de 2")
        rule.go("Voltar")
        rule.seen("Dezena 1 de 1, Instrução")
    }

    @Test fun changingTheGroupRestartsAtTheOpening() {
        openDevotion(day = 2)
        rule.go("Avançar", substring = true)
        rule.seen("Dezena 1 de 1, Instrução")
        rule.go("Mistérios Alfa")
        rule.seen("Abertura, Pai-Nosso")
        rule.go("Avançar", substring = true)
        rule.seen("Primeiro")
        rule.seen("Lc 1")
    }

    @Test fun lastStepOffersRestartAndDisablesAdvance() {
        openDevotion(day = 1)
        repeat(4) { rule.go("Avançar", substring = true) } // abertura, instrução, 2 Ave-Marias -> encerramento
        rule.seen("Encerramento, Salve Rainha")
        rule.go("Recomeçar")
        rule.seen("Abertura, Pai-Nosso")
    }

    @Test fun devotionWithoutGroupsHasNoGroupChooserAndNoDecades() {
        openDevotion(body = devotion("[]"))
        rule.seen("Abertura, Pai-Nosso")
        rule.missing("MISTÉRIOS")
        rule.go("Avançar", substring = true)
        rule.seen("Encerramento, Salve Rainha")
    }

    @Test fun unknownDevotionIsNotFound() {
        fake.reply("GET /api/v1/devotions/t", HttpStatusCode.NotFound, "{}")
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        fake.reply("GET /api/v1/devotions", OK, """{"devotions":[{"id":"t","title":"Como rezar","summary":"Guia.","nature":"interpretativa"}]}""")
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.go("Devoções")
        rule.go("Como rezar")
        rule.seen("Devoção não encontrada.")
    }

    // ---- virtudes

    private fun virtue(opposites: String) =
        """{"id":"prudencia","title":"Prudência","summary":"Resumo no detalhe.","group":"cardeal","bodyMarkdown":"Ensino da Igreja.",
        "practices":[{"area":"Família","example":"Ouvir antes de decidir."}],"opposites":$opposites,
        "purpose":"Parar antes de responder.","examination":["Decidi com pressa?"],"editorial":$ED,
        "related":[${related("saint", "jose", "São José", "/santos/jose")},${related("prayer", "pn", "Pai-Nosso", "/oracoes/pn")}]}"""

    private fun openVirtues() {
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        fake.reply("GET /api/v1/virtues", OK, """{"virtues":[
            {"id":"prudencia","title":"Prudência","summary":"Decidir bem.","group":"cardeal","nature":"doutrinaria"},
            {"id":"fe","title":"Fé","summary":"Crer.","group":"teologal","nature":"doutrinaria"}]}""")
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.go("Virtudes")
    }

    @Test fun virtuesListIsGroupedAndTheDetailShowsEverySection() {
        fake.reply("GET /api/v1/virtues/prudencia", OK, virtue("""{"lack":"Precipitação.","excess":"Indecisão."}"""))
        openVirtues()
        rule.seen("CARDEAIS")
        rule.seen("TEOLOGAIS")
        rule.seen("Fé")
        rule.go("Prudência")
        for (text in listOf(
            "Resumo no detalhe.", "Ensino da Igreja.", "SUGESTÕES PRÁTICAS", "Família", "Ouvir antes de decidir.", "Precipitação.", "Indecisão.",
            "Parar antes de responder.", "Decidi com pressa?", "São José", "Pai-Nosso",
        )) rule.seen(text, substring = true)
    }

    @Test fun virtueRelatedSaintOpensTheSaintScreen() {
        fake.reply("GET /api/v1/virtues/prudencia", OK, virtue("null"))
        fake.reply("GET /api/v1/saints/jose", OK, saint(body = "Vida de José."))
        openVirtues()
        rule.go("Prudência")
        rule.seen("SUGESTÕES PRÁTICAS")
        rule.missing("Precipitação.", substring = true)
        rule.go("São José")
        rule.seen("Vida de José.")
    }

    @Test fun unknownVirtueIsNotFound() {
        fake.reply("GET /api/v1/virtues/prudencia", HttpStatusCode.NotFound, "{}")
        openVirtues()
        rule.go("Prudência")
        rule.seen("Virtude não encontrada.")
    }

    // ---- pecados capitais

    private val sinJson = """{"id":"ira","title":"Ira","summary":"s","bodyMarkdown":"Explicação da ira.","temptation":"Sentir raiva não é pecar.",
        "virtue":{"name":"Mansidão","about":"Dominar a raiva."},"dailyLife":["Responder gritando."],"steps":["Esperar antes de falar."],
        "examination":["Ofendi alguém?"],"editorial":$ED,"related":[{"kind":"prayer","id":"ato-de-contricao","title":"Ato de Contrição","path":"/oracoes/ato-de-contricao"}]}"""

    private fun openSins() {
        fake.reply("GET /api/v1/library", OK, LIBRARY)
        fake.reply("GET /api/v1/sins", OK, """{"sins":[
            {"id":"so","title":"Soberba","summary":"Primeiro.","nature":"doutrinaria"},
            {"id":"ira","title":"Ira","summary":"Quarto.","nature":"doutrinaria"}]}""")
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.go("Pecados capitais")
    }

    @Test fun sinOpensFromBibliotecaWithEveryPart() {
        fake.reply("GET /api/v1/sins/ira", OK, sinJson)
        openSins()
        rule.seen("Soberba")
        rule.go("Ira")
        rule.seen("Explicação da ira.")
        for (text in listOf(
            "Sentir raiva não é pecar.", "Mansidão", "Dominar a raiva.", "SUGESTÕES PRÁTICAS", "NO DIA A DIA", "Responder gritando.",
            "COMO COMBATER", "Esperar antes de falar.", "EXAME DE CONSCIÊNCIA", "Ofendi alguém?", "Ato de Contrição",
        )) rule.seen(text, substring = true)
    }

    @Test fun unknownSinIsNotFound() {
        fake.reply("GET /api/v1/sins/ira", HttpStatusCode.NotFound, "{}")
        openSins()
        rule.go("Ira")
        rule.seen("Pecado capital não encontrado.")
    }

    @Test fun searchResultOpensTheSin() {
        fake.reply("GET /api/v1/search", OK, """{"results":[{"kind":"sin","id":"ira","title":"Ira","snippet":"s","path":"/pecados-capitais/ira"}],"total":1}""")
        fake.reply("GET /api/v1/sins/ira", OK, sinJson)
        search("raiva")
        rule.seen("Pecado capital")
        rule.go("Ira")
        rule.seen("Explicação da ira.")
    }
}
