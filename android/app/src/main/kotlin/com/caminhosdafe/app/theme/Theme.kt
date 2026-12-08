package com.caminhosdafe.app.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.ColorScheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontVariation
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.TextUnit
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.caminhosdafe.app.R

// Tokens de DESIGN.md (front matter). Claro: papel de cartaz; escuro: Azul-Noite.
object Tokens {
    val lightBg = Color(0xFFF7F6F2)
    val lightSurface = Color(0xFFFFFFFF)
    val lightInk = Color(0xFF111111)
    val lightBody = Color(0xFF1F1F1D)
    val lightMuted = Color(0xFF5A5A56)
    val lightHairline = Color(0xFFD6D4CC)
    val lightSignal = Color(0xFFD42A18)
    val lightOnSignal = Color(0xFFFFFFFF)
    val lightCorrect = Color(0xFF1E7A45)

    val darkBg = Color(0xFF0C1320)
    val darkSurface = Color(0xFF121B2B)
    val darkInk = Color(0xFFECEFF4)
    val darkBody = Color(0xFFD8DEE8)
    val darkMuted = Color(0xFF98A2B3)
    val darkHairline = Color(0xFF26324A)
    val darkSignal = Color(0xFFFF6A4D)
    val darkOnSignal = Color(0xFF0C1320)
    val darkCorrect = Color(0xFF6FD3A8)
}

/** Cores do DESIGN.md sem par no ColorScheme do Material. */
data class ExtraColors(val body: Color, val rule: Color, val correct: Color)

val LocalExtraColors = staticCompositionLocalOf { ExtraColors(Tokens.lightBody, Tokens.lightInk, Tokens.lightCorrect) }

val LightColors: ColorScheme = lightColorScheme(
    primary = Tokens.lightSignal, onPrimary = Tokens.lightOnSignal,
    background = Tokens.lightBg, onBackground = Tokens.lightInk,
    surface = Tokens.lightBg, onSurface = Tokens.lightInk,
    surfaceContainer = Tokens.lightSurface, onSurfaceVariant = Tokens.lightMuted,
    outline = Tokens.lightInk, outlineVariant = Tokens.lightHairline,
    error = Tokens.lightInk, onError = Tokens.lightBg,
)

val DarkColors: ColorScheme = darkColorScheme(
    primary = Tokens.darkSignal, onPrimary = Tokens.darkOnSignal,
    background = Tokens.darkBg, onBackground = Tokens.darkInk,
    surface = Tokens.darkBg, onSurface = Tokens.darkInk,
    surfaceContainer = Tokens.darkSurface, onSurfaceVariant = Tokens.darkMuted,
    outline = Tokens.darkInk, outlineVariant = Tokens.darkHairline,
    error = Tokens.darkInk, onError = Tokens.darkBg,
)

// Fontes variáveis (minSdk 26 aceita variationSettings); um Font por peso usado na escala.
private fun variable(res: Int, weight: FontWeight, vararg extra: FontVariation.Setting) = Font(
    res, weight,
    variationSettings = FontVariation.Settings(FontVariation.weight(weight.weight), *extra),
)

private val usedWeights = listOf(FontWeight.Normal, FontWeight.Medium, FontWeight.Bold, FontWeight.ExtraBold)

val Grotesk: FontFamily = FontFamily(usedWeights.map { variable(R.font.schibsted_grotesk, it) })
val SourceSerif: FontFamily = FontFamily(usedWeights.map { variable(R.font.source_serif_4, it, FontVariation.opticalSizing(16.sp)) })

private fun style(family: FontFamily, weight: FontWeight, size: TextUnit, line: TextUnit, spacing: TextUnit = 0.sp) =
    TextStyle(fontFamily = family, fontWeight = weight, fontSize = size, lineHeight = line, letterSpacing = spacing)

// Escala de DESIGN.md (rem = 16sp, tracking em sp: misturar em/sp quebra o label dos campos de texto).
val CaminhosTypography = Typography(
    displayLarge = style(Grotesk, FontWeight.ExtraBold, 76.sp, 68.sp, (-3.4).sp),
    headlineLarge = style(Grotesk, FontWeight.ExtraBold, 44.sp, 44.sp, (-1.76).sp),
    titleLarge = style(Grotesk, FontWeight.Bold, 28.sp, 32.sp, (-0.42).sp),
    titleMedium = style(Grotesk, FontWeight.Bold, 20.sp, 25.sp, (-0.2).sp),
    bodyLarge = style(SourceSerif, FontWeight.Normal, 21.sp, 31.sp),
    bodyMedium = style(SourceSerif, FontWeight.Normal, 18.sp, 30.sp),
    labelLarge = style(Grotesk, FontWeight.Medium, 15.sp, 21.sp), // "ui"
    labelSmall = style(Grotesk, FontWeight.Bold, 12.sp, 16.sp, 0.6.sp), // "label"
)

/** Zero raio, zero sombra, zero gradiente: profundidade só por fios. */
@Composable
fun CaminhosTheme(dark: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    val extra = if (dark) ExtraColors(Tokens.darkBody, Tokens.darkInk, Tokens.darkCorrect)
    else ExtraColors(Tokens.lightBody, Tokens.lightInk, Tokens.lightCorrect)
    CompositionLocalProvider(LocalExtraColors provides extra) {
        MaterialTheme(
            colorScheme = if (dark) DarkColors else LightColors,
            typography = CaminhosTypography,
            shapes = Shapes(),
            content = content,
        )
    }
}

val MinTarget = 48.dp
