package com.caminhosdafe.app

import com.caminhosdafe.app.BuildConfig
import com.caminhosdafe.domain.privacyUrl
import io.ktor.http.HttpStatusCode
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

private val NC = HttpStatusCode.NoContent

private fun fav(kind: String, id: String, title: String?, available: Boolean = true, lessonPath: String = "null") =
    """{"kind":"$kind","id":"$id","title":${title?.let { "\"$it\"" } ?: "null"},"available":$available,"addedAt":"2026-01-01T00:00:00Z","lessonPath":$lessonPath}"""

private const val LESSON_A_PATH = """{"trailId":"t1","courseId":"c1","moduleId":"m1","lessonId":"a"}"""

@RunWith(RobolectricTestRunner::class)
class FavoritesReportsTest {
    @get:Rule val tmp = TemporaryFolder()
    @get:Rule val rule = newRule()
    private val fake by lazy { Fake(tmp).apply { serve(); reply("PUT /api/v1/activity", NC, "") } }
    private val saved = mutableListOf<String>() // favoritos como JSON

    /** Favoritos com memória: PUT e DELETE mudam o que o GET devolve. */
    private fun favoritesServer(initial: List<String> = emptyList(), failWrites: Boolean = false) {
        saved += initial
        fake.signedIn()
        fake.replies["GET /api/v1/favorites"] = { OK to """{"favorites":[${saved.joinToString(",")}]}""" }
        fake.replies["PUT /api/v1/favorites/lesson/a"] = { if (failWrites) HttpStatusCode.InternalServerError to "{}" else { saved += fav("lesson", "a", "Lição A", lessonPath = LESSON_A_PATH); NC to "" } }
        fake.replies["DELETE /api/v1/favorites/lesson/a"] = { if (failWrites) HttpStatusCode.InternalServerError to "{}" else { saved.clear(); NC to "" } }
    }

    private fun toLessonA() {
        fake.lesson("a", "Lição A", body = "Corpo A.")
        rule.show(fake)
        rule.go("Fundamentos"); rule.go("Origens"); rule.go("Lição A")
        rule.seen("Corpo A.")
    }

    // ---- 4.1 favoritar

    @Test fun favoriteAndUnfavoriteALesson() {
        favoritesServer()
        toLessonA()
        rule.go("☆ Favoritar")
        rule.seen("★ Favoritar")
        assertEquals(1, fake.count("PUT /api/v1/favorites/lesson/a"))
        rule.go("★ Favoritar")
        rule.seen("☆ Favoritar")
        assertEquals(1, fake.count("DELETE /api/v1/favorites/lesson/a"))
    }

    @Test fun failedToggleRollsBackAndShowsAnError() {
        favoritesServer(failWrites = true)
        toLessonA()
        rule.go("☆ Favoritar")
        rule.seen("✕ Não foi possível atualizar o favorito.")
        rule.seen("☆ Favoritar")
    }

    @Test fun visitorIsInvitedToSignInToFavorite() {
        toLessonA()
        rule.seen("☆ Entre para favoritar")
        rule.go("☆ Entre para favoritar")
        rule.seen("Ainda não tem conta?")
    }

    // ---- 4.2 aba Favoritos

    @Test fun favoritesTabGroupsAndOpensItemsAndFlagsUnavailable() {
        favoritesServer(listOf(
            fav("lesson", "a", "Lição A", lessonPath = LESSON_A_PATH),
            fav("glossary", "graca", "Graça"),
            fav("library", "velho", "Verbete antigo", available = false),
            fav("lesson", "z", "Lição sumida", lessonPath = "null"),
        ))
        fake.lesson("a", "Lição A", body = "Corpo A.")
        rule.show(fake)
        rule.tab("Favoritos")
        rule.seen("LIÇÕES")
        rule.seen("GLOSSÁRIO")
        rule.seen("Indisponível: este item saiu do conteúdo")
        rule.seen("Lição fora do catálogo")
        rule.go("Lição A")
        rule.seen("Corpo A.")
    }

    @Test fun favoritesEmptyAndVisitorStates() {
        favoritesServer()
        rule.show(fake)
        rule.tab("Favoritos")
        rule.seen("Nenhum favorito ainda.", substring = true)
    }

