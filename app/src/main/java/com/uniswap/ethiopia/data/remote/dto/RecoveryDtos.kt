package com.uniswap.ethiopia.data.remote.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class PasswordRecoveryRequestDto(
    val identifier: String,
    val email: String = ""
)

@Serializable
data class PasswordResetCompleteRequestDto(
    val token: String,
    @SerialName("new_password") val newPassword: String
)

@Serializable
data class RecoveryMessageResponseDto(
    val message: String = ""
)

@Serializable
data class OfficerRecoveryRequestDto(
    @SerialName("ID") val id: String,
    @SerialName("OfficerID") val officerId: String,
    @SerialName("FullName") val fullName: String,
    @SerialName("Email") val email: String,
    @SerialName("RequestedAt") val requestedAt: String,
    @SerialName("Status") val status: String
)

@Serializable
data class OfficerRecoveryRequestsResponseDto(
    val requests: List<OfficerRecoveryRequestDto> = emptyList()
)