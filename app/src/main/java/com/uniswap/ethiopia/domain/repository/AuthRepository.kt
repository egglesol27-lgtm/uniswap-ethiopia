package com.uniswap.ethiopia.domain.repository

import com.uniswap.ethiopia.domain.model.AuthSession
import com.uniswap.ethiopia.domain.model.RegistrationResult
import com.uniswap.ethiopia.domain.model.StudentRegistration

interface AuthRepository {
    suspend fun login(
        universityStudentId: String,
        password: String
    ): AuthSession

    suspend fun register(
        registration: StudentRegistration
    ): RegistrationResult

    suspend fun changeTemporaryPassword(
        accessToken: String,
        currentPassword: String,
        newPassword: String
    ): AuthSession

}
