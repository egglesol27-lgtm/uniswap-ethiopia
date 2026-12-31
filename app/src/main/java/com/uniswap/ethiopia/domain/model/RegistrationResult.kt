package com.uniswap.ethiopia.domain.model

data class RegistrationResult(
    val studentId: String,
    val role: String,
    val accessToken: String,
    val refreshToken: String,
    val message: String
)