    @Test fun favoritesVisitorInvite() {
        rule.show(fake)
        rule.tab("Favoritos")
        rule.seen("Entre para guardar seus favoritos.")
    }

    @Test fun removingAFavoriteUpdatesTheHomeFooterCount() {
        favoritesServer(listOf(fav("lesson", "a", "Lição A", lessonPath = LESSON_A_PATH)))
        rule.show(fake)
        rule.seen("1 favorito")
        rule.tab("Favoritos")
        rule.go("✕ Remover Lição A dos favoritos")
        rule.seen("Nenhum favorito ainda.", substring = true)
        rule.tab("Início")
        rule.seen("0 favoritos")
    }

    // ---- 4.3 reportar

    private fun openReport() {
        fake.reply("POST /api/v1/reports", HttpStatusCode.Created, "{}")
        toLessonA()
        rule.go("Reportar um problema")
        rule.seen("O que está errado?")
    }

    @Test fun visitorSendsAReport() {
        openReport()
        rule.type("O que está errado?", "Há um erro de digitação.")
        rule.go("Enviar reporte", substring = true)
        rule.seen("Reporte enviado. Obrigado!")
        assertEquals(1, fake.count("POST /api/v1/reports"))
    }

    @Test fun serverRejectingTheReportKeepsTheFormOpenWithTheMessage() {
        openReport()
        fake.reply("POST /api/v1/reports", HttpStatusCode.BadRequest, "{}")
        rule.type("O que está errado?", "x")
        rule.go("Enviar reporte", substring = true)
        rule.seen("✕ Confira o texto (até 2000 caracteres) e o e-mail e tente de novo.")
        rule.seen("O que está errado?")
    }

    // ---- 4.4 privacidade

    @Test fun privacyLinkOpensTheSitePageInTheBrowser() {
        val opened = mutableListOf<String>()
        rule.setContent { com.caminhosdafe.app.theme.CaminhosTheme(false) { CaminhosApp(fake.repo, openUrl = { opened += it }) } }
        rule.tap("Conta")
        rule.go("Privacidade")
        assertEquals(listOf(privacyUrl(BuildConfig.API_URL)), opened)
        assertTrue(opened.single().endsWith("/privacidade"))
    }

    @Test fun privacyUrlIsBuiltFromTheBuildTypeSite() {
        assertEquals("http://10.0.2.2:8080/privacidade", privacyUrl("http://10.0.2.2:8080"))
        assertEquals("https://caminho-de-fe.arthurmlopes.systems/privacidade", privacyUrl("https://caminho-de-fe.arthurmlopes.systems/"))
    }
}

@RunWith(RobolectricTestRunner::class)
class NavigationParityTest {
    @get:Rule val tmp = TemporaryFolder()
    @get:Rule val rule = newRule()
    private val fake by lazy { Fake(tmp).apply { serve(); reply("PUT /api/v1/activity", NC, "") } }

    @Test fun tabKeepsItsStackWhenYouComeBack() {
        fake.reply("GET /api/v1/library", OK, """{"categories":[],"entries":[{"id":"trindade","title":"Trindade","categoryId":"x","summary":"s","nature":"doutrinaria"}]}""")
        fake.reply("GET /api/v1/library/trindade", OK, """{"id":"trindade","title":"Trindade","categoryId":"x","summary":"s","bodyMarkdown":"Corpo de Trindade.","editorial":$ED,"related":[]}""")
        rule.show(fake)
        rule.tab("Biblioteca")
        rule.go("Trindade")
        rule.seen("Corpo de Trindade.")
        rule.tab("Busca")
        rule.seen("Digite ao menos 2 caracteres para buscar.")
        rule.tab("Biblioteca")
        rule.seen("Corpo de Trindade.")
    }

    @Test fun continueBlockOpensTheLesson() {
        fake.signedIn(progress(last = "b", done = "\"a\""))
        fake.lesson("b", "Lição B", body = "Corpo B.")
        rule.show(fake)
        rule.go("Retomar", substring = true)
        rule.seen("Corpo B.")
    }
}
