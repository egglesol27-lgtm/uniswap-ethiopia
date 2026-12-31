package com.uniswap.ethiopia.data.remote

import com.uniswap.ethiopia.data.remote.dto.AuthResponseDto
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import retrofit2.Call
import retrofit2.http.Body
import retrofit2.http.POST

@Serializable
data class RefreshTokenRequestDto(
    @SerialName("refresh_token") val refreshToken: String
)

interface AuthRefreshApi {
    @POST("auth/refresh")
    fun refresh(
        @Body request: RefreshTokenRequestDto
    ): Call<AuthResponseDto>
}
