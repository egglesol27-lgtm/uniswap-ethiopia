package com.uniswap.ethiopia.presentation.auth

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import com.uniswap.ethiopia.domain.model.StudentRegistration

private val Navy = Color(0xFF0B1220)
private val Teal = Color(0xFF14B8A6)
private val Muted = Color(0xFF9CAFC4)
private val White = Color(0xFFF8FAFC)

@Composable
fun RegisterScreen(
    onBack: () -> Unit,
    onLogin: () -> Unit,
    viewModel: RegisterViewModel = hiltViewModel()
) {
    val uiState by viewModel.uiState.collectAsState()

    var fullName by remember { mutableStateOf("") }
    var universityId by remember { mutableStateOf("") }
    var email by remember { mutableStateOf("") }
    var yearOfStudy by remember { mutableStateOf("") }
    var semester by remember { mutableStateOf("") }
    var cgpa by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var confirmPassword by remember { mutableStateOf("") }
    var passwordVisible by remember { mutableStateOf(false) }

    val validEmail =
        android.util.Patterns.EMAIL_ADDRESS.matcher(email.trim()).matches()
    val yearValue = yearOfStudy.toIntOrNull()
    val semesterValue = semester.toIntOrNull()
    val cgpaValue = cgpa.toDoubleOrNull()

    val formValid =
        fullName.isNotBlank() &&
        universityId.isNotBlank() &&
        validEmail &&
        uiState.selectedUniversity != null &&
        uiState.selectedDepartment != null &&
        yearValue != null && yearValue in 1..10 &&
        semesterValue != null && semesterValue in 1..3 &&
        cgpaValue != null && cgpaValue.isFinite() && cgpaValue in 0.0..4.0 &&
        password.length >= 8 &&
        password == confirmPassword

    Surface(
        modifier = Modifier.fillMaxSize(),
        color = Navy
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 24.dp, vertical = 28.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)
        ) {
            TextButton(onClick = onBack) {
                Text("← Back", color = Teal)
            }

            Text(
                text = "CREATE YOUR ACCOUNT",
                color = Teal,
                fontSize = 12.sp,
                fontWeight = FontWeight.Bold,
                letterSpacing = 2.sp
            )

            Text(
                text = "Join UniSwap Ethiopia",
                color = White,
                fontSize = 29.sp,
                fontWeight = FontWeight.ExtraBold
            )

            Text(
                text = "Enter your student information accurately. Your details will be used to find compatible exchange opportunities.",
                color = Muted,
                fontSize = 14.sp,
                lineHeight = 22.sp
            )

            RegisterField(
                "Full name", fullName, { fullName = it },
                "Enter your full name"
            )

            RegisterField(
                "University ID", universityId, { universityId = it },
                "Enter your student ID"
            )

            RegisterField(
                "Email address", email, { email = it },
                "name@example.com"
            )

            Text(
                "Current university",
                color = White,
                fontSize = 14.sp,
                fontWeight = FontWeight.SemiBold
            )

            SelectionField(
                value = uiState.selectedUniversity?.name ?: "",
                placeholder = if (uiState.isLoadingUniversities) {
                    "Loading universities..."
                } else {
                    "Select your university"
                },
                enabled = !uiState.isLoadingUniversities &&
                    uiState.universities.isNotEmpty() &&
                    !uiState.isSubmitting,
                options = uiState.universities.map { it.name },
                onSelect = { selectedName ->
                    uiState.universities.firstOrNull {
                        it.name == selectedName
                    }?.let(viewModel::selectUniversity)
                }
            )

            if (uiState.universities.isEmpty() &&
                !uiState.isLoadingUniversities
            ) {
                TextButton(onClick = viewModel::loadUniversities) {
                    Text("Retry loading universities", color = Teal)
                }
            }

            Text(
                "Department",
                color = White,
                fontSize = 14.sp,
                fontWeight = FontWeight.SemiBold
            )

            SelectionField(
                value = uiState.selectedDepartment?.name ?: "",
                placeholder = when {
                    uiState.selectedUniversity == null ->
                        "Select a university first"
                    uiState.isLoadingDepartments ->
                        "Loading departments..."
                    else ->
                        "Select your department"
                },
                enabled = uiState.selectedUniversity != null &&
                    !uiState.isLoadingDepartments &&
                    uiState.departments.isNotEmpty() &&
                    !uiState.isSubmitting,
                options = uiState.departments.map { it.name },
                onSelect = { selectedName ->
                    uiState.departments.firstOrNull {
                        it.name == selectedName
                    }?.let(viewModel::selectDepartment)
                }
            )

            RegisterField(
                "Year of study", yearOfStudy, { yearOfStudy = it },
                "Enter a number from 1 to 10"
            )

            RegisterField(
                "Semester", semester, { semester = it },
                "Enter 1, 2 or 3"
            )

            RegisterField(
                "CGPA", cgpa, { cgpa = it },
                "Enter a value from 0.0 to 4.0"
            )

            RegisterField(
                label = "Password",
                value = password,
                onValueChange = { password = it },
                placeholder = "At least 8 characters",
                visualTransformation = if (passwordVisible) {
                    VisualTransformation.None
                } else {
                    PasswordVisualTransformation()
                }
            )

            RegisterField(
                label = "Confirm password",
                value = confirmPassword,
                onValueChange = { confirmPassword = it },
                placeholder = "Enter your password again",
                visualTransformation = if (passwordVisible) {
                    VisualTransformation.None
                } else {
                    PasswordVisualTransformation()
                }
            )

            TextButton(onClick = { passwordVisible = !passwordVisible }) {
                Text(
                    if (passwordVisible) "Hide passwords" else "Show passwords",
                    color = Teal
                )
            }

            uiState.errorMessage?.let { error ->
                Text(
                    text = error,
                    color = Color(0xFFFF8A80),
                    fontSize = 13.sp
                )
            }

            uiState.success?.let { result ->
                Text(
                    text = "Your account was created successfully. User ID: ${result.studentId}",
                    color = Teal,
                    fontSize = 14.sp,
                    fontWeight = FontWeight.SemiBold
                )
                Text(
                    text = "Your authentication session has been saved securely when storage was successful. You can now sign in.",
                    color = Muted,
                    fontSize = 13.sp
                )
            }


            Button(
                onClick = {
                    val university = uiState.selectedUniversity
                    val department = uiState.selectedDepartment

                    if (university != null && department != null &&
                        yearValue != null && semesterValue != null &&
                        cgpaValue != null
                    ) {
                        viewModel.submitRegistration(
                            StudentRegistration(
                                fullName = fullName.trim(),
                                universityStudentId = universityId.trim(),
                                email = email.trim(),
                                universityId = university.id,
                                departmentId = department.id,
                                yearOfStudy = yearValue,
                                semester = semesterValue,
                                cgpa = cgpaValue,
                                password = password
                            )
                        )
                    }
                },
                modifier = Modifier
                    .fillMaxWidth()
                    .height(54.dp),
                enabled = formValid &&
                    !uiState.isSubmitting &&
                    uiState.success == null,
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(
                    containerColor = Teal,
                    contentColor = Navy,
                    disabledContainerColor = Color(0xFF294052),
                    disabledContentColor = Muted
                )
            ) {
                if (uiState.isSubmitting) {
                    CircularProgressIndicator(
                        modifier = Modifier.height(22.dp),
                        color = Navy,
                        strokeWidth = 2.dp
                    )
                } else {
                    Text(
                        if (uiState.success != null) {
                            "Account Created"
                        } else {
                            "Create Student Account"
                        },
                        fontWeight = FontWeight.Bold
                    )
                }
            }

            TextButton(
                onClick = onLogin,
                modifier = Modifier.fillMaxWidth()
            ) {
                Text("Already have an account? Sign in", color = Teal)
            }

            Spacer(modifier = Modifier.height(12.dp))
        }
    }
}

