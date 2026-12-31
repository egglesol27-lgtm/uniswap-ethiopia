package com.uniswap.ethiopia.presentation.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

private val UniSwapNavy = Color(0xFF0B1220)
private val UniSwapSurface = Color(0xFF142238)
private val UniSwapTeal = Color(0xFF14B8A6)
private val UniSwapMuted = Color(0xFF9CAFC4)
private val UniSwapWhite = Color(0xFFF8FAFC)

private val UniSwapColorScheme = darkColorScheme(
    primary = UniSwapTeal,
    onPrimary = UniSwapNavy,
    secondary = UniSwapMuted,
    background = UniSwapNavy,
    onBackground = UniSwapWhite,
    surface = UniSwapSurface,
    onSurface = UniSwapWhite
)

@Composable
fun UniSwapTheme(
    content: @Composable () -> Unit
) {
    MaterialTheme(
        colorScheme = UniSwapColorScheme,
        content = content
    )
}