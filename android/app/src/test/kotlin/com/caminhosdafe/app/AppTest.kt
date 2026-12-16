package com.caminhosdafe.app

import android.Manifest
import android.content.pm.PackageManager
import androidx.compose.material3.MaterialTheme
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.assertHeightIsAtLeast
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.isSelectable
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onLast
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.unit.dp
import androidx.test.core.app.ApplicationProvider
import com.caminhosdafe.app.theme.CaminhosTheme
import com.caminhosdafe.app.theme.Tokens
import com.caminhosdafe.app.ui.ErrorState
import com.caminhosdafe.domain.FailureKind
import io.ktor.http.HttpStatusCode
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class AppTest {
    @get:Rule val tmp = TemporaryFolder()
    @get:Rule val rule = newRule()
    private val fake by lazy { Fake(tmp).apply { serve() } }

    // ---- 2.1 manifesto

    @Test fun manifestDeclaresOnlyInternet() {
        val ctx = ApplicationProvider.getApplicationContext<android.content.Context>()
        val info = ctx.packageManager.getPackageInfo(ctx.packageName, PackageManager.GET_PERMISSIONS)
        // O androidx.core acrescenta uma permissão própria do pacote para receivers dinâmicos; fora ela, só INTERNET.
        val declared = info.requestedPermissions.orEmpty().filterNot { it.startsWith(ctx.packageName) }
        assertEquals(listOf(Manifest.permission.INTERNET), declared)
    }

    // ---- 3.1 tema

    @Test fun themeFollowsDesignTokensInBothSchemes() {
        var light = Color.Unspecified
        var dark = Color.Unspecified
        var signal = Color.Unspecified
        rule.setContent {
            CaminhosTheme(false) { light = MaterialTheme.colorScheme.background; signal = MaterialTheme.colorScheme.primary }
        }
        rule.waitForIdle()
        assertEquals(Tokens.lightBg, light)
        assertEquals(Tokens.lightSignal, signal)
        assertEquals(Color(0xFFF7F6F2), light)
    }

    @Test fun darkThemeRendersWithNightBlueTokens() {
        var bg = Color.Unspecified
        rule.setContent { CaminhosTheme(true) { bg = MaterialTheme.colorScheme.background } }
        rule.waitForIdle()
        assertEquals(Color(0xFF0C1320), bg)
    }

    @Test fun appRendersInDarkScheme() {
        rule.show(fake, dark = true)
        rule.await("Boas-vindas".uppercase())
    }

    // ---- 3.2 erro e nova tentativa

    private fun errorShows(kind: FailureKind, text: String) {
        var retried = 0
        rule.setContent { CaminhosTheme(false) { ErrorState(kind, onRetry = { retried++ }) } }
        rule.onNodeWithText(text).assertIsDisplayed()
        rule.onNodeWithText("Tentar de novo", substring = true).performClickAndCount()
        assertEquals(1, retried)
    }

    private fun androidx.compose.ui.test.SemanticsNodeInteraction.performClickAndCount() =
        performClick()

    @Test fun errorStateTooManyRequests() =
        errorShows(FailureKind.RateLimited, "Muitas tentativas em pouco tempo. Aguarde um instante e tente de novo.")

    @Test fun errorStateServer() = errorShows(FailureKind.Server, "O servidor teve um problema. Tente de novo em instantes.")

    @Test fun errorStateNoConnection() =
        errorShows(FailureKind.NoConnection, "Não foi possível conectar. Confira sua conexão e tente de novo.")

    @Test fun homeRetryRequestsAgain() {
        fake.reply("GET /api/v1/catalog", HttpStatusCode.InternalServerError, "{}")
        rule.show(fake)
        rule.await("O servidor teve um problema. Tente de novo em instantes.")
        val before = fake.count("GET /api/v1/catalog")
        fake.serve()
        rule.tap("Tentar de novo", substring = true)
        rule.await("TRILHAS")
        assertTrue(fake.count("GET /api/v1/catalog") > before)
    }

    // ---- 3.4 navegação

    @Test fun barOpensEachDestinationAndKeepsTheBar() {
        rule.show(fake)
        rule.await("TRILHAS")
        for ((tab, marker) in listOf("Busca" to "Digite ao menos 2 caracteres para buscar.", "Revisar" to "Para revisar", "Biblioteca" to "Linha do tempo", "Favoritos" to "Entre para guardar seus favoritos.")) {
            rule.onNode(hasText(tab) and isSelectable()).performClick()
            rule.await(marker)
            rule.missing("EM BREVE")
            for (item in listOf("Início", "Busca", "Revisar", "Biblioteca", "Favoritos")) {
                rule.onNode(hasText(item) and isSelectable()).assertIsDisplayed()
            }
        }
    }

    @Test fun backFromAnotherTabReturnsToHome() {
        rule.show(fake)
        rule.await("TRILHAS")
        rule.onNode(hasText("Busca") and isSelectable()).performClick()
        rule.await("Digite ao menos 2 caracteres para buscar.")
        rule.back()
        rule.await("TRILHAS")
    }

    // ---- 4 abertura e sessão

    @Test fun visitorOpensHomeNotTheForm() {
        rule.show(fake)
        rule.await("Boas-vindas".uppercase())
        rule.await("Entre para salvar seu progresso e ganhar XP.")
        rule.missing("NÍVEL", substring = true)
        assertEquals(0, fake.count("GET /api/v1/auth/me"))
    }

    @Test fun storedValidTokenRestoresSession() {
        fake.signedIn(progress(last = "b", done = "\"a\"", xp = 97))
        rule.show(fake)
        rule.await("NÍVEL", substring = true)
        rule.await("97/100 XP · falta 3")
        assertEquals("Bearer tok-1", fake.seen.first { it.url.encodedPath.endsWith("/auth/me") }.headers["Authorization"])
    }

    @Test fun rejectedTokenIsClearedAndAppShowsVisitorHome() {
        runBlocking { fake.tokens.save("velho") }
        fake.reply("GET /api/v1/auth/me", HttpStatusCode.Unauthorized, """{"error":"auth_required"}""")
        rule.show(fake)
        rule.await("Boas-vindas".uppercase())
        assertNull(fake.tokens.current)
    }

    @Test fun openingScreenShowsRetryWhenRestoreFails() {
        runBlocking { fake.tokens.save("tok-1") }
        fake.reply("GET /api/v1/auth/me", HttpStatusCode.InternalServerError, "{}")
        rule.show(fake)
        rule.await("Tentar de novo", substring = true)
        fake.reply("GET /api/v1/auth/me", HttpStatusCode.OK, account())
        fake.reply("GET /api/v1/progress", HttpStatusCode.OK, progress())
        rule.tap("Tentar de novo", substring = true)
        rule.await("NÍVEL", substring = true)
    }

    // ---- 5 entrar

    private fun openSignIn() {
        rule.show(fake)
        rule.tap("Entrar")
        rule.await("E-mail")
    }

    @Test fun wrongPasswordShowsMessageAndStoresNoToken() {
        fake.reply("POST /api/v1/auth/login", HttpStatusCode.Unauthorized, """{"error":"invalid_credentials"}""")
        openSignIn()
        rule.type("E-mail", "ana@example.com")
        rule.type("Senha", "errada-errada")
        rule.tap("Entrar →")
        rule.await("✕ E-mail ou senha incorretos.")
        assertNull(fake.tokens.current)
    }

    @Test fun signInSuccessStoresTokenAndReturnsToHome() {
        fake.reply("POST /api/v1/auth/login", HttpStatusCode.OK, account(token = true))
        fake.reply("GET /api/v1/progress", HttpStatusCode.OK, progress(xp = 10))
        fake.reply("GET /api/v1/favorites", HttpStatusCode.OK, """{"favorites":[{"kind":"lesson","id":"a","title":"Lição A","available":true,"addedAt":"2026-01-01T00:00:00Z","lessonPath":null}]}""")
        openSignIn()
        rule.type("E-mail", "ana@example.com")
        rule.type("Senha", "senha-correta-1")
        rule.tap("Entrar →")
        rule.await("NÍVEL", substring = true)
        assertEquals("tok-1", fake.tokens.current)
        assertEquals(1, fake.count("GET /api/v1/progress"))
        rule.await("1 favorito")
    }

    @Test fun signInTooManyAttempts() {
        fake.reply("POST /api/v1/auth/login", HttpStatusCode.TooManyRequests, "{}")
        openSignIn()
        rule.type("E-mail", "ana@example.com")
        rule.type("Senha", "qualquer-coisa")
        rule.tap("Entrar →")
        rule.await("✕ Muitas tentativas. Espere alguns minutos e tente de novo.")
    }

    @Test fun authFormIsLabelledAndTargetsAreAtLeast48dp() {
        openSignIn()
        rule.onNodeWithText("E-mail").assertHeightIsAtLeast(48.dp)
        rule.onNodeWithText("Senha").assertHeightIsAtLeast(48.dp)
        rule.onNodeWithText("Entrar →").assertHeightIsAtLeast(48.dp)
        rule.onNodeWithText("Criar conta").assertHeightIsAtLeast(48.dp)
    }

    // ---- 6 criar conta

    private fun openSignUp() {
        rule.show(fake)
        rule.tap("Criar conta")
        rule.await("Pelo menos 10 caracteres.")
    }

    @Test fun shortPasswordIsRefusedWithoutCallingTheServer() {
        openSignUp()
        rule.type("E-mail", "ana@example.com")
        rule.type("Senha", "curta")
        rule.tap("Criar conta →")
        rule.await("A senha precisa ter pelo menos 10 caracteres.", substring = true)
        assertEquals(0, fake.count("POST /api/v1/auth/register"))
    }

    @Test fun emailTakenShowsMessage() {
        fake.reply("POST /api/v1/auth/register", HttpStatusCode.Conflict, """{"error":"email_taken"}""")
        openSignUp()
        rule.type("E-mail", "ana@example.com")
        rule.type("Senha", "senha-bem-longa")
        rule.tap("Criar conta →")
        rule.await("Já existe uma conta com este e-mail. Tente entrar.", substring = true)
    }

    @Test fun signUpSuccessStoresToken() {
        fake.reply("POST /api/v1/auth/register", HttpStatusCode.Created, account(token = true))
        fake.reply("GET /api/v1/progress", HttpStatusCode.OK, progress())
        fake.reply("GET /api/v1/favorites", HttpStatusCode.OK, """{"favorites":[]}""")
        openSignUp()
        rule.type("E-mail", "ana@example.com")
        rule.type("Senha", "senha-bem-longa")
        rule.tap("Criar conta →")
        rule.await("NÍVEL", substring = true)
        assertEquals("tok-1", fake.tokens.current)
    }

    @Test fun linkSwitchesBetweenSignInAndSignUp() {
        openSignUp()
        rule.tap("Entrar")
        rule.await("Ainda não tem conta?")
        rule.back()
        rule.await("TRILHAS")
    }

    // ---- 7 início

    @Test fun visitorSeesWelcomeInviteAndTrailsWithoutFooter() {
        rule.show(fake)
        rule.await("TRILHAS")
        rule.await("Boas-vindas".uppercase())
        rule.await("Entre para salvar seu progresso e ganhar XP.")
        rule.await("Fundamentos")
        rule.await("0/2")
        rule.missing("para revisar", substring = true)
    }

    @Test fun learnerWithActivitySeesContinueLevelAndProgress() {
        fake.signedIn(progress(last = "b", done = "\"a\"", xp = 97))
        rule.show(fake)
        rule.await("CONTINUAR")
        rule.await("Lição B")
        rule.await("Fundamentos · Origens · Lição 2/2 · 4 min")
        rule.await("1/2 →")
        rule.await("0 lições para revisar")
    }

    @Test fun learnerWithNextLessonSeesProximaLicao() {
        fake.signedIn(progress(last = "a", done = "\"a\"", xp = 5))
        fake.serve()
        rule.show(fake)
        rule.await("PRÓXIMA LIÇÃO")
    }

    @Test fun learnerWithReviewsSeesReviewStrip() {
        fake.signedIn(
            progress(last = "b", done = "\"a\"", quizzes = """{"quizId":"q","lessonId":"a","state":"failed","bestCorrect":0,"bestTotal":2}"""),
        )
        rule.show(fake)
        rule.await("1 lição para revisar · Lição A (0/2)", substring = true)
        rule.tap("Revisar →")
        rule.await("Reprovado · melhor resultado 0/2")
    }

    @Test fun trailRowOpensTheTrailScreen() {
        rule.show(fake)
        rule.await("TRILHAS")
        rule.onAllNodesWithText("Fundamentos").onLast().performClick()
        rule.await("1 módulo · 2 lições.")
    }

    // ---- 8 conta

    @Test fun accountSignedOutOffersSignInAndSignUp() {
        rule.show(fake)
        rule.tap("Conta")
        rule.await("Você está navegando como visitante.")
        rule.await("Entrar →")
        rule.await("Criar conta")
    }

    @Test fun signOutClearsTokenEvenIfServerFailsAndReturnsToVisitorHome() {
        fake.signedIn()
        fake.reply("POST /api/v1/auth/logout", HttpStatusCode.InternalServerError, "{}")
        rule.show(fake)
        rule.await("NÍVEL", substring = true)
        rule.tap("Conta")
        rule.await("ana@example.com")
        rule.tap("Sair →")
        rule.await("Boas-vindas".uppercase())
        assertNull(fake.tokens.current)
        assertEquals(1, fake.count("POST /api/v1/auth/logout"))
    }

    @Test fun adminSeesTheLearnerExperience() {
        fake.signedIn(role = "admin")
        rule.show(fake)
        rule.tap("Conta")
        rule.await("ana@example.com")
        rule.missing("admin", substring = true)
        rule.missing("Admin", substring = true)
    }
}
