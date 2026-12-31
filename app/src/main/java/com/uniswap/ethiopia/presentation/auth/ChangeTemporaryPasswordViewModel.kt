package com.uniswap.ethiopia.presentation.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.uniswap.ethiopia.data.local.SecureTokenStore
import com.uniswap.ethiopia.domain.usecase.ChangeTemporaryPasswordUseCase
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import retrofit2.HttpException
import java.io.IOException

data class ChangeTemporaryPasswordUiState(
    val isLoading: Boolean = false,
    val errorMessage: String? = null,
    val isComplete: Boolean = false,
    val userId: String? = null,
    val role: String? = null
)

@HiltViewModel
class ChangeTemporaryPasswordViewModel @Inject constructor(
    private val changePasswordUseCase: ChangeTemporaryPasswordUseCase,
    private val secureTokenStore: SecureTokenStore
) : ViewModel() {

    private val _uiState = MutableStateFlow(ChangeTemporaryPasswordUiState())
    val uiState = _uiState.asStateFlow()

    fun changePassword(currentPassword: String, newPassword: String, confirmation: String) {
        if (_uiState.value.isLoading || _uiState.value.isComplete) return

        when {
            currentPassword.isBlank() || newPassword.isBlank() || confirmation.isBlank() -> {
                _uiState.value = _uiState.value.copy(
                    errorMessage = "Complete all password fields."
                )
                return
            }
            newPassword.length !in 8..128 -> {
                _uiState.value = _uiState.value.copy(
                    errorMessage = "Your new password must contain 8 to 128 characters."
                )
                return
            }
            newPassword != confirmation -> {
                _uiState.value = _uiState.value.copy(
                    errorMessage = "The new password and confirmation do not match."
                )
                return
            }
            newPassword == currentPassword -> {
                _uiState.value = _uiState.value.copy(
                    errorMessage = "Choose a new password different from the temporary password."
                )
                return
            }
        }

        viewModelScope.launch {
            _uiState.value = ChangeTemporaryPasswordUiState(isLoading = true)

            try {
                val tokens = secureTokenStore.getTokens()
                    ?: throw IllegalStateException("Your secure login session is missing. Sign in again.")

                val session = changePasswordUseCase(
                    accessToken = tokens.accessToken,
                    currentPassword = currentPassword,
                    newPassword = newPassword
                )

                if (session.mustChangePassword) {
                    throw IllegalStateException("The server has not confirmed the password change. Please try again.")
                }

                secureTokenStore.saveTokens(
                    accessToken = session.accessToken,
                    refreshToken = session.refreshToken,
                    userId = session.userId
                )

                _uiState.value = ChangeTemporaryPasswordUiState(
                    isComplete = true,
                    userId = session.userId,
                    role = session.role
                )
            } catch (exception: HttpException) {
                _uiState.value = ChangeTemporaryPasswordUiState(
                    errorMessage = when (exception.code()) {
                        400 -> "The current password is incorrect or the new password is invalid."
                        401 -> "Your temporary session has expired. Sign in again."
                        403 -> "Password change is required before continuing."
                        429 -> "Too many attempts. Please wait and try again."
                        else -> "Unable to change your password. Please try again."
                    }
                )
            } catch (exception: IOException) {
                _uiState.value = ChangeTemporaryPasswordUiState(
                    errorMessage = "Cannot connect to the server. Check your connection."
                )
            } catch (exception: Exception) {
                _uiState.value = ChangeTemporaryPasswordUiState(
                    errorMessage = exception.message ?: "Unable to complete the password change securely."
                )
            }
        }
    }
}