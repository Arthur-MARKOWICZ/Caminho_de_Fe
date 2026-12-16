package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.caminhosdafe.app.R
import com.caminhosdafe.app.ui.LocalOpen
import com.caminhosdafe.app.ui.PrimaryButton
import com.caminhosdafe.app.ui.PrivacyLink
import com.caminhosdafe.app.ui.SecondaryButton
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.SessionState
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** Conta: e-mail e "Sair"; sem sessão, as entradas de entrar e criar conta. Sem atalho de admin. */
@Composable
fun AccountScreen(repo: AppRepository, onSignedOut: () -> Unit) {
    val open = LocalOpen.current
    val session by repo.session.collectAsStateWithLifecycle()
    val scope = rememberCoroutineScope()
    Column(Modifier.padding(24.dp), verticalArrangement = Arrangement.spacedBy(24.dp)) {
        Text(stringResource(R.string.account_title), style = MaterialTheme.typography.headlineLarge)
        when (val s = session) {
            is SessionState.SignedIn -> {
                Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Text(stringResource(R.string.account_email_label).uppercase(), style = MaterialTheme.typography.labelSmall)
                    Text(s.account.email, style = MaterialTheme.typography.bodyLarge)
                }
                PrimaryButton(stringResource(R.string.sign_out), { scope.launch { repo.signOut(); withContext(Dispatchers.Main) { onSignedOut() } } })
            }
            else -> {
                Text(stringResource(R.string.account_signed_out_lead), style = MaterialTheme.typography.bodyMedium)
                PrimaryButton(stringResource(R.string.sign_in), { open("/entrar") })
                SecondaryButton(stringResource(R.string.sign_up), { open("/criar-conta") })
            }
        }
        PrivacyLink()
    }
}
