package com.caminhosdafe.data

import com.caminhosdafe.api.apis.DefaultApi
import com.caminhosdafe.api.infrastructure.HttpResponse
import com.caminhosdafe.api.models.Credentials
import com.caminhosdafe.domain.Account
import com.caminhosdafe.domain.Catalog
import com.caminhosdafe.domain.Progress
import io.ktor.client.engine.HttpClientEngine
import io.ktor.client.plugins.DefaultRequest
import io.ktor.client.plugins.contentnegotiation.ContentNegotiation
import io.ktor.http.HttpHeaders
import io.ktor.serialization.kotlinx.json.json
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.serialization.json.Json

/** [status] é nulo quando nem chegou resposta (sem conexão). */
sealed interface Outcome<out T> {
    data class Ok<T>(val value: T) : Outcome<T>
    data class Failed(val status: Int?) : Outcome<Nothing>
}

sealed interface SessionState {
    data object Loading : SessionState
    data object SignedOut : SessionState
    data class SignedIn(val account: Account) : SessionState
}

/** Cliente gerado do contrato; campos desconhecidos são ignorados e o token vai em cada requisição. */
fun createApi(baseUrl: String, engine: HttpClientEngine, tokens: TokenStore) = DefaultApi(baseUrl, engine) { config ->
    config.install(ContentNegotiation) { json(Json { ignoreUnknownKeys = true }) }
    config.install(DefaultRequest) { tokens.current?.let { headers.append(HttpHeaders.Authorization, "Bearer $it") } }
}

class AppRepository(
    private val api: DefaultApi,
    private val tokens: TokenStore,
    private val retryDelayMs: Long = 1_000,
) {
    private val _session = MutableStateFlow<SessionState>(SessionState.Loading)
    val session: StateFlow<SessionState> = _session

    /** Restaura a sessão no início: sem token é visitante; 401 apaga o token. */
    suspend fun restore(): Outcome<Unit> {
        if (tokens.load() == null) {
            _session.value = SessionState.SignedOut
            return Outcome.Ok(Unit)
        }
        return call(RETRIES, api::getMe) { _session.value = SessionState.SignedIn(it.toDomain()) }
    }

    suspend fun signIn(email: String, password: String) = authenticate { api.loginLearner(Credentials(email, password)) }

    suspend fun signUp(email: String, password: String) = authenticate { api.registerLearner(Credentials(email, password)) }

    /** Sai mesmo se a chamada falhar (o token é descartado de qualquer jeito). */
    suspend fun signOut() {
        runCatching { api.logoutLearner() }
        tokens.clear()
        _session.value = SessionState.SignedOut
    }

    suspend fun catalog(): Outcome<Catalog> = call(RETRIES, api::getCatalog) { it.toDomain() }

    suspend fun progress(): Outcome<Progress> = call(RETRIES, api::getProgress) { it.toDomain() }

    suspend fun favoriteCount(): Outcome<Int> = call(RETRIES, api::listFavorites) { it.favorites.size }

    private suspend fun authenticate(request: suspend () -> HttpResponse<com.caminhosdafe.api.models.Account>): Outcome<Unit> {
        val outcome = call(0, request) { it }
        if (outcome is Outcome.Failed) return outcome
        val account = (outcome as Outcome.Ok).value
        // Sem token no corpo o app não consegue autenticar: trata como falha de servidor.
        val token = account.token ?: return Outcome.Failed(500)
        tokens.save(token)
        _session.value = SessionState.SignedIn(account.toDomain())
        return Outcome.Ok(Unit)
    }

    /** Sem repetir em 4xx; em 5xx e sem conexão repete até [retries] vezes (mesma regra da web). */
    private suspend fun <T : Any, R> call(retries: Int, block: suspend () -> HttpResponse<T>, map: suspend (T) -> R): Outcome<R> {
        var status: Int? = null
        for (attempt in 0..retries) {
            try {
                val response = block()
                if (response.success) return Outcome.Ok(map(response.body()))
                status = response.status
                if (status == 401) {
                    tokens.clear()
                    _session.value = SessionState.SignedOut
                }
                if (status < 500) return Outcome.Failed(status)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                status = null
            }
            if (attempt < retries) delay(retryDelayMs * (attempt + 1))
        }
        return Outcome.Failed(status)
    }

    private companion object {
        const val RETRIES = 2
    }
}
