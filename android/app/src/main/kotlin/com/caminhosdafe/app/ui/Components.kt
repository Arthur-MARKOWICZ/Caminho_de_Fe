package com.caminhosdafe.app.ui

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.caminhosdafe.app.R
import com.caminhosdafe.app.theme.MinTarget
import com.caminhosdafe.domain.FailureKind

/** Mensagem pt-BR por tipo de falha (mesmo texto de web/src/lib/errors.ts). */
@Composable
fun failureText(kind: FailureKind): String = stringResource(
    when (kind) {
        FailureKind.NoConnection -> R.string.error_no_connection
        FailureKind.RateLimited -> R.string.error_rate_limited
        FailureKind.Server -> R.string.error_server
    },
)

@Composable
fun ErrorState(kind: FailureKind, onRetry: () -> Unit, modifier: Modifier = Modifier) {
    Column(modifier.fillMaxWidth().padding(24.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        Text(failureText(kind), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onBackground)
        PrimaryButton(stringResource(R.string.retry), onRetry)
    }
}

/** Esqueleto de carregamento: barras de hairline, com um rótulo para o TalkBack. */
@Composable
fun LoadingSkeleton(label: String, modifier: Modifier = Modifier) {
    Column(
        modifier.fillMaxWidth().padding(24.dp).semantics { contentDescription = label },
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        listOf(0.4f, 1f, 0.8f, 1f, 0.6f).forEach {
            Box(Modifier.fillMaxWidth(it).height(18.dp).background(MaterialTheme.colorScheme.outlineVariant))
        }
    }
}

@Composable
fun ComingSoon(title: String, modifier: Modifier = Modifier) {
    Column(modifier.fillMaxSize().padding(24.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text(title, style = MaterialTheme.typography.headlineLarge)
        Text(stringResource(R.string.coming_soon).uppercase(), style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.primary)
        Text(stringResource(R.string.coming_soon_body), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

@Composable
fun PrimaryButton(text: String, onClick: () -> Unit, modifier: Modifier = Modifier, enabled: Boolean = true) {
    Button(
        onClick, modifier.fillMaxWidth().height(MinTarget), enabled = enabled,
        shape = RoundedCornerShape(0.dp),
        colors = ButtonDefaults.buttonColors(),
    ) { Text("$text →", style = MaterialTheme.typography.labelLarge) }
}

@Composable
fun SecondaryButton(text: String, onClick: () -> Unit, modifier: Modifier = Modifier) {
    OutlinedButton(
        onClick, modifier.fillMaxWidth().height(MinTarget), shape = RoundedCornerShape(0.dp),
        border = BorderStroke(1.5.dp, MaterialTheme.colorScheme.onBackground),
    ) { Text(text, style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onBackground) }
}

/** Ação de texto em cor de sinal, com alvo de pelo menos 48dp. */
@Composable
fun ActionLink(text: String, onClick: () -> Unit, modifier: Modifier = Modifier) {
    TextButton(onClick, modifier.height(MinTarget)) {
        Text(text, style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary)
    }
}

@Composable
fun Rule(modifier: Modifier = Modifier, thick: Boolean = true) = HorizontalDivider(
    modifier, thickness = if (thick) 2.dp else 1.dp,
    color = if (thick) MaterialTheme.colorScheme.outline else MaterialTheme.colorScheme.outlineVariant,
)

/** Barra segmentada de progresso (um segmento por lição, até 20). */
@Composable
fun SegmentedProgress(completed: Int, total: Int, modifier: Modifier = Modifier) {
    val segments = total.coerceIn(0, 20)
    val filled = if (total == 0) 0 else (completed.toFloat() / total * segments).let { if (completed > 0 && it < 1f) 1 else it.toInt() }
    Row(modifier.fillMaxWidth().height(6.dp), horizontalArrangement = Arrangement.spacedBy(2.dp)) {
        repeat(segments) { i ->
            Box(
                Modifier.weight(1f).height(6.dp).background(
                    if (i < filled) MaterialTheme.colorScheme.onBackground else MaterialTheme.colorScheme.outlineVariant,
                ),
            )
        }
    }
}
