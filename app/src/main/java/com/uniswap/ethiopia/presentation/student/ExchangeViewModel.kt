package com.uniswap.ethiopia.presentation.student

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.uniswap.ethiopia.data.local.SecureTokenStore
import com.uniswap.ethiopia.data.remote.UniSwapApi
import com.uniswap.ethiopia.data.remote.dto.MatchDto
import com.uniswap.ethiopia.data.remote.dto.CreateAgreementRequestDto
import com.uniswap.ethiopia.data.remote.dto.PreferenceRequestDto
import retrofit2.HttpException
import com.uniswap.ethiopia.domain.model.University
import com.uniswap.ethiopia.domain.model.Department
import com.uniswap.ethiopia.domain.repository.UniversityRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class ExchangeUiState(
    val universities:List<University> = emptyList(),
    val departments:List<Department> = emptyList(),
    val universityId:String = "",
    val departmentId:String = "",
    val year:String = "3",
    val semester:String = "1",

    val campus:String = "",
    val matches:List<MatchDto> = emptyList(),
    val invitingStudentId:String? = null,
    val agreementStatuses:Map<String,String> = emptyMap(),
    val preferencesLocked:Boolean = false,
    val loading:Boolean = false,
    val message:String? = null
)

@HiltViewModel
class ExchangeViewModel @Inject constructor(
    private val api:UniSwapApi,
    private val universityRepository:UniversityRepository,
    private val tokenStore:SecureTokenStore
):ViewModel(){
    private val _state=MutableStateFlow(ExchangeUiState())
    val state=_state.asStateFlow()

    init { loadUniversities() }

    private fun authToken():String? =
        tokenStore.getTokens()?.accessToken?.let { "Bearer $it" }

    private fun loadUniversities(){
        viewModelScope.launch {
            try {
                val universities=universityRepository.getUniversities()
                _state.value=_state.value.copy(universities=universities,message=null)
                authToken()?.let { loadSavedPreferences(it) }
            } catch(e:Exception){
                _state.value=_state.value.copy(message="Unable to load universities. Please try again.")
            }
        }
    }

    private fun loadSavedPreferences(token:String){
        viewModelScope.launch {
            try {
                val preference=api.getMyPreferences(token)
                _state.value=_state.value.copy(
                    universityId=preference.universityId,
                    departmentId=preference.departmentId,
                    year=preference.year.toString(),
                    semester=preference.semester.toString(),
                    campus=preference.campus,
                    preferencesLocked=preference.locked
                )
                try {
                    val departments=universityRepository.getDepartments(preference.universityId)
                    _state.value=_state.value.copy(departments=departments)
                }catch(e:Exception){
                    _state.value=_state.value.copy(message="Unable to load desired departments.")
                }
            }catch(e:HttpException){
                if(e.code()!=404){
                    _state.value=_state.value.copy(message="Unable to load your saved preferences.")
                }
            }catch(e:Exception){
                _state.value=_state.value.copy(message="Unable to load your saved preferences.")
            }
        }
    }
    fun selectUniversity(id:String){
        if(_state.value.preferencesLocked)return
        _state.value=_state.value.copy(universityId=id,departmentId="",departments=emptyList())
        viewModelScope.launch {
            try {
                val departments=universityRepository.getDepartments(id)
                _state.value=_state.value.copy(departments=departments)
            }catch(e:Exception){
                _state.value=_state.value.copy(message="Unable to load departments.")
            }
        }
    }

    fun updateYear(v:String){if(_state.value.preferencesLocked)return;_state.value=_state.value.copy(year=v)}
    fun updateSemester(v:String){if(_state.value.preferencesLocked)return;_state.value=_state.value.copy(semester=v)}

    fun updateCampus(v:String){if(_state.value.preferencesLocked)return;_state.value=_state.value.copy(campus=v)}
    fun selectDepartment(id:String){if(_state.value.preferencesLocked)return;_state.value=_state.value.copy(departmentId=id)}

    fun savePreferences(){
        val s=_state.value
        if(s.preferencesLocked){
            _state.value=s.copy(message="Both universities have approved this exchange. Your preferences are locked.")
            return
        }
        val token=authToken()
        if(token==null){_state.value=s.copy(message="Your session has expired. Please sign in again.");return}
        val year=s.year.toIntOrNull()
        val semester=s.semester.toIntOrNull()

        if(s.universityId.isBlank()||s.departmentId.isBlank()||year==null||year !in 1..10||semester==null||semester !in 1..3){
            _state.value=s.copy(message="Choose a university and department and enter valid academic preferences.")
            return
        }
        viewModelScope.launch {
            _state.value=_state.value.copy(loading=true,message=null)
            try{
                val result=api.savePreferences(token,PreferenceRequestDto(
                    s.universityId,s.departmentId,year,semester,s.campus
                ))
                _state.value=_state.value.copy(loading=false,message=result.message.ifBlank{"Preferences saved successfully."})
            }catch(e:HttpException){
                if(e.code()==409){
                    _state.value=_state.value.copy(
                        loading=false,
                        preferencesLocked=true,
                        message="Both universities have approved this exchange. Your preferences are now locked."
                    )
                }else{
                    _state.value=_state.value.copy(loading=false,message="Could not save preferences. Check your selections and connection.")
                }
            }catch(e:Exception){
                _state.value=_state.value.copy(loading=false,message="Could not save preferences. Check your selections and connection.")
            }
        }
    }

    fun inviteToExchange(studentId:String){
        val s=_state.value
        val token=authToken()
        if(token==null){_state.value=s.copy(message="Please sign in again.");return}
        if(s.agreementStatuses.containsKey(studentId) || s.invitingStudentId!=null)return
        viewModelScope.launch {
            _state.value=_state.value.copy(invitingStudentId=studentId,message=null)
            try{
                api.createAgreement(token,CreateAgreementRequestDto(studentId))
                _state.value=_state.value.copy(
                    invitingStudentId=null,
                    agreementStatuses=_state.value.agreementStatuses+(studentId to "Invitation Sent • Awaiting Response"),
                    message="Exchange invitation sent. You can track its status in Exchange Agreements."
                )
            }catch(e:Exception){
                _state.value=_state.value.copy(
                    invitingStudentId=null,
                    message="Invitation could not be sent. This student may already have an active exchange agreement."
                )
            }
        }
    }
    fun discover(){
        val token=authToken()
        if(token==null){_state.value=_state.value.copy(message="Please sign in again.");return}
        viewModelScope.launch {
            _state.value=_state.value.copy(loading=true,message=null)
            try{
                val result=api.discoverMatches(token)
                val currentUserId=tokenStore.getTokens()?.userId.orEmpty()
                if(currentUserId.isBlank()){
                    _state.value=_state.value.copy(loading=false,matches=result.matches,message="Please sign out and sign in again to refresh invitation statuses.")
                    return@launch
                }
                val statuses=api.getAgreements(token).agreements.mapNotNull { agreement ->
                    val otherStudentId=when(currentUserId){
                        agreement.initiatorStudentId -> agreement.partnerStudentId
                        agreement.partnerStudentId -> agreement.initiatorStudentId
                        else -> null
                    }
                    val label=when(agreement.status){
                        "REJECTED" -> "Rejected"
                        "PENDING_UNIVERSITY" -> "Accepted • Awaiting University Review"
                        "PENDING_STUDENT" -> if(agreement.myDecisionPending) "Invitation Received • Respond in Agreements" else "Invitation Sent • Awaiting Response"
                        else -> agreement.status.replace('_',' ')
                    }
                    otherStudentId?.let { it to label }
                }.toMap()
                _state.value=_state.value.copy(loading=false,matches=result.matches,agreementStatuses=statuses,
                    message=if(result.matches.isEmpty())"No reciprocal matches found yet. Complete your preferences and check again." else null)
            }catch(e:Exception){
                _state.value=_state.value.copy(loading=false,message="Unable to load matches. Save your preferences and try again.")
            }
        }
    }
}
