package com.uniswap.ethiopia.data.remote.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class RegisterStudentRequestDto(
    @SerialName("full_name") val fullName: String,
    val email: String,
    val password: String,
    @SerialName("university_id") val universityId: String,
    @SerialName("university_student_id") val universityStudentId: String,
    @SerialName("department_id") val departmentId: String,
    @SerialName("year_of_study") val yearOfStudy: Int,
    val semester: Int,
    val cgpa: Double
)

@Serializable
data class LoginRequestDto(
    @SerialName("identifier") val identifier: String,
    val password: String
)

@Serializable
data class AuthResponseDto(
    @SerialName("user_id") val userId: String,
    val role: String,
    @SerialName("access_token") val accessToken: String,
    @SerialName("refresh_token") val refreshToken: String,
    @SerialName("must_change_password") val mustChangePassword: Boolean = false,

)

@Serializable
data class TemporaryPasswordRequestDto(
    @SerialName("current_password") val currentPassword: String,
    @SerialName("new_password") val newPassword: String
)
