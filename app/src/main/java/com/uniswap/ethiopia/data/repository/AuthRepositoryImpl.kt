package com.uniswap.ethiopia.data.repository

import com.uniswap.ethiopia.data.remote.UniSwapApi
import com.uniswap.ethiopia.data.remote.dto.LoginRequestDto
import com.uniswap.ethiopia.data.remote.dto.RegisterStudentRequestDto
import com.uniswap.ethiopia.data.remote.dto.TemporaryPasswordRequestDto
import com.uniswap.ethiopia.domain.model.AuthSession
import com.uniswap.ethiopia.domain.model.RegistrationResult
import com.uniswap.ethiopia.domain.model.StudentRegistration
import com.uniswap.ethiopia.domain.repository.AuthRepository
import javax.inject.Inject

class AuthRepositoryImpl @Inject constructor(
    private val api: UniSwapApi
) : AuthRepository {

    override suspend fun login(
        universityStudentId: String,
        password: String
    ): AuthSession {
        val response = api.login(
            LoginRequestDto(
                identifier = universityStudentId.trim(),
                password = password
            )
        )

        return AuthSession(
            userId = response.userId,
            role = response.role,
            accessToken = response.accessToken,
            refreshToken = response.refreshToken,
            mustChangePassword = response.mustChangePassword
        )
    }

    override suspend fun register(
        registration: StudentRegistration
    ): RegistrationResult {
        val response = api.registerStudent(
            RegisterStudentRequestDto(
                fullName = registration.fullName.trim(),
                email = registration.email.trim(),
                password = registration.password,
                universityId = registration.universityId,
                universityStudentId = registration.universityStudentId.trim(),
                departmentId = registration.departmentId,
                yearOfStudy = registration.yearOfStudy,
                semester = registration.semester,
                cgpa = registration.cgpa
            )
        )

        return RegistrationResult(
            studentId = response.userId,
            role = response.role,
            accessToken = response.accessToken,
            refreshToken = response.refreshToken,
            message = "Your UniSwap account has been created."
        )
    }

    override suspend fun changeTemporaryPassword(
        accessToken: String,
        currentPassword: String,
        newPassword: String
    ): AuthSession {
        val response = api.changeTemporaryPassword(
            token = "Bearer $accessToken",
            request = TemporaryPasswordRequestDto(
                currentPassword = currentPassword,
                newPassword = newPassword
            )
        )

        return AuthSession(
            userId = response.userId,
            role = response.role,
            accessToken = response.accessToken,
            refreshToken = response.refreshToken,
            mustChangePassword = response.mustChangePassword
        )
    }
}