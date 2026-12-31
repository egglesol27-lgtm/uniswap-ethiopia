package com.uniswap.ethiopia.presentation.admin

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.uniswap.ethiopia.data.local.SecureTokenStore
import com.uniswap.ethiopia.data.remote.UniSwapApi
import com.uniswap.ethiopia.data.remote.dto.AdminDashboardDto
import com.uniswap.ethiopia.data.remote.dto.AdminUniversityDto
import com.uniswap.ethiopia.data.remote.dto.AdminOfficerDto
import com.uniswap.ethiopia.data.remote.dto.AdminDepartmentDto
import com.uniswap.ethiopia.data.remote.dto.CreateDepartmentRequestDto
import com.uniswap.ethiopia.data.remote.dto.CreateUniversityRequestDto
import com.uniswap.ethiopia.data.remote.dto.CreateOfficerRequestDto
import com.uniswap.ethiopia.data.remote.dto.UniversityStatusRequestDto
import com.uniswap.ethiopia.data.remote.dto.OfficerRecoveryRequestDto
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class AdminState(
    val dashboard: AdminDashboardDto? = null,
    val universities: List<AdminUniversityDto> = emptyList(),
    val officers: List<AdminOfficerDto> = emptyList(),
    val departments: List<AdminDepartmentDto> = emptyList(),
    val departmentUniversityId: String = "",
    val departmentCreationVersion: Int = 0,
    val departmentUpdateVersion: Int = 0,
    val loading: Boolean = false,
    val message: String = "",
    val creationVersion: Int = 0,
    val updateVersion: Int = 0,
    val officerCreationVersion: Int = 0,
    val officerRecoveryRequests: List<OfficerRecoveryRequestDto> = emptyList(),
    val recoveryMessage: String = "",
    val sendingRecoveryRequestId: String? = null
)

