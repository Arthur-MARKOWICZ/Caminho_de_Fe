package com.caminhosdafe.app.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import com.caminhosdafe.app.R
import com.caminhosdafe.app.theme.MinTarget
import com.caminhosdafe.app.ui.ActionLink
import com.caminhosdafe.app.ui.PrimaryButton
import com.caminhosdafe.data.AppRepository
import com.caminhosdafe.data.Outcome
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

const val MIN_PASSWORD = 10

enum class AuthMode { SignIn, SignUp }

/** Entrar / Criar conta: mesmo formulário e as mesmas mensagens da web (AuthPage.tsx). */
@Composable
fun AuthScreen(mode: AuthMode, repo: AppRepository, onDone: () -> Unit, onOther: () -> Unit) {
    val scope = rememberCoroutineScope()
    var email by rememberSaveable { mutableStateOf("") }
    var password by rememberSaveable { mutableStateOf("") }
    var error by rememberSaveable { mutableStateOf<Int?>(null) } // id de string
    var busy by remember { mutableStateOf(false) }
    val signUp = mode == AuthMode.SignUp

    fun submit() {
        if (signUp && password.length < MIN_PASSWORD) {
            error = R.string.auth_password_short
            return
        }
        error = null
        busy = true
        scope.launch {
            val result = if (signUp) repo.signUp(email.trim(), password) else repo.signIn(email.trim(), password)
            busy = false
            when (result) {
                is Outcome.Ok -> withContext(Dispatchers.Main) { onDone() }
                is Outcome.Failed -> error = errorFor(signUp, result.status)
            }
        }
    }

    Column(
        Modifier.verticalScroll(rememberScrollState()).padding(24.dp),
        verticalArrangement = Arrangement.spacedBy(24.dp),
    ) {
        Text(stringResource(if (signUp) R.string.sign_up else R.string.sign_in), style = MaterialTheme.typography.headlineLarge)
        Text(
            stringResource(if (signUp) R.string.sign_up_lead else R.string.sign_in_lead),
            style = MaterialTheme.typography.bodyMedium,
        )
        Field(R.string.field_email, email, { email = it }, KeyboardType.Email)
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Field(R.string.field_password, password, { password = it }, KeyboardType.Password, hidden = true)
            if (signUp) {
                Text(
                    stringResource(R.string.password_hint, MIN_PASSWORD),
                    style = MaterialTheme.typography.labelLarge,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
        error?.let {
            Text(
                stringResource(R.string.auth_error_prefix, stringResource(it, MIN_PASSWORD)),
                Modifier.semantics { liveRegion = LiveRegionMode.Assertive },
                style = MaterialTheme.typography.labelLarge,
            )
        }
        PrimaryButton(stringResource(if (signUp) R.string.sign_up else R.string.sign_in), ::submit, enabled = !busy)
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                stringResource(if (signUp) R.string.have_account else R.string.no_account_yet),
                style = MaterialTheme.typography.labelLarge,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            ActionLink(stringResource(if (signUp) R.string.sign_in else R.string.sign_up), onOther)
        }
    }
}

private fun errorFor(signUp: Boolean, status: Int?): Int = when {
    status == 429 -> R.string.auth_rate_limited
    !signUp && status == 401 -> R.string.auth_wrong_credentials
    signUp && status == 409 -> R.string.auth_email_taken
    signUp && status == 400 -> R.string.auth_bad_input
    else -> R.string.auth_generic_error
}

@Composable
private fun Field(label: Int, value: String, onChange: (String) -> Unit, type: KeyboardType, hidden: Boolean = false) {
    OutlinedTextField(
        value, onChange,
        Modifier.fillMaxWidth().heightIn(min = MinTarget),
        label = { Text(stringResource(label), style = MaterialTheme.typography.labelSmall) },
        singleLine = true,
        shape = RoundedCornerShape(0.dp),
        keyboardOptions = KeyboardOptions(keyboardType = type),
        visualTransformation = if (hidden) PasswordVisualTransformation() else androidx.compose.ui.text.input.VisualTransformation.None,
    )
}
