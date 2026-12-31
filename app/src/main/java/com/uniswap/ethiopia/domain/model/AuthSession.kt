package com.uniswap.ethiopia.domain.model

data class AuthSession(
    val userId: String,
    val role: String,
    val accessToken: String,
    val refreshToken: String,
    val mustChangePassword: Boolean = false,

)