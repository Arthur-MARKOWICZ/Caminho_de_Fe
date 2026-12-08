package com.caminhosdafe.data

import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import kotlinx.coroutines.flow.first
import java.security.KeyStore
import java.util.Base64
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/** AES-GCM com IV aleatório por valor; a chave vem de [key] (o Keystore do Android em produção). */
class AesGcmCipher(private val key: () -> SecretKey) {
    fun encrypt(plain: String): String {
        val cipher = Cipher.getInstance(TRANSFORM).apply { init(Cipher.ENCRYPT_MODE, key()) }
        return Base64.getEncoder().encodeToString(cipher.iv + cipher.doFinal(plain.toByteArray()))
    }

    /** Devolve null se o valor foi alterado ou a chave mudou. */
    fun decrypt(stored: String): String? = runCatching {
        val raw = Base64.getDecoder().decode(stored)
        val cipher = Cipher.getInstance(TRANSFORM)
            .apply { init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(TAG_BITS, raw, 0, IV_BYTES)) }
        String(cipher.doFinal(raw, IV_BYTES, raw.size - IV_BYTES))
    }.getOrNull()

    private companion object {
        const val TRANSFORM = "AES/GCM/NoPadding"
        const val TAG_BITS = 128
        const val IV_BYTES = 12
    }
}

/** Chave AES-256 guardada no Android Keystore (criada no primeiro uso, nunca sai do cofre). */
fun keystoreKey(alias: String = "session_token_key"): SecretKey {
    val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
    (ks.getKey(alias, null) as? SecretKey)?.let { return it }
    val spec = KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
        .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
        .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
        .setKeySize(256)
        .build()
    return KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore").apply { init(spec) }.generateKey()
}

/** Token da sessão: cifrado no DataStore, copiado na memória para o cabeçalho de cada requisição. */
class TokenStore(private val store: DataStore<Preferences>, private val cipher: AesGcmCipher) {
    @Volatile
    var current: String? = null
        private set

    suspend fun load(): String? {
        current = store.data.first()[KEY]?.let(cipher::decrypt)
        if (current == null) clear()
        return current
    }

    suspend fun save(token: String) {
        store.edit { it[KEY] = cipher.encrypt(token) }
        current = token
    }

    suspend fun clear() {
        current = null
        store.edit { it.remove(KEY) }
    }

    private companion object {
        val KEY = stringPreferencesKey("session_token")
    }
}
