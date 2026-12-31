package com.uniswap.ethiopia.domain.usecase

import com.uniswap.ethiopia.domain.model.RegistrationResult
import com.uniswap.ethiopia.domain.model.StudentRegistration
import com.uniswap.ethiopia.domain.repository.AuthRepository
import javax.inject.Inject

class RegisterUseCase @Inject constructor(
    private val authRepository: AuthRepository
) {
    suspend operator fun invoke(
        registration: StudentRegistration
    ): RegistrationResult {
        return authRepository.register(registration)
    }
}
