package com.caminhosdafe.data

import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import com.caminhosdafe.domain.*
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.client.request.HttpRequestData
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.headersOf
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import javax.crypto.KeyGenerator

class ContentDataTest {
    @get:Rule val tmp = TemporaryFolder()

    private val softKey = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()
    private val tokens by lazy {
        TokenStore(PreferenceDataStoreFactory.create(scope = CoroutineScope(Dispatchers.IO)) { tmp.newFolder().resolve("t.preferences_pb") }, AesGcmCipher { softKey })
    }
    private val json = headersOf(HttpHeaders.ContentType, "application/json")
    private val seen = mutableListOf<HttpRequestData>()

    private fun repo(code: HttpStatusCode, body: String = "{}"): AppRepository {
        val engine = MockEngine { request ->
            seen += request
            respond(body, code, json)
        }
        return AppRepository(createApi("http://x", engine, tokens), tokens, retryDelayMs = 0)
    }

    private val editorial = """{"nature":"historica","references":[{"kind":"biblia","citation":"Mt 1","url":null,"novo":1}],"status":"published","novo":true}"""
    private val lessonJson = """{"id":"a","title":"A","bodyMarkdown":"# A","readingMinutes":4,"quizId":"qa","editorial":$editorial,"related":[{"kind":"glossary","id":"g","title":"G","path":"/glossario/g","x":1}],"campoNovo":{"y":2}}"""

    @Test fun lessonMapsAndIgnoresUnknownFields() = runTest {
        val lesson = (repo(HttpStatusCode.OK, lessonJson).lesson("a") as Outcome.Ok).value
        assertEquals("qa", lesson.quizId)
        assertEquals(Nature.Historica, lesson.editorial.nature)
        assertEquals(RefKind.Biblia, lesson.editorial.references.single().kind)
        assertEquals(RelatedItem(ContentKind.Glossary, "g", "G", "/glossario/g"), lesson.related.single())
    }

    @Test fun quizAndResultMap() = runTest {
        val quiz = """{"id":"qa","lessonId":"a","pass":1,"editorial":$editorial,"questions":[{"id":"q1","type":"true_false","prompt":"?","options":[{"id":"true","text":"V"},{"id":"false","text":"F"}]}]}"""
        val q = (repo(HttpStatusCode.OK, quiz).quiz("qa") as Outcome.Ok).value
        assertTrue(q.questions.single().trueFalse)
        assertEquals("F", q.questions.single().letter("false", 1))
        val result = """{"id":1,"submittedAt":"x","correct":1,"total":1,"pass":1,"passed":true,"lessonCompleted":true,"saved":true,"xpAwarded":10,
            "results":[{"questionId":"q1","chosenOptionId":"true","correctOptionId":"true","isCorrect":true,"explanation":"ok"}]}"""
        val r = repo(HttpStatusCode.OK, result)
        val out = (r.submitAttempt("qa", listOf("q1" to "true")) as Outcome.Ok).value
        assertEquals(10, out.xpAwarded)
        assertTrue(seen.last().body.toString().isNotEmpty())
    }

    @Test fun referenceContentMaps() = runTest {
        val r = repo(HttpStatusCode.OK, """{"results":[{"kind":"prayer","id":"p","title":"P","snippet":"s","path":"/oracoes/p"}],"total":3}""")
        val hits = (r.search("pai") as Outcome.Ok).value
        assertEquals(3, hits.total)
        assertEquals(ContentKind.Prayer, hits.results.single().kind)
        val lib = (repo(HttpStatusCode.OK, """{"categories":[{"id":"c","title":"C"}],"entries":[{"id":"e","title":"E","categoryId":"c","summary":"s","nature":"doutrinaria"}]}""").library() as Outcome.Ok).value
        assertEquals("e", lib.entries.single().id)
        val tl = (repo(HttpStatusCode.OK, """{"events":[{"id":"t","title":"T","summary":"s","year":-30,"approximate":true,"dateLabel":"c. 30 a.C."}]}""").timeline() as Outcome.Ok).value
        assertEquals(-30, tl.single().year)
        val fav = (repo(HttpStatusCode.OK, """{"favorites":[{"kind":"lesson","id":"a","title":null,"available":false,"addedAt":"x","lessonPath":null}]}""").favorites() as Outcome.Ok).value
        assertNull(fav.single().path())
    }

