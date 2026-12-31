package com.uniswap.ethiopia.presentation.student

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.uniswap.ethiopia.data.local.SecureTokenStore
import com.uniswap.ethiopia.data.remote.UniSwapApi
import com.uniswap.ethiopia.data.remote.dto.AgreementDto
import com.uniswap.ethiopia.data.remote.dto.AgreementDecisionRequestDto
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class AgreementsUiState(
    val agreements:List<AgreementDto> = emptyList(),
    val loading:Boolean = false,
    val message:String = ""
)

@HiltViewModel
class AgreementsViewModel @Inject constructor(
    private val api:UniSwapApi,
    private val tokenStore:SecureTokenStore
):ViewModel() {
    private val _uiState=MutableStateFlow(AgreementsUiState())
    val uiState:StateFlow<AgreementsUiState> = _uiState.asStateFlow()

    private fun token():String? = tokenStore.getTokens()?.accessToken?.takeIf { it.isNotBlank() }?.let { "Bearer $it" }

    fun load() {
        viewModelScope.launch {
            val auth=token() ?: run { _uiState.value=AgreementsUiState(message="Please sign in again."); return@launch }
            _uiState.value=_uiState.value.copy(loading=true,message="")
            try {
                val result=api.getAgreements(auth)
                _uiState.value=AgreementsUiState(agreements=result.agreements)
            } catch(e:Exception) {
                _uiState.value=_uiState.value.copy(loading=false,message=e.message ?: "Unable to load agreements.")
            }
        }
    }

    fun decide(id:String,decision:String) {
        viewModelScope.launch {
            val auth=token() ?: run { _uiState.value=_uiState.value.copy(message="Please sign in again."); return@launch }
            _uiState.value=_uiState.value.copy(loading=true,message="")
            try {
                api.decideAgreement(auth,id,AgreementDecisionRequestDto(decision))
                val result = api.getAgreements(auth)
                _uiState.value = AgreementsUiState(
                    agreements = result.agreements,
                    message = if (decision == "ACCEPT") "Invitation accepted." else "Invitation declined."
                )
            } catch(e:Exception) {
                _uiState.value=_uiState.value.copy(loading=false,message=e.message ?: "Unable to save your decision.")
            }
        }
    }
}
