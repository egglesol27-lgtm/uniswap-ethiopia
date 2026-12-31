package com.uniswap.ethiopia.presentation.auth

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel

private val LoginNavy = Color(0xFF0B1220)
private val LoginTeal = Color(0xFF14B8A6)
private val LoginMuted = Color(0xFF9CAFC4)
private val LoginWhite = Color(0xFFF8FAFC)

@Composable
fun LoginScreen(
    onBack: () -> Unit,
    onRegister: () -> Unit,
    onLoginSuccess: (String, String, Boolean) -> Unit,
    onForgotPassword: () -> Unit,
    viewModel: LoginViewModel = hiltViewModel()
) {
    val state by viewModel.uiState.collectAsState()
    var selectedRole by remember { mutableStateOf("STUDENT") }
    var roleMenuExpanded by remember { mutableStateOf(false) }
    var universityId by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var passwordVisible by remember { mutableStateOf(false) }

    LaunchedEffect(state.isLoggedIn, state.userId, state.role, state.mustChangePassword) {
        if (state.isLoggedIn && state.userId != null) {
            onLoginSuccess(
                state.userId!!,
                state.role ?: "STUDENT",
                state.mustChangePassword
            )
        }
    }

    Surface(Modifier.fillMaxSize(), color = LoginNavy) {
        Column(
            Modifier.fillMaxSize().statusBarsPadding().padding(24.dp),
            verticalArrangement = Arrangement.spacedBy(18.dp)
        ) {
            TextButton(onClick = onBack, enabled = !state.isLoading) {
                Text("← Back", color = LoginTeal)
            }
            Text("WELCOME BACK", color = LoginTeal, fontWeight = FontWeight.Bold)
            Text("Sign in to UniSwap", color = LoginWhite, fontSize = 28.sp, fontWeight = FontWeight.ExtraBold)
            Text("Choose your account type to sign in.", color = LoginMuted)
            Box {
                OutlinedButton(
                    onClick = { roleMenuExpanded = true },
                    enabled = !state.isLoading,
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Text(
                        when (selectedRole) {
                            "UNIVERSITY_OFFICER" -> "University Officer"
                            "SYSTEM_ADMIN" -> "System Admin"
                            else -> "Student"
                        },
                        color = LoginWhite
                    )
                }
                DropdownMenu(
                    expanded = roleMenuExpanded,
                    onDismissRequest = { roleMenuExpanded = false }
                ) {
                    DropdownMenuItem(
                        text = { Text("Student") },
                        onClick = {
                            selectedRole = "STUDENT"
                            universityId = ""
                            roleMenuExpanded = false
                        }
                    )
                    DropdownMenuItem(
                        text = { Text("University Officer") },
                        onClick = {
                            selectedRole = "UNIVERSITY_OFFICER"
                            universityId = ""
                            roleMenuExpanded = false
                        }
                    )
                    DropdownMenuItem(
                        text = { Text("System Admin") },
                        onClick = {
                            selectedRole = "SYSTEM_ADMIN"
                            universityId = ""
                            roleMenuExpanded = false
                        }
                    )
                }
            }

            OutlinedTextField(
                value = universityId,
                onValueChange = { universityId = it },
                label = { Text(if (selectedRole == "STUDENT") "University Student ID" else "Email address") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true,
                enabled = !state.isLoading
            )
            OutlinedTextField(
                value = password,
                onValueChange = { password = it },
                label = { Text("Password") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true,
                enabled = !state.isLoading,
                visualTransformation = if (passwordVisible) VisualTransformation.None else PasswordVisualTransformation(),
                trailingIcon = {
                    TextButton(onClick = { passwordVisible = !passwordVisible }) {
                        Text(if (passwordVisible) "Hide" else "Show", color = LoginTeal)
                    }
                }
            )

            state.errorMessage?.let {
                Text(it, color = Color(0xFFFCA5A5))
            }

            Button(
                onClick = { viewModel.login(universityId, password, selectedRole) },
                modifier = Modifier.fillMaxWidth().height(54.dp),
                enabled = !state.isLoading && universityId.isNotBlank() && password.isNotBlank(),
                colors = ButtonDefaults.buttonColors(containerColor = LoginTeal),
                shape = RoundedCornerShape(14.dp)
            ) {
                if (state.isLoading) {
                    CircularProgressIndicator(
                        modifier = Modifier.size(22.dp),
                        color = LoginWhite,
                        strokeWidth = 2.dp
                    )
                } else {
                    Text("Sign In", color = LoginNavy, fontWeight = FontWeight.Bold)
                }
            }

            TextButton(onClick = onForgotPassword, enabled = !state.isLoading) {
                Text("Forgot password?", color = LoginTeal)
            }

            Row {
                Text("New to UniSwap? ", color = LoginMuted)
                TextButton(onClick = onRegister, enabled = !state.isLoading) {
                    Text("Create account", color = LoginTeal)
                }
            }
        }
    }
}
