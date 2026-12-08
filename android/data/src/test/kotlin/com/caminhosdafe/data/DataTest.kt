package com.caminhosdafe.data

import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import androidx.datastore.preferences.core.stringPreferencesKey
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.client.engine.mock.respondError
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.headersOf
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import javax.crypto.KeyGenerator

class DataTest {
    @get:Rule val tmp = TemporaryFolder()

    private val softKey = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()
    private val dataStore by lazy {
        PreferenceDataStoreFactory.create(scope = CoroutineScope(Dispatchers.IO)) { tmp.newFile("t.preferences_pb").also { it.delete() } }
    }
    private val tokens by lazy { TokenStore(dataStore, AesGcmCipher { softKey }) }
    private val json = headersOf(HttpHeaders.ContentType, "application/json")

    private fun repo(vararg replies: Pair<HttpStatusCode, String>, seen: MutableList<io.ktor.client.request.HttpRequestData> = mutableListOf()): AppRepository {
        var n = 0
        val engine = MockEngine { request ->
            seen += request
            val (code, body) = replies[minOf(n++, replies.size - 1)]
            respond(body, code, json)
        }
        return AppRepository(createApi("http://x", engine, tokens), tokens, retryDelayMs = 0)
    }

    private val account = """{"id":"1","email":"a@b.c","role":"learner","token":"tok-1","campoNovo":{"x":1}}"""

    @Test fun parsesResponseWithUnknownField() = runTest {
        val r = repo(HttpStatusCode.OK to """{"trails":[{"id":"t","title":"T","courses":[],"extra":true}],"novo":1}""")
        val out = r.catalog() as Outcome.Ok
        assertEquals("T", out.value.trails.single().title)
    }

    @Test fun tokenIsStoredEncryptedAndRestored() = runTest {
        tokens.save("segredo-123")
        val raw = dataStore.data.first()[stringPreferencesKey("session_token")]!!
        assertFalse(raw.contains("segredo-123"))
        val again = TokenStore(dataStore, AesGcmCipher { softKey })
        assertEquals("segredo-123", again.load())
        tokens.clear()
        assertNull(TokenStore(dataStore, AesGcmCipher { softKey }).load())
    }

    @Test fun tamperedStoredValueIsDropped() = runTest {
        dataStore.updateData { it.toMutablePreferences().apply { set(stringPreferencesKey("session_token"), "lixo") } }
        assertNull(tokens.load())
    }

    @Test fun signInStoresTokenAndSendsBearerAfterwards() = runTest {
        val seen = mutableListOf<io.ktor.client.request.HttpRequestData>()
        val r = repo(HttpStatusCode.OK to account, HttpStatusCode.OK to """{"trails":[]}""", seen = seen)
        assertTrue(r.signIn("a@b.c", "senha-longa-1") is Outcome.Ok)
        assertEquals("tok-1", tokens.current)
        assertTrue(r.session.value is SessionState.SignedIn)
        r.catalog()
        assertNull(seen[0].headers[HttpHeaders.Authorization])
        assertEquals("Bearer tok-1", seen[1].headers[HttpHeaders.Authorization])
    }

    @Test fun wrongPasswordDoesNotStoreToken() = runTest {
        val r = repo(HttpStatusCode.Unauthorized to """{"error":"invalid_credentials"}""")
        assertEquals(Outcome.Failed(401), r.signIn("a@b.c", "x"))
        assertNull(tokens.current)
    }

    @Test fun unauthorizedClearsTheToken() = runTest {
        tokens.save("velho")
        val r = repo(HttpStatusCode.Unauthorized to """{"error":"auth_required"}""")
        assertEquals(Outcome.Failed(401), r.progress())
        assertNull(tokens.current)
        assertEquals(SessionState.SignedOut, r.session.value)
    }

    @Test fun restoreWithoutTokenIsVisitor() = runTest {
        val r = repo(HttpStatusCode.OK to "{}")
        assertEquals(Outcome.Ok(Unit), r.restore())
        assertEquals(SessionState.SignedOut, r.session.value)
    }

    @Test fun restoreWithStoredTokenSignsIn() = runTest {
        tokens.save("tok-1")
        val r = repo(HttpStatusCode.OK to """{"id":"1","email":"a@b.c","role":"learner"}""")
        r.restore()
        assertEquals(SessionState.SignedIn(com.caminhosdafe.domain.Account("1", "a@b.c")), r.session.value)
    }

    @Test fun doesNotRetry4xxButRetries5xxTwice() = runTest {
        val seen = mutableListOf<io.ktor.client.request.HttpRequestData>()
        assertEquals(Outcome.Failed(429), repo(HttpStatusCode.TooManyRequests to "{}", seen = seen).catalog())
        assertEquals(1, seen.size)
        seen.clear()
        assertEquals(Outcome.Failed(500), repo(HttpStatusCode.InternalServerError to "{}", seen = seen).catalog())
        assertEquals(3, seen.size)
    }

    @Test fun networkFailureHasNoStatus() = runTest {
        val engine = MockEngine { throw java.io.IOException("sem rede") }
        val r = AppRepository(createApi("http://x", engine, tokens), tokens, 0)
        assertEquals(Outcome.Failed(null), r.catalog())
    }

    @Test fun signOutClearsTokenEvenWhenCallFails() = runTest {
        tokens.save("tok-1")
        val engine = MockEngine { respondError(HttpStatusCode.InternalServerError) }
        val r = AppRepository(createApi("http://x", engine, tokens), tokens, 0)
        r.signOut()
        assertNull(tokens.current)
        assertEquals(SessionState.SignedOut, r.session.value)
    }
}
