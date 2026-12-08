package com.caminhosdafe.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import com.caminhosdafe.app.theme.CaminhosTheme
import com.caminhosdafe.data.AesGcmCipher
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.TokenStore
import com.caminhosdafe.data.createApi
import com.caminhosdafe.data.keystoreKey
import io.ktor.client.engine.okhttp.OkHttp
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import okhttp3.Cache
import java.io.File

/** Montagem à mão (sem framework de DI): um repositório para o processo todo. */
class CaminhosApplication : android.app.Application() {
    val repository: AppRepository by lazy {
        val store = PreferenceDataStoreFactory.create(scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)) {
            File(filesDir, "session.preferences_pb")
        }
        val tokens = TokenStore(store, AesGcmCipher(::keystoreKey))
        // Cache HTTP leve: respeita os cabeçalhos do servidor, sem uso offline.
        val engine = OkHttp.create { config { cache(Cache(File(cacheDir, "http"), 10L * 1024 * 1024)) } }
        AppRepository(createApi(BuildConfig.API_URL, engine, tokens), tokens)
    }
}

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val repository = (applicationContext as CaminhosApplication).repository
        setContent { CaminhosTheme { CaminhosApp(repository) } }
    }
}
