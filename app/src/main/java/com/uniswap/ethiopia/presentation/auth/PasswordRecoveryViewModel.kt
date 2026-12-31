package com.uniswap.ethiopia.presentation.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.uniswap.ethiopia.data.remote.UniSwapApi
import com.uniswap.ethiopia.data.remote.dto.PasswordRecoveryRequestDto
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class PasswordRecoveryState(
    val loading: Boolean = false,
    val message: String = "",
    val error: String = ""
)

@HiltViewModel
class PasswordRecoveryViewModel @Inject constructor(
    private val api: UniSwapApi
) : ViewModel() {
    private val _state = MutableStateFlow(PasswordRecoveryState())
    val state: StateFlow<PasswordRecoveryState> = _state.asStateFlow()

    fun request(identifier: String, email: String) {
        val normalizedIdentifier = identifier.trim()
        val normalizedEmail = email.trim().lowercase()

        if (normalizedIdentifier.isBlank()) {
            _state.value = _state.value.copy(error = "Enter your university ID or staff email.")
            return
        }

        val isEmail = normalizedIdentifier.contains("@")
        if (!isEmail && normalizedEmail.isBlank()) {
            _state.value = _state.value.copy(error = "Enter the email registered to your student account.")
            return
        }

        viewModelScope.launch {
            _state.value = PasswordRecoveryState(loading = true)
            try {
                val response = api.requestPasswordRecovery(
                    PasswordRecoveryRequestDto(
                        identifier = normalizedIdentifier,
                        email = if (isEmail) "" else normalizedEmail
                    )
                )
                _state.value = PasswordRecoveryState(
                    message = response.message.ifBlank {
                        "If the account is eligible, password-reset instructions will be sent to its registered email."
                    }
                )
            } catch (e: Exception) {
                _state.value = PasswordRecoveryState(
                    error = "Unable to submit the request. Please try again later."
                )
            }
        }
    }
}