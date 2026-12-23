package com.caminhosdafe.data

import com.caminhosdafe.api.apis.DefaultApi
import com.caminhosdafe.api.infrastructure.HttpResponse
import com.caminhosdafe.api.models.Credentials
import com.caminhosdafe.domain.Account
import com.caminhosdafe.api.models.QuizAnswer
import com.caminhosdafe.api.models.QuizAttemptSubmission
import com.caminhosdafe.api.models.ReportSubmission
import com.caminhosdafe.domain.*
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

    /** Sobe a cada mudança de progresso ou de favoritos; telas que mostram isso recarregam ao ver o número mudar. */
    private val _revision = MutableStateFlow(0)
    val revision: StateFlow<Int> = _revision

    private suspend fun <R> Outcome<R>.refreshing(): Outcome<R> = also { if (it is Outcome.Ok) _revision.value++ }

    suspend fun lesson(id: String): Outcome<LessonContent> = call(RETRIES, { api.getLesson(id) }) { it.toDomain() }

    suspend fun quiz(id: String): Outcome<Quiz> = call(RETRIES, { api.getQuiz(id) }) { it.toDomain() }

    /** Envia todas as respostas de uma vez; sem sessão a tentativa é corrigida mas não salva. */
    suspend fun submitAttempt(quizId: String, answers: List<Pair<String, String>>): Outcome<AttemptResult> =
        call(0, { api.submitQuizAttempt(quizId, QuizAttemptSubmission(answers.map { QuizAnswer(it.first, it.second) })) }) { it.toDomain() }.refreshing()

    /** 409 quer dizer que a lição só se conclui pelo quiz. */
    suspend fun completeLesson(id: String): Outcome<Unit> = callNoBody(0) { api.completeLesson(id) }.refreshing()

    suspend fun putActivity(path: ActivityPath): Outcome<Unit> =
        callNoBody(0) { api.putActivity(com.caminhosdafe.api.models.ActivityPath(path.trailId, path.courseId, path.moduleId, path.lessonId)) }.refreshing()

    suspend fun search(query: String): Outcome<SearchResults> = call(RETRIES, { api.searchContent(query) }) { it.toDomain() }

    suspend fun library(): Outcome<Library> = call(RETRIES, api::getLibrary) { it.toDomain() }

    suspend fun libraryEntry(id: String): Outcome<LibraryEntry> = call(RETRIES, { api.getLibraryEntry(id) }) { it.toDomain() }

    suspend fun prayers(): Outcome<List<PrayerItem>> = call(RETRIES, api::getPrayers) { it.toDomain() }

    suspend fun prayer(id: String): Outcome<Prayer> = call(RETRIES, { api.getPrayer(id) }) { it.toDomain() }

    suspend fun saints(): Outcome<List<SaintItem>> = call(RETRIES, api::getSaints) { it.toDomain() }

    suspend fun saint(id: String): Outcome<Saint> = call(RETRIES, { api.getSaint(id) }) { it.toDomain() }

    suspend fun sins(): Outcome<List<SinItem>> = call(RETRIES, api::getSins) { it.toDomain() }

    suspend fun sin(id: String): Outcome<Sin> = call(RETRIES, { api.getSin(id) }) { it.toDomain() }

    suspend fun virtues(): Outcome<List<VirtueItem>> = call(RETRIES, api::getVirtues) { it.toDomain() }

    suspend fun virtue(id: String): Outcome<Virtue> = call(RETRIES, { api.getVirtue(id) }) { it.toDomain() }

    suspend fun devotions(): Outcome<List<DevotionItem>> = call(RETRIES, api::getDevotions) { it.toDomain() }

    suspend fun devotion(id: String): Outcome<Devotion> = call(RETRIES, { api.getDevotion(id) }) { it.toDomain() }

    suspend fun glossary(): Outcome<List<GlossaryTerm>> = call(RETRIES, api::getGlossary) { it.toDomain() }

    suspend fun timeline(): Outcome<List<TimelineItem>> = call(RETRIES, api::getTimeline) { it.toDomain() }

    suspend fun timelineEvent(id: String): Outcome<TimelineEvent> = call(RETRIES, { api.getTimelineEvent(id) }) { it.toDomain() }

    suspend fun favorites(): Outcome<List<Favorite>> = call(RETRIES, api::listFavorites) { r -> r.favorites.map { it.toDomain() } }

    suspend fun addFavorite(kind: FavoriteKind, id: String): Outcome<Unit> = callNoBody(0) { api.addFavorite(kind.toDto(), id) }.refreshing()

    suspend fun removeFavorite(kind: FavoriteKind, id: String): Outcome<Unit> = callNoBody(0) { api.removeFavorite(kind.toDto(), id) }.refreshing()

    /** Vale para visitantes também; 400 e 404 chegam em [Outcome.Failed.status] para a tela explicar. */
    suspend fun report(kind: ReportKind, id: String, problem: ReportProblem, body: String, email: String?): Outcome<Unit> =
        callNoBody(0) { api.submitReport(ReportSubmission(kind.toDto(), id, problem.toDto(), body, email?.takeIf { it.isNotBlank() })) }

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
    private suspend fun <T : Any, R> call(retries: Int, block: suspend () -> HttpResponse<T>, map: suspend (T) -> R): Outcome<R> =
        request(retries, block) { map(it.body()) }

    /** Respostas sem corpo (204): não lê o corpo. */
    private suspend fun callNoBody(retries: Int, block: suspend () -> HttpResponse<Unit>): Outcome<Unit> =
        request(retries, block) { }

    private suspend fun <T : Any, R> request(retries: Int, block: suspend () -> HttpResponse<T>, read: suspend (HttpResponse<T>) -> R): Outcome<R> {
        var status: Int? = null
        for (attempt in 0..retries) {
            try {
                val response = block()
                if (response.success) return Outcome.Ok(read(response))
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
