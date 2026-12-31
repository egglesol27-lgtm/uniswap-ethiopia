package com.uniswap.ethiopia.presentation.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.uniswap.ethiopia.data.local.SecureTokenStore
import com.uniswap.ethiopia.domain.usecase.LoginUseCase
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import retrofit2.HttpException
import java.io.IOException

data class LoginUiState(
    val isLoading: Boolean = false,
    val errorMessage: String? = null,
    val isLoggedIn: Boolean = false,
    val userId: String? = null,
    val role: String? = null,
    val mustChangePassword: Boolean = false
)

@HiltViewModel
class LoginViewModel @Inject constructor(
    private val loginUseCase: LoginUseCase,
    private val secureTokenStore: SecureTokenStore
) : ViewModel() {
    private val _uiState = MutableStateFlow(LoginUiState())
    val uiState: StateFlow<LoginUiState> = _uiState.asStateFlow()

    fun login(universityId: String, password: String, selectedRole: String) {
        if (_uiState.value.isLoading || _uiState.value.isLoggedIn) return
        if (universityId.isBlank() || password.isBlank()) {
            _uiState.value = LoginUiState(errorMessage = if (selectedRole == "STUDENT") "Enter your University Student ID and password." else "Enter your email address and password.")
            return
        }
        viewModelScope.launch {
            _uiState.value = LoginUiState(isLoading = true)
            try {
                val session = loginUseCase(universityId.trim(), password)
                if (session.role != selectedRole) {
                    _uiState.value = LoginUiState(
                        errorMessage = "These credentials do not belong to the selected account type."
                    )
                    return@launch
                }
                secureTokenStore.saveTokens(session.accessToken, session.refreshToken, session.userId)
                _uiState.value = LoginUiState(
                    isLoggedIn = true,
                    userId = session.userId,
                    role = session.role,
                    mustChangePassword = session.mustChangePassword
                )
            } catch (e: HttpException) {
                _uiState.value = LoginUiState(errorMessage = when (e.code()) {
                    401 -> "Incorrect login identifier or password."
                    429 -> "Too many attempts. Please try again later."
                    else -> "Login failed. Please try again."
                })
            } catch (e: IOException) {
                _uiState.value = LoginUiState(errorMessage = "Cannot connect to the server. Check your connection.")
            } catch (e: Exception) {
                _uiState.value = LoginUiState(errorMessage = "Unable to complete login securely.")
            }
        }
    }
}
