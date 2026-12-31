package com.uniswap.ethiopia.data.remote

import com.uniswap.ethiopia.data.local.SecureTokenStore
import java.io.IOException
import javax.inject.Inject
import javax.inject.Singleton
import okhttp3.Authenticator
import okhttp3.Request
import okhttp3.Response
import okhttp3.Route

@Singleton
class TokenAuthenticator @Inject constructor(
    private val tokenStore: SecureTokenStore,
    private val refreshApi: AuthRefreshApi
) : Authenticator {

    @Synchronized
    override fun authenticate(route: Route?, response: Response): Request? {
        if (responseCount(response) >= 2) return null

        val failedAuthorization =
            response.request.header("Authorization") ?: return null

        val failedAccessToken = failedAuthorization
            .removePrefix("Bearer ")
            .takeIf { failedAuthorization.startsWith("Bearer ") }
            ?: return null

        val currentTokens = tokenStore.getTokens() ?: return null

        // Another request may already have refreshed the session.
        if (currentTokens.accessToken != failedAccessToken) {
            return response.request.newBuilder()
                .header("Authorization", "Bearer ${currentTokens.accessToken}")
                .build()
        }

        val refreshTokenUsed = currentTokens.refreshToken

        val refreshResponse = try {
            refreshApi.refresh(
                RefreshTokenRequestDto(refreshTokenUsed)
            ).execute()
        } catch (_: IOException) {
            // Keep the session when refresh cannot reach the server.
            return null
        } catch (_: Exception) {
            return null
        }

        if (!refreshResponse.isSuccessful) {
            if (refreshResponse.code() == 401) {
                val latestTokens = tokenStore.getTokens()
                if (latestTokens?.refreshToken == refreshTokenUsed) {
                    tokenStore.clear()
                } else if (latestTokens != null) {
                    return response.request.newBuilder()
                        .header("Authorization", "Bearer ${latestTokens.accessToken}")
                        .build()
                }
            }
            return null
        }

        val refreshed = refreshResponse.body() ?: return null

        // Do not overwrite a session changed by a new login.
        val latestTokens = tokenStore.getTokens()
        if (latestTokens?.refreshToken != refreshTokenUsed) {
            return latestTokens?.let {
                response.request.newBuilder()
                    .header("Authorization", "Bearer ${it.accessToken}")
                    .build()
            }
        }

        if (refreshed.accessToken.isBlank() ||
            refreshed.refreshToken.isBlank() ||
            refreshed.userId.isBlank()
        ) {
            return null
        }

        return try {
            tokenStore.saveTokens(
                refreshed.accessToken,
                refreshed.refreshToken,
                refreshed.userId
            )

            response.request.newBuilder()
                .header("Authorization", "Bearer ${refreshed.accessToken}")
                .build()
        } catch (_: Exception) {
            null
        }
    }

    private fun responseCount(response: Response): Int {
        var count = 1
        var prior = response.priorResponse
        while (prior != null) {
            count++
            prior = prior.priorResponse
        }
        return count
    }
}