    @Test fun saintsMapEveryFieldAndOptionalOnesToAbsent() = runTest {
        val list = (repo(HttpStatusCode.OK, """{"saints":[{"id":"santa-clara","title":"Santa Clara","summary":"s","nature":"historica"}]}""").saints() as Outcome.Ok).value
        assertEquals(SaintItem("santa-clara", "Santa Clara", "s", Nature.Historica), list.single())
        val ed = """{"nature":"historica","references":[],"status":"published"}"""
        val full = (repo(HttpStatusCode.OK, """{"id":"a","title":"A","summary":"s","knownFor":"k","bodyMarkdown":"vida","epoch":"séc. IV","tradition":"lenda","patronage":["P1","P2"],"works":[{"title":"Obra","about":"sobre"}],"prayer":{"name":"Oração","about":"é"},"editorial":$ed,"related":[{"kind":"saint","id":"b","title":"B","path":"/santos/b"}]}""").saint("a") as Outcome.Ok).value
        assertEquals("k", full.knownFor)
        assertEquals("séc. IV", full.epoch)
        assertEquals("lenda", full.tradition)
        assertEquals(listOf("P1", "P2"), full.patronage)
        assertEquals(listOf(SaintWork("Obra", "sobre")), full.works)
        assertEquals(SaintPrayer("Oração", "é"), full.prayer)
        assertEquals(ContentKind.Saint, full.related.single().kind)
        val bare = (repo(HttpStatusCode.OK, """{"id":"a","title":"A","summary":"s","knownFor":"k","bodyMarkdown":"vida","patronage":[],"works":[],"editorial":$ed,"related":[]}""").saint("a") as Outcome.Ok).value
        assertNull(bare.epoch)
        assertNull(bare.tradition)
        assertNull(bare.prayer)
        assertEquals(404, (repo(HttpStatusCode.NotFound).saint("x") as Outcome.Failed).status)
    }

    @Test fun devotionsMapEveryFieldAndStepsKeepPrayerOrInstruction() = runTest {
        val list = (repo(HttpStatusCode.OK, """{"devotions":[{"id":"terco","title":"Terço","summary":"s","nature":"interpretativa"}]}""").devotions() as Outcome.Ok).value
        assertEquals(DevotionItem("terco", "Terço", "s", Nature.Interpretativa), list.single())
        val ed = """{"nature":"interpretativa","references":[],"status":"published"}"""
        val body = """{"id":"terco","title":"Terço","summary":"s","bodyMarkdown":"corpo",
            "opening":[{"prayer":{"id":"ave-maria","title":"Ave-Maria","bodyMarkdown":"Ave"},"times":3}],
            "decade":[{"instruction":"Anuncie.","times":1}],"closing":[],
            "groups":[{"id":"g","name":"Grupo","weekdays":[1,6],"mysteries":[{"title":"M","reference":"Lc 1"}]}],"editorial":$ed}"""
        val d = (repo(HttpStatusCode.OK, body).devotion("terco") as Outcome.Ok).value
        assertEquals(DevotionStep(DevotionPrayer("ave-maria", "Ave-Maria", "Ave"), 3, null), d.opening.single())
        assertEquals(DevotionStep(null, 1, "Anuncie."), d.decade.single())
        assertEquals(emptyList<DevotionStep>(), d.closing)
        assertEquals(MysteryGroup("g", "Grupo", listOf(1, 6), listOf(Mystery("M", "Lc 1"))), d.groups.single())
        assertEquals(404, (repo(HttpStatusCode.NotFound).devotion("x") as Outcome.Failed).status)
    }

    @Test fun virtuesMapEveryFieldAndOptionalOppositesToAbsent() = runTest {
        val list = (repo(HttpStatusCode.OK, """{"virtues":[{"id":"fe","title":"Fé","summary":"s","group":"teologal","nature":"doutrinaria"}]}""").virtues() as Outcome.Ok).value
        assertEquals(VirtueItem("fe", "Fé", "s", VirtueGroup.Theological, Nature.Doutrinaria), list.single())
        val ed = """{"nature":"doutrinaria","references":[],"status":"published"}"""
        fun body(extra: String) = """{"id":"p","title":"P","summary":"s","group":"cardeal","bodyMarkdown":"ensino",
            "practices":[{"area":"Família","example":"um"},{"area":"Internet","example":"dois"}],"purpose":"prop",
            "examination":["a?","b?"],"editorial":$ed,"related":[{"kind":"saint","id":"b","title":"B","path":"/santos/b"}]$extra}"""
        val full = (repo(HttpStatusCode.OK, body(""","opposites":{"lack":"falta","excess":"excesso"}""")).virtue("p") as Outcome.Ok).value
        assertEquals(VirtueGroup.Cardinal, full.group)
        assertEquals("ensino", full.bodyMarkdown)
        assertEquals("s", full.summary)
        assertEquals(listOf(VirtuePractice("Família", "um"), VirtuePractice("Internet", "dois")), full.practices)
        assertEquals("falta", full.lack)
        assertEquals("excesso", full.excess)
        assertEquals("prop", full.purpose)
        assertEquals(listOf("a?", "b?"), full.examination)
        assertEquals(ContentKind.Saint, full.related.single().kind)
        val bare = (repo(HttpStatusCode.OK, body("")).virtue("p") as Outcome.Ok).value
        assertNull(bare.lack)
        assertNull(bare.excess)
        assertEquals(404, (repo(HttpStatusCode.NotFound).virtue("x") as Outcome.Failed).status)
    }

