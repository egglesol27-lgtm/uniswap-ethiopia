package com.uniswap.ethiopia.presentation.auth

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel

@Composable
fun PasswordRecoveryScreen(
    onBack: () -> Unit,
    viewModel: PasswordRecoveryViewModel = hiltViewModel()
) {
    val state by viewModel.state.collectAsState()
    var identifier by remember { mutableStateOf("") }
    var email by remember { mutableStateOf("") }

    val navy = Color(0xFF0B1220)
    val teal = Color(0xFF14B8A6)
    val muted = Color(0xFF9CAFC4)

    Surface(Modifier.fillMaxSize(), color = navy) {
        Column(
            Modifier.fillMaxSize().statusBarsPadding().padding(24.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            TextButton(onClick = onBack, enabled = !state.loading) {
                Text("← Back to sign in", color = teal)
            }
            Text(
                "PASSWORD RECOVERY",
                color = teal,
                fontWeight = FontWeight.Bold
            )
            Text(
                "Reset your UniSwap password",
                color = Color.White,
                fontSize = 26.sp,
                fontWeight = FontWeight.Bold
            )
            Text(
                "Students: enter your university ID and registered email. University officers: enter your staff email.",
                color = muted
            )
            OutlinedTextField(
                value = identifier,
                onValueChange = { identifier = it },
                modifier = Modifier.fillMaxWidth(),
                label = { Text("University ID or staff email") },
                singleLine = true,
                enabled = !state.loading
            )
            if (!identifier.trim().contains("@")) {
                OutlinedTextField(
                    value = email,
                    onValueChange = { email = it },
                    modifier = Modifier.fillMaxWidth(),
                    label = { Text("Registered student email") },
                    singleLine = true,
                    enabled = !state.loading
                )
            }
            if (state.error.isNotBlank()) {
                Text(state.error, color = Color(0xFFFCA5A5))
            }
            if (state.message.isNotBlank()) {
                Text(state.message, color = teal)
            }
            Button(
                onClick = { viewModel.request(identifier, email) },
                modifier = Modifier.fillMaxWidth(),
                enabled = !state.loading && identifier.isNotBlank() &&
                    (identifier.trim().contains("@") || email.isNotBlank()),
                colors = ButtonDefaults.buttonColors(containerColor = teal),
                shape = RoundedCornerShape(12.dp)
            ) {
                if (state.loading) {
                    CircularProgressIndicator(
                        color = navy,
                        modifier = Modifier.padding(2.dp)
                    )
                } else {
                    Text("Request password reset", color = navy, fontWeight = FontWeight.Bold)
                }
            }
        }
    }
}