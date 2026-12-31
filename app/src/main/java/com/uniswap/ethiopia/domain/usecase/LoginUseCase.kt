package com.uniswap.ethiopia.domain.usecase

import com.uniswap.ethiopia.domain.model.AuthSession
import com.uniswap.ethiopia.domain.repository.AuthRepository
import javax.inject.Inject

class LoginUseCase @Inject constructor(
    private val authRepository: AuthRepository
) {
    suspend operator fun invoke(
        universityStudentId: String,
        password: String
    ): AuthSession {
        return authRepository.login(universityStudentId, password)
    }
}
