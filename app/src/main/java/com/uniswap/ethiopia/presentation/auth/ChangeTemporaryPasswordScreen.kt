package com.uniswap.ethiopia.presentation.auth

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel

private val PasswordNavy = Color(0xFF0B1220)
private val PasswordTeal = Color(0xFF14B8A6)
private val PasswordMuted = Color(0xFF9CAFC4)
private val PasswordWhite = Color(0xFFF8FAFC)

@Composable
fun ChangeTemporaryPasswordScreen(
    onPasswordChanged: (String, String) -> Unit,
    viewModel: ChangeTemporaryPasswordViewModel = hiltViewModel()
) {
    val state by viewModel.uiState.collectAsState()

    var currentPassword by remember { mutableStateOf("") }
    var newPassword by remember { mutableStateOf("") }
    var confirmation by remember { mutableStateOf("") }

    BackHandler(enabled = true) {}

    LaunchedEffect(state.isComplete, state.userId, state.role) {
        if (state.isComplete && state.userId != null && state.role != null) {
            onPasswordChanged(state.userId!!, state.role!!)
        }
    }

    Surface(
        modifier = Modifier.fillMaxSize(),
        color = PasswordNavy
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(24.dp),
            verticalArrangement = Arrangement.Center
        ) {
            Text(
                text = "SECURE YOUR ACCOUNT",
                color = PasswordTeal,
                fontWeight = FontWeight.Bold
            )

            Spacer(Modifier.height(12.dp))

            Text(
                text = "Change your temporary password",
                color = PasswordWhite,
                fontSize = 26.sp,
                fontWeight = FontWeight.ExtraBold
            )

            Spacer(Modifier.height(10.dp))

            Text(
                text = "Your administrator provided a temporary password. Create a new password before continuing to UniSwap.",
                color = PasswordMuted
            )

            Spacer(Modifier.height(24.dp))

            OutlinedTextField(
                value = currentPassword,
                onValueChange = { currentPassword = it },
                modifier = Modifier.fillMaxWidth(),
                label = { Text("Temporary password") },
                singleLine = true,
                enabled = !state.isLoading,
                visualTransformation = PasswordVisualTransformation()
            )

            Spacer(Modifier.height(12.dp))

            OutlinedTextField(
                value = newPassword,
                onValueChange = { newPassword = it },
                modifier = Modifier.fillMaxWidth(),
                label = { Text("New password") },
                singleLine = true,
                enabled = !state.isLoading,
                visualTransformation = PasswordVisualTransformation()
            )

            Spacer(Modifier.height(12.dp))

            OutlinedTextField(
                value = confirmation,
                onValueChange = { confirmation = it },
                modifier = Modifier.fillMaxWidth(),
                label = { Text("Confirm new password") },
                singleLine = true,
                enabled = !state.isLoading,
                visualTransformation = PasswordVisualTransformation()
            )

            Spacer(Modifier.height(10.dp))

            Text(
                text = "Use 8–128 characters. Your new password must differ from the temporary password.",
                color = PasswordMuted,
                fontSize = 13.sp
            )

            state.errorMessage?.let {
                Spacer(Modifier.height(12.dp))
                Text(it, color = Color(0xFFFCA5A5))
            }

            Spacer(Modifier.height(22.dp))

            Button(
                onClick = {
                    viewModel.changePassword(
                        currentPassword = currentPassword,
                        newPassword = newPassword,
                        confirmation = confirmation
                    )
                },
                modifier = Modifier
                    .fillMaxWidth()
                    .height(54.dp),
                enabled = !state.isLoading &&
                    currentPassword.isNotBlank() &&
                    newPassword.isNotBlank() &&
                    confirmation.isNotBlank(),
                colors = ButtonDefaults.buttonColors(
                    containerColor = PasswordTeal
                ),
                shape = RoundedCornerShape(14.dp)
            ) {
                if (state.isLoading) {
                    CircularProgressIndicator(
                        modifier = Modifier.height(22.dp),
                        color = PasswordWhite,
                        strokeWidth = 2.dp
                    )
                } else {
                    Text(
                        text = "Change password and continue",
                        color = PasswordNavy,
                        fontWeight = FontWeight.Bold
                    )
                }
            }
        }
    }
}