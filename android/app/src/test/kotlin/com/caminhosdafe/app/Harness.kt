package com.caminhosdafe.app

import androidx.activity.ComponentActivity
import androidx.compose.ui.test.junit4.AndroidComposeTestRule
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextInput
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import com.caminhosdafe.app.theme.CaminhosTheme
import com.caminhosdafe.data.AesGcmCipher
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.TokenStore
import com.caminhosdafe.data.createApi
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.client.request.HttpRequestData
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.headersOf
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking
import org.junit.rules.TemporaryFolder
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArrayList
import javax.crypto.KeyGenerator

typealias Rule = AndroidComposeTestRule<*, ComponentActivity>

val OK = HttpStatusCode.OK

const val CATALOG = """{"trails":[{"id":"t1","title":"Fundamentos","courses":[{"id":"c1","title":"Fundamentos","modules":[
 {"id":"m1","title":"Origens","lessons":[{"id":"a","title":"Lição A","readingMinutes":5,"hasQuiz":true},{"id":"b","title":"Lição B","readingMinutes":4,"hasQuiz":false}]}]}]}]}"""

fun progress(last: String? = null, done: String = "", quizzes: String = "", xp: Int = 0) = """{"completedLessonIds":[${done}],
 "lastActivity":${last?.let { """{"trailId":"t1","courseId":"c1","moduleId":"m1","lessonId":"$it"}""" } ?: "null"},
 "trails":[],"quizzes":[$quizzes],"xp":{"total":$xp,"level":1,"levelStart":0,"nextLevelAt":100}}"""

fun account(role: String = "learner", token: Boolean = false) =
    """{"id":"1","email":"ana@example.com","role":"$role"${if (token) ""","token":"tok-1"""" else ""}}"""

/** API falsa: respostas por "MÉTODO /caminho"; o que não tem resposta dá 404. */
class Fake(tmp: TemporaryFolder) {
    val seen = CopyOnWriteArrayList<HttpRequestData>()
    val replies = ConcurrentHashMap<String, () -> Pair<HttpStatusCode, String>>()
    private val key = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()
    val tokens = TokenStore(
        PreferenceDataStoreFactory.create(scope = CoroutineScope(Dispatchers.IO)) { tmp.newFolder().resolve("t.preferences_pb") },
        AesGcmCipher { key },
    )
    private val engine = MockEngine { request ->
        seen += request
        val (code, body) = replies["${request.method.value} ${request.url.encodedPath}"]?.invoke() ?: (HttpStatusCode.NotFound to "{}")
        respond(body, code, headersOf(HttpHeaders.ContentType, "application/json"))
    }
    val repo = AppRepository(createApi("http://x", engine, tokens), tokens, retryDelayMs = 0)

    fun reply(call: String, code: HttpStatusCode, body: String) { replies[call] = { code to body } }
    fun count(call: String) = seen.count { "${it.method.value} ${it.url.encodedPath}" == call }

    /** Visitante com catálogo; aprendiz entra com [signedIn]. */
    fun serve(catalog: String = CATALOG) = reply("GET /api/v1/catalog", OK, catalog)
    fun signedIn(progress: String = progress(), role: String = "learner") {
        runBlocking { tokens.save("tok-1") }
        reply("GET /api/v1/auth/me", OK, account(role))
        reply("GET /api/v1/progress", OK, progress)
        reply("GET /api/v1/favorites", OK, """{"favorites":[]}""")
    }
}

fun newRule() = createAndroidComposeRule<ComponentActivity>()

fun Rule.show(fake: Fake, dark: Boolean = false) = setContent { CaminhosTheme(dark) { CaminhosApp(fake.repo) } }

fun Rule.await(text: String, substring: Boolean = false) =
    waitUntil(4_000) { onAllNodesWithText(text, substring).fetchSemanticsNodes().isNotEmpty() }

fun Rule.tap(text: String, substring: Boolean = false) { await(text, substring); onNodeWithText(text, substring).performClick() }

fun Rule.type(label: String, value: String) { onNodeWithText(label).performTextInput(value) }

fun Rule.missing(text: String, substring: Boolean = false) =
    onAllNodesWithText(text, substring).assertCountEquals(0)

fun Rule.back() = runOnIdle { activity.onBackPressedDispatcher.onBackPressed() }
