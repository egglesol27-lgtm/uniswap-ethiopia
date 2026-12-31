package com.uniswap.ethiopia.domain.usecase

import com.uniswap.ethiopia.domain.model.AuthSession
import com.uniswap.ethiopia.domain.repository.AuthRepository
import javax.inject.Inject

class ChangeTemporaryPasswordUseCase @Inject constructor(
    private val authRepository: AuthRepository
) {
    suspend operator fun invoke(
        accessToken: String,
        currentPassword: String,
        newPassword: String
    ): AuthSession {
        return authRepository.changeTemporaryPassword(
            accessToken = accessToken,
            currentPassword = currentPassword,
            newPassword = newPassword
        )
    }
}