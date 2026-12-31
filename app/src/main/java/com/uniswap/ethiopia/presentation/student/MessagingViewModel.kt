
package com.uniswap.ethiopia.presentation.student

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.uniswap.ethiopia.data.local.SecureTokenStore
import com.uniswap.ethiopia.data.remote.dto.ConversationDto
import com.uniswap.ethiopia.data.remote.dto.MessageDto
import com.uniswap.ethiopia.domain.repository.MessagingRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class MessagingUiState(
    val conversations: List<ConversationDto> = emptyList(),
    val messages: List<MessageDto> = emptyList(),
    val selectedAgreementId: String? = null,
    val loadingConversations: Boolean = false,
    val loadingMessages: Boolean = false,
    val sendingMessage: Boolean = false,
    val message: String = ""
)

@HiltViewModel
class MessagingViewModel @Inject constructor(
    private val repository: MessagingRepository,
    private val tokenStore: SecureTokenStore
) : ViewModel() {

    private val _uiState = MutableStateFlow(MessagingUiState())
    val uiState: StateFlow<MessagingUiState> = _uiState.asStateFlow()

    private fun accessToken(): String? =
        tokenStore.getTokens()?.accessToken
            ?.takeIf { it.isNotBlank() }

    fun loadConversations() {
        viewModelScope.launch {
            val token = accessToken() ?: run {
                _uiState.value = _uiState.value.copy(
                    loadingConversations = false,
                    message = "Please sign in again."
                )
                return@launch
            }

            _uiState.value = _uiState.value.copy(
                loadingConversations = true,
                message = ""
            )

            try {
                val conversations = repository.getConversations(token)

                _uiState.value = _uiState.value.copy(
                    conversations = conversations,
                    loadingConversations = false,
                    message = ""
                )
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    loadingConversations = false,
                    message = e.message ?: "Unable to load conversations."
                )
            }
        }
    }

    fun loadMessages(agreementId: String) {
        viewModelScope.launch {
            val token = accessToken() ?: run {
                _uiState.value = _uiState.value.copy(
                    loadingMessages = false,
                    message = "Please sign in again."
                )
                return@launch
            }

            _uiState.value = _uiState.value.copy(
                selectedAgreementId = agreementId,
                messages = emptyList(),
                loadingMessages = true,
                message = ""
            )

            try {
                val messages = repository.getMessages(
                    accessToken = token,
                    agreementId = agreementId
                )

                _uiState.value = _uiState.value.copy(
                    messages = messages,
                    loadingMessages = false
                )

                repository.markMessagesRead(
                    accessToken = token,
                    agreementId = agreementId
                )

                loadConversations()
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    loadingMessages = false,
                    message = e.message ?: "Unable to load messages."
                )
            }
        }
    }

    fun sendMessage(body: String) {
        val agreementId = _uiState.value.selectedAgreementId
            ?: return

        val trimmedBody = body.trim()
        if (trimmedBody.isBlank()) return

        viewModelScope.launch {
            val token = accessToken() ?: run {
                _uiState.value = _uiState.value.copy(
                    message = "Please sign in again."
                )
                return@launch
            }

            if (_uiState.value.sendingMessage) return@launch

            _uiState.value = _uiState.value.copy(
                sendingMessage = true,
                message = ""
            )

            try {
                repository.sendMessage(
                    accessToken = token,
                    agreementId = agreementId,
                    body = trimmedBody
                )

                val updatedMessages = repository.getMessages(
                    accessToken = token,
                    agreementId = agreementId
                )

                _uiState.value = _uiState.value.copy(
                    messages = updatedMessages,
                    sendingMessage = false
                )

                repository.markMessagesRead(
                    accessToken = token,
                    agreementId = agreementId
                )

                loadConversations()
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    sendingMessage = false,
                    message = e.message ?: "Unable to send message."
                )
            }
        }
    }

    fun clearMessage() {
        _uiState.value = _uiState.value.copy(message = "")
    }

    fun clearSelectedConversation() {
        _uiState.value = _uiState.value.copy(
            selectedAgreementId = null,
            messages = emptyList(),
            loadingMessages = false,
            sendingMessage = false,
            message = ""
        )
    }
}