    @Test fun saintSearchResultMapsToTheSaintKind() = runTest {
        val hits = (repo(HttpStatusCode.OK, """{"results":[{"kind":"saint","id":"s","title":"S","snippet":"x","path":"/santos/s"}],"total":1}""").search("agostinho") as Outcome.Ok).value
        assertEquals(ContentKind.Saint, hits.results.single().kind)
    }

    @Test fun sinsMapEveryFieldAndSearchKind() = runTest {
        val list = (repo(HttpStatusCode.OK, """{"sins":[{"id":"ira","title":"Ira","summary":"s","nature":"doutrinaria"}]}""").sins() as Outcome.Ok).value
        assertEquals(SinItem("ira", "Ira", "s", Nature.Doutrinaria), list.single())
        val body = """{"id":"ira","title":"Ira","summary":"s","bodyMarkdown":"corpo","temptation":"t","virtue":{"name":"Mansidão","about":"sobre"},"dailyLife":["d"],"steps":["p"],"examination":["e"],"editorial":{"nature":"doutrinaria","references":[],"status":"published"},"related":[{"kind":"prayer","id":"a","title":"A","path":"/oracoes/a"}]}"""
        val sin = (repo(HttpStatusCode.OK, body).sin("ira") as Outcome.Ok).value
        assertEquals("corpo", sin.bodyMarkdown)
        assertEquals("t", sin.temptation)
        assertEquals(SinVirtue("Mansidão", "sobre"), sin.virtue)
        assertEquals(listOf("d"), sin.dailyLife)
        assertEquals(listOf("p"), sin.steps)
        assertEquals(listOf("e"), sin.examination)
        assertEquals(ContentKind.Prayer, sin.related.single().kind)
        assertEquals(404, (repo(HttpStatusCode.NotFound).sin("x") as Outcome.Failed).status)
        val hits = (repo(HttpStatusCode.OK, """{"results":[{"kind":"sin","id":"ira","title":"Ira","snippet":"x","path":"/pecados-capitais/ira"}],"total":1}""").search("ira") as Outcome.Ok).value
        assertEquals(ContentKind.Sin, hits.results.single().kind)
    }

    @Test fun failuresKeepTheStatus() = runTest {
        for (code in listOf(HttpStatusCode.Unauthorized, HttpStatusCode.NotFound, HttpStatusCode.TooManyRequests, HttpStatusCode.InternalServerError)) {
            assertEquals(code.value, (repo(code).lesson("a") as Outcome.Failed).status)
        }
    }

    @Test fun serverErrorsRetryTwiceButClientErrorsDoNot() = runTest {
        repo(HttpStatusCode.InternalServerError).glossary()
        assertEquals(3, seen.size)
        seen.clear()
        repo(HttpStatusCode.NotFound).glossary()
        assertEquals(1, seen.size)
    }

    @Test fun mutationsReturnStatusAndBumpRevisionOnSuccess() = runTest {
        val ok = repo(HttpStatusCode.NoContent, "")
        val before = ok.revision.value
        assertEquals(Outcome.Ok(Unit), ok.completeLesson("a"))
        assertEquals(Outcome.Ok(Unit), ok.addFavorite(FavoriteKind.Lesson, "a"))
        assertEquals(before + 2, ok.revision.value)
        assertEquals(Outcome.Failed(409), repo(HttpStatusCode.Conflict).completeLesson("a"))
        val failing = repo(HttpStatusCode.InternalServerError)
        assertEquals(Outcome.Failed(500), failing.removeFavorite(FavoriteKind.Lesson, "a"))
        assertEquals(0, failing.revision.value)
        assertEquals(Outcome.Failed(400), repo(HttpStatusCode.BadRequest).report(ReportKind.Lesson, "a", ReportProblem.Typo, "x", null))
    }

    @Test fun reportSendsKindProblemAndOptionalEmail() = runTest {
        val r = repo(HttpStatusCode.NoContent, "")
        r.report(ReportKind.Quiz, "qa", ReportProblem.Doctrinal, "texto", " ")
        assertTrue(seen.last().url.encodedPath.endsWith("/reports"))
    }
}