@Composable
private fun SelectionField(
    value: String,
    placeholder: String,
    enabled: Boolean,
    options: List<String>,
    onSelect: (String) -> Unit
) {
    var expanded by remember { mutableStateOf(false) }

    Column {
        OutlinedTextField(
            value = value,
            onValueChange = {},
            modifier = Modifier.fillMaxWidth().clickable(enabled = enabled) { expanded = true },
            readOnly = true,
            enabled = enabled,
            placeholder = {
                Text(placeholder, color = Muted)
            },
            trailingIcon = {
                Text(
                    "▾",
                    color = Muted,
                    modifier = Modifier.padding(end = 12.dp)
                )
            },
            singleLine = true,
            shape = RoundedCornerShape(12.dp)
        )

        DropdownMenu(
            expanded = expanded,
            onDismissRequest = { expanded = false },
            modifier = Modifier.fillMaxWidth(0.85f)
        ) {
            options.forEach { option ->
                DropdownMenuItem(
                    text = { Text(option) },
                    onClick = {
                        expanded = false
                        onSelect(option)
                    }
                )
            }
        }

        if (enabled) {
            TextButton(onClick = { expanded = true }) {
                Text(
                    if (value.isBlank()) "Choose" else "Change selection",
                    color = Teal
                )
            }
        }
    }
}

@Composable
private fun RegisterField(
    label: String,
    value: String,
    onValueChange: (String) -> Unit,
    placeholder: String,
    visualTransformation: VisualTransformation = VisualTransformation.None
) {
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Text(
            text = label,
            color = White,
            fontSize = 14.sp,
            fontWeight = FontWeight.SemiBold
        )

        OutlinedTextField(
            value = value,
            onValueChange = onValueChange,
            modifier = Modifier.fillMaxWidth(),
            placeholder = {
                Text(placeholder, color = Muted)
            },
            singleLine = true,
            visualTransformation = visualTransformation,
            shape = RoundedCornerShape(12.dp)
        )
    }
}
