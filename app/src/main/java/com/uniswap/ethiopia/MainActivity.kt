package com.uniswap.ethiopia

import android.os.Bundle
import androidx.activity.ComponentActivity
import dagger.hilt.android.AndroidEntryPoint
import androidx.activity.compose.setContent
import com.uniswap.ethiopia.presentation.navigation.UniSwapNavigation
import com.uniswap.ethiopia.presentation.theme.UniSwapTheme

@AndroidEntryPoint
class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        setContent {
            UniSwapTheme {
                UniSwapNavigation()
            }
        }
    }
}
