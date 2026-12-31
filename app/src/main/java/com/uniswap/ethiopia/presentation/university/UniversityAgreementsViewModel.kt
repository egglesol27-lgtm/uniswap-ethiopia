package com.uniswap.ethiopia.presentation.university

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.uniswap.ethiopia.data.local.SecureTokenStore
import com.uniswap.ethiopia.data.remote.UniSwapApi
import com.uniswap.ethiopia.data.remote.dto.AgreementDecisionRequestDto
import com.uniswap.ethiopia.data.remote.dto.UniversityAgreementDto
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class UniversityAgreementsState(
    val agreements:List<UniversityAgreementDto> = emptyList(),
    val loading:Boolean = false,
    val message:String = ""
)

@HiltViewModel
class UniversityAgreementsViewModel @Inject constructor(
    private val api:UniSwapApi,
    private val tokenStore:SecureTokenStore
):ViewModel() {
    private val _state=MutableStateFlow(UniversityAgreementsState())
    val state:StateFlow<UniversityAgreementsState> = _state.asStateFlow()

    fun load() {
        viewModelScope.launch {
            val token=tokenStore.getTokens()?.accessToken?.takeIf { it.isNotBlank() }?.let { "Bearer $it" }
            if(token==null) { _state.value=UniversityAgreementsState(message="Please sign in again."); return@launch }
            _state.value=_state.value.copy(loading=true,message="")
            try {
                val result=api.getUniversityAgreements(token)
                _state.value=UniversityAgreementsState(agreements=result.agreements)
            } catch(e:Exception) {
                _state.value=_state.value.copy(loading=false,message="Unable to load university agreements. ${e.message ?: ""}")
            }
        }
    }

    fun decide(id:String,decision:String,reason:String) {
        viewModelScope.launch {
            val token=tokenStore.getTokens()?.accessToken?.takeIf { it.isNotBlank() }?.let { "Bearer $it" }
            if(token==null) { _state.value=_state.value.copy(message="Please sign in again."); return@launch }
            if(decision=="REJECT" && reason.trim().length<10) {
                _state.value=_state.value.copy(message="Please provide a rejection reason of at least 10 characters.")
                return@launch
            }
            _state.value=_state.value.copy(loading=true,message="")
            try {
                api.decideUniversityAgreement(token,id,AgreementDecisionRequestDto(decision,reason.trim()))
                load()
            } catch(e:Exception) {
                _state.value=_state.value.copy(loading=false,message="Unable to save decision. ${e.message ?: ""}")
            }
        }
    }
}
