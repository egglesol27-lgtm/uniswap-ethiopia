package com.uniswap.ethiopia.presentation.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.uniswap.ethiopia.domain.model.Department
import com.uniswap.ethiopia.domain.model.RegistrationResult
import com.uniswap.ethiopia.domain.model.StudentRegistration
import com.uniswap.ethiopia.domain.model.University
import com.uniswap.ethiopia.data.local.SecureTokenStore
import com.uniswap.ethiopia.domain.repository.UniversityRepository
import com.uniswap.ethiopia.domain.usecase.RegisterUseCase
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import retrofit2.HttpException
import java.io.IOException
import javax.inject.Inject

data class RegisterUiState(
    val universities: List<University> = emptyList(),
    val departments: List<Department> = emptyList(),
    val selectedUniversity: University? = null,
    val selectedDepartment: Department? = null,
    val isLoadingUniversities: Boolean = false,
    val isLoadingDepartments: Boolean = false,
    val isSubmitting: Boolean = false,
    val errorMessage: String? = null,
    val success: RegistrationResult? = null
)

@HiltViewModel
class RegisterViewModel @Inject constructor(
    private val universityRepository: UniversityRepository,
    private val registerUseCase: RegisterUseCase,
    private val secureTokenStore: SecureTokenStore
) : ViewModel() {

    private val _uiState = MutableStateFlow(RegisterUiState())
    val uiState = _uiState.asStateFlow()

    init {
        loadUniversities()
    }

    fun loadUniversities() {
        if (_uiState.value.isLoadingUniversities) return

        viewModelScope.launch {
            _uiState.update {
                it.copy(
                    isLoadingUniversities = true,
                    errorMessage = null
                )
            }

            try {
                val universities = universityRepository.getUniversities()
                _uiState.update {
                    it.copy(
                        universities = universities,
                        isLoadingUniversities = false
                    )
                }
            } catch (exception: Exception) {
                _uiState.update {
                    it.copy(
                        isLoadingUniversities = false,
                        errorMessage = exception.toUserMessage(
                            "Unable to load universities."
                        )
                    )
                }
            }
        }
    }

    fun selectUniversity(university: University) {
        _uiState.update {
            it.copy(
                selectedUniversity = university,
                selectedDepartment = null,
                departments = emptyList(),
                isLoadingDepartments = true,
                errorMessage = null
            )
        }

        viewModelScope.launch {
            try {
                val departments =
                    universityRepository.getDepartments(university.id)

                if (_uiState.value.selectedUniversity?.id == university.id) {
                    _uiState.update {
                        it.copy(
                            departments = departments,
                            isLoadingDepartments = false
                        )
                    }
                }
            } catch (exception: Exception) {
                if (_uiState.value.selectedUniversity?.id == university.id) {
                    _uiState.update {
                        it.copy(
                            isLoadingDepartments = false,
                            errorMessage = exception.toUserMessage(
                                "Unable to load departments."
                            )
                        )
                    }
                }
            }
        }
    }

    fun selectDepartment(department: Department) {
        _uiState.update {
            it.copy(
                selectedDepartment = department,
                errorMessage = null
            )
        }
    }

    fun submitRegistration(registration: StudentRegistration) {
        val current = _uiState.value

        if (current.isSubmitting || current.success != null) return

        val university = current.selectedUniversity
        val department = current.selectedDepartment

        if (university == null || department == null) {
            _uiState.update {
                it.copy(errorMessage = "Select your university and department.")
            }
            return
        }

        if (department.universityId != university.id) {
            _uiState.update {
                it.copy(errorMessage = "The selected department does not belong to this university.")
            }
            return
        }

        viewModelScope.launch {
            _uiState.update {
                it.copy(
                    isSubmitting = true,
                    errorMessage = null
                )
            }

            try {
                val result = registerUseCase(registration)

                try {
                    secureTokenStore.saveTokens(
                        accessToken = result.accessToken,
                        refreshToken = result.refreshToken,
                        userId = result.studentId
                    )

                    _uiState.update {
                        it.copy(
                            isSubmitting = false,
                            success = result
                        )
                    }
                } catch (storageException: Exception) {
                    _uiState.update {
                        it.copy(
                            isSubmitting = false,
                            success = result,
                            errorMessage = "Your account was created, but secure session storage failed. Please sign in again."
                        )
                    }
                }
            } catch (exception: Exception) {
                _uiState.update {
                    it.copy(
                        isSubmitting = false,
                        errorMessage = exception.toUserMessage(
                            "Registration failed. Please try again."
                        )
                    )
                }
            }
        }
    }

    fun clearMessages() {
        _uiState.update {
            it.copy(errorMessage = null)
        }
    }

    private fun Exception.toUserMessage(fallback: String): String {
        return when (this) {
            is HttpException -> when (code()) {
                400 -> "Some registration details are invalid. Check your information."
                409 -> "This University ID or email address is already registered."
                422 -> "The selected university or department is unavailable."
                500 -> "The server encountered an error. Please try again later."
                else -> fallback
            }
            is IOException -> "Cannot reach the server. Check your connection and try again."
            else -> fallback
        }
    }
}