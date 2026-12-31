package com.uniswap.ethiopia.presentation.student

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.uniswap.ethiopia.data.local.SecureTokenStore
import com.uniswap.ethiopia.data.remote.UniSwapApi
import com.uniswap.ethiopia.data.remote.dto.NotificationDto
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class NotificationsUiState(
    val notifications: List<NotificationDto> = emptyList(),
    val unreadCount: Int = 0,
    val loading: Boolean = false,
    val message: String = ""
)

@HiltViewModel
class NotificationsViewModel @Inject constructor(
    private val api: UniSwapApi,
    private val tokenStore: SecureTokenStore
) : ViewModel() {
    private val _uiState = MutableStateFlow(NotificationsUiState())
    val uiState: StateFlow<NotificationsUiState> = _uiState.asStateFlow()

    private fun token(): String? =
        tokenStore.getTokens()?.accessToken
            ?.takeIf { it.isNotBlank() }
            ?.let { "Bearer $it" }

    fun load() {
        viewModelScope.launch {
            val auth = token() ?: run {
                _uiState.value = _uiState.value.copy(
                    loading = false,
                    message = "Please sign in again."
                )
                return@launch
            }

            _uiState.value = _uiState.value.copy(loading = true, message = "")
            try {
                val result = api.getNotifications(auth)
                _uiState.value = NotificationsUiState(
                    notifications = result.notifications,
                    unreadCount = result.unreadCount
                )
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    loading = false,
                    message = e.message ?: "Unable to load notifications."
                )
            }
        }
    }

    fun markRead(id: String) {
        viewModelScope.launch {
            val auth = token() ?: run {
                _uiState.value = _uiState.value.copy(message = "Please sign in again.")
                return@launch
            }
            try {
                api.markNotificationRead(auth, id)
                load()
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    message = e.message ?: "Unable to mark notification as read."
                )
            }
        }
    }

    fun markAllRead() {
        viewModelScope.launch {
            val auth = token() ?: run {
                _uiState.value = _uiState.value.copy(message = "Please sign in again.")
                return@launch
            }
            try {
                api.markAllNotificationsRead(auth)
                load()
            } catch (e: Exception) {
                _uiState.value = _uiState.value.copy(
                    message = e.message ?: "Unable to mark notifications as read."
                )
            }
        }
    }
}