@HiltViewModel
class AdminViewModel @Inject constructor(
    private val api: UniSwapApi,
    private val tokenStore: SecureTokenStore
) : ViewModel() {
    private val _state = MutableStateFlow(AdminState())
    val state: StateFlow<AdminState> = _state.asStateFlow()

    private fun token(): String? =
        tokenStore.getTokens()?.accessToken
            ?.takeIf { it.isNotBlank() }
            ?.let { "Bearer $it" }

    fun load() {
        viewModelScope.launch {
            val auth = token()
            if (auth == null) {
                _state.value = _state.value.copy(
                    loading = false,
                    message = "Please sign in again."
                )
                return@launch
            }

            _state.value = _state.value.copy(loading = true, message = "")
            try {
                val dashboard = api.getAdminDashboard(auth)
                val universities = api.getAdminUniversities(auth).universities
                val officers = api.getAdminOfficers(auth).officers

                _state.value = _state.value.copy(
                    dashboard = dashboard,
                    universities = universities,
                    officers = officers,
                    loading = false,
                    message = ""
                )
                loadOfficerRecoveryRequests()
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    loading = false,
                    message = "Unable to load admin dashboard. ${e.message ?: ""}"
                )
            }
        }
    }

    fun loadOfficerRecoveryRequests() {
        viewModelScope.launch {
            val auth = token() ?: return@launch
            try {
                val requests = api.getOfficerPasswordRecoveryRequests(auth).requests
                _state.value = _state.value.copy(
                    officerRecoveryRequests = requests,
                    recoveryMessage = ""
                )
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    recoveryMessage = "Unable to load officer recovery requests."
                )
            }
        }
    }

    fun sendOfficerPasswordResetLink(requestId: String) {
        viewModelScope.launch {
            val auth = token() ?: run {
                _state.value = _state.value.copy(
                    recoveryMessage = "Please sign in again."
                )
                return@launch
            }

            _state.value = _state.value.copy(
                sendingRecoveryRequestId = requestId,
                recoveryMessage = ""
            )
            try {
                val response = api.sendOfficerPasswordResetLink(auth, requestId)
                val requests = api.getOfficerPasswordRecoveryRequests(auth).requests
                _state.value = _state.value.copy(
                    officerRecoveryRequests = requests,
                    sendingRecoveryRequestId = null,
                    recoveryMessage = response.message.ifBlank {
                        "Reset link delivery was requested."
                    }
                )
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    sendingRecoveryRequestId = null,
                    recoveryMessage = "Unable to send the reset link. Check email delivery configuration."
                )
            }
        }
    }

    fun createUniversity(name: String, code: String, region: String, city: String) {
        val values = listOf(name, code, region, city).map { it.trim() }
        if (values.any { it.isBlank() }) {
            _state.value = _state.value.copy(message = "Complete all university fields.")
            return
        }

        viewModelScope.launch {
            val auth = token() ?: run {
                _state.value = _state.value.copy(message = "Please sign in again.")
                return@launch
            }

            _state.value = _state.value.copy(loading = true, message = "")
            try {
                api.createAdminUniversity(
                    auth,
                    CreateUniversityRequestDto(values[0], values[1], values[2], values[3])
                )

                val dashboard = api.getAdminDashboard(auth)
                val universities = api.getAdminUniversities(auth).universities
                val officers = api.getAdminOfficers(auth).officers

                _state.value = _state.value.copy(
                    dashboard = dashboard,
                    universities = universities,
                    officers = officers,
                    loading = false,
                    message = "University created successfully.",
                    creationVersion = _state.value.creationVersion + 1
                )
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    loading = false,
                    message = "Unable to create university. ${e.message ?: ""}"
                )
            }
        }
    }

    fun updateUniversity(id: String, name: String, code: String, region: String, city: String) {
        val values = listOf(name, code, region, city).map { it.trim() }
        if (values.any { it.isBlank() }) {
            _state.value = _state.value.copy(message = "Complete all university fields.")
            return
        }

        viewModelScope.launch {
            val auth = token() ?: run {
                _state.value = _state.value.copy(message = "Please sign in again.")
                return@launch
            }

            _state.value = _state.value.copy(loading = true, message = "")
            try {
                api.updateAdminUniversity(
                    auth,
                    id,
                    CreateUniversityRequestDto(values[0], values[1], values[2], values[3])
                )

                _state.value = _state.value.copy(
                    loading = false,
                    message = "University updated successfully.",
                    updateVersion = _state.value.updateVersion + 1
                )

                try {
                    val dashboard = api.getAdminDashboard(auth)
                    val universities = api.getAdminUniversities(auth).universities
                    val officers = api.getAdminOfficers(auth).officers
                    _state.value = _state.value.copy(
                        dashboard = dashboard,
                        universities = universities,
                        officers = officers
                    )
                } catch (_: Exception) {
                    _state.value = _state.value.copy(
                        message = "University updated successfully, but the directory could not refresh. Reload the dashboard."
                    )
                }
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    loading = false,
                    message = "Unable to update university. ${e.message ?: ""}"
                )
            }
        }
    }

    fun setUniversityActive(id: String, active: Boolean) {
        viewModelScope.launch {
            val auth = token() ?: run {
                _state.value = _state.value.copy(message = "Please sign in again.")
                return@launch
            }

            _state.value = _state.value.copy(loading = true, message = "")
            try {
                api.setAdminUniversityStatus(auth, id, UniversityStatusRequestDto(active))
                val dashboard = api.getAdminDashboard(auth)
                val universities = api.getAdminUniversities(auth).universities
                val officers = api.getAdminOfficers(auth).officers

                _state.value = _state.value.copy(
                    dashboard = dashboard,
                    universities = universities,
                    officers = officers,
                    loading = false,
                    message = "University status updated."
                )
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    loading = false,
                    message = "Unable to update university status. ${e.message ?: ""}"
                )
            }
        }
    }

    fun loadDepartments(universityId: String) {
        if (universityId.isBlank()) return

        viewModelScope.launch {
            val auth = token() ?: run {
                _state.value = _state.value.copy(message = "Please sign in again.")
                return@launch
            }

            _state.value = _state.value.copy(
                loading = true,
                message = "",
                departmentUniversityId = universityId
            )

            try {
                val departments = api.getAdminDepartments(auth, universityId).departments
                _state.value = _state.value.copy(
                    departments = departments,
                    loading = false
                )
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    loading = false,
                    message = "Unable to load departments. ${e.message ?: ""}"
                )
            }
        }
    }

    fun createDepartment(universityId: String, name: String) {
        val normalizedName = name.trim()
        if (universityId.isBlank() || normalizedName.isBlank()) {
            _state.value = _state.value.copy(message = "Select a university and enter a department name.")
            return
        }

        viewModelScope.launch {
            val auth = token() ?: run {
                _state.value = _state.value.copy(message = "Please sign in again.")
                return@launch
            }

            _state.value = _state.value.copy(loading = true, message = "")
            try {
                api.createAdminDepartment(auth, universityId, CreateDepartmentRequestDto(normalizedName))
                val departments = api.getAdminDepartments(auth, universityId).departments
                _state.value = _state.value.copy(
                    departments = departments,
                    departmentUniversityId = universityId,
                    loading = false,
                    message = "Department created successfully.",
                    departmentCreationVersion = _state.value.departmentCreationVersion + 1
                )
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    loading = false,
                    message = "Unable to create department. ${e.message ?: ""}"
                )
            }
        }
    }

    fun updateDepartment(id: String, name: String) {
        val normalizedName = name.trim()
        if (id.isBlank() || normalizedName.isBlank()) {
            _state.value = _state.value.copy(message = "Enter a department name.")
            return
        }

        viewModelScope.launch {
            val auth = token() ?: run {
                _state.value = _state.value.copy(message = "Please sign in again.")
                return@launch
            }

            val universityId = _state.value.departmentUniversityId
            _state.value = _state.value.copy(loading = true, message = "")
            try {
                api.updateAdminDepartment(auth, id, CreateDepartmentRequestDto(normalizedName))
                val departments = api.getAdminDepartments(auth, universityId).departments
                _state.value = _state.value.copy(
                    departments = departments,
                    loading = false,
                    message = "Department updated successfully.",
                    departmentUpdateVersion = _state.value.departmentUpdateVersion + 1
                )
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    loading = false,
                    message = "Unable to update department. ${e.message ?: ""}"
                )
            }
        }
    }

    fun setDepartmentActive(id: String, active: Boolean) {
        viewModelScope.launch {
            val auth = token() ?: run {
                _state.value = _state.value.copy(message = "Please sign in again.")
                return@launch
            }

            val universityId = _state.value.departmentUniversityId
            _state.value = _state.value.copy(loading = true, message = "")
            try {
                api.setAdminDepartmentStatus(auth, id, UniversityStatusRequestDto(active))
                val departments = api.getAdminDepartments(auth, universityId).departments
                _state.value = _state.value.copy(
                    departments = departments,
                    loading = false,
                    message = "Department status updated."
                )
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    loading = false,
                    message = "Unable to update department status. ${e.message ?: ""}"
                )
            }
        }
    }

    fun createOfficer(fullName: String, email: String, password: String, universityId: String) {
        val name = fullName.trim()
        val normalizedEmail = email.trim().lowercase()

        if (name.isBlank() || normalizedEmail.isBlank() ||
            password.length < 8 || universityId.isBlank()
        ) {
            _state.value = _state.value.copy(
                message = "Enter the officer's name, email, password (at least 8 characters), and university."
            )
            return
        }

        viewModelScope.launch {
            val auth = token() ?: run {
                _state.value = _state.value.copy(message = "Please sign in again.")
                return@launch
            }

            _state.value = _state.value.copy(loading = true, message = "")
            try {
                api.createAdminOfficer(
                    auth,
                    CreateOfficerRequestDto(name, normalizedEmail, password, universityId)
                )

                val dashboard = api.getAdminDashboard(auth)
                val universities = api.getAdminUniversities(auth).universities
                val officers = api.getAdminOfficers(auth).officers

                _state.value = _state.value.copy(
                    dashboard = dashboard,
                    universities = universities,
                    officers = officers,
                    loading = false,
                    message = "University officer created successfully.",
                    officerCreationVersion = _state.value.officerCreationVersion + 1
                )
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    loading = false,
                    message = "Unable to create officer. ${e.message ?: ""}"
                )
            }
        }
    }

    fun setOfficerActive(id: String, active: Boolean) {
        viewModelScope.launch {
            val auth = token() ?: run {
                _state.value = _state.value.copy(message = "Please sign in again.")
                return@launch
            }

            _state.value = _state.value.copy(loading = true, message = "")
            try {
                api.setAdminOfficerStatus(
                    token = auth,
                    id = id,
                    request = UniversityStatusRequestDto(active)
                )

                val dashboard = api.getAdminDashboard(auth)
                val officers = api.getAdminOfficers(auth).officers

                _state.value = _state.value.copy(
                    dashboard = dashboard,
                    officers = officers,
                    loading = false,
                    message = "Officer status updated."
                )
            } catch (e: Exception) {
                _state.value = _state.value.copy(
                    loading = false,
                    message = "Unable to update officer status. ${e.message ?: ""}"
                )
            }
        }
    }
}
