package com.uniswap.ethiopia.data.local

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import dagger.hilt.android.qualifiers.ApplicationContext
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec
import javax.inject.Inject
import javax.inject.Singleton

data class SecureTokens(
    val accessToken: String,
    val refreshToken: String,
    val userId: String = ""
)

@Singleton
class SecureTokenStore @Inject constructor(
    @ApplicationContext context: Context
) {
    private val preferences = context.getSharedPreferences(
        PREFERENCES_NAME,
        Context.MODE_PRIVATE
    )

    @Synchronized
    fun saveTokens(accessToken: String, refreshToken: String, userId: String) {
        require(accessToken.isNotBlank()) { "Access token cannot be blank." }
        require(refreshToken.isNotBlank()) { "Refresh token cannot be blank." }
        require(userId.isNotBlank()) { "User ID cannot be blank." }

        val plainText = "$userId\n$accessToken\n$refreshToken"
        val cipher = Cipher.getInstance(TRANSFORMATION)
        cipher.init(Cipher.ENCRYPT_MODE, getOrCreateSecretKey())

        val encryptedBytes = cipher.doFinal(plainText.toByteArray(Charsets.UTF_8))

        val saved = preferences.edit()
            .putString(KEY_IV, Base64.encodeToString(cipher.iv, Base64.NO_WRAP))
            .putString(
                KEY_CIPHERTEXT,
                Base64.encodeToString(encryptedBytes, Base64.NO_WRAP)
            )
            .commit()

        check(saved) { "Unable to save encrypted authentication tokens." }
    }

    @Synchronized
    fun getTokens(): SecureTokens? {
        val encodedIv = preferences.getString(KEY_IV, null) ?: return null
        val encodedCiphertext =
            preferences.getString(KEY_CIPHERTEXT, null) ?: return null

        return try {
            val iv = Base64.decode(encodedIv, Base64.NO_WRAP)
            val ciphertext = Base64.decode(encodedCiphertext, Base64.NO_WRAP)

            val cipher = Cipher.getInstance(TRANSFORMATION)
            cipher.init(
                Cipher.DECRYPT_MODE,
                getOrCreateSecretKey(),
                GCMParameterSpec(GCM_TAG_LENGTH_BITS, iv)
            )

            val plainText = String(
                cipher.doFinal(ciphertext),
                Charsets.UTF_8
            )

            val parts = plainText.split('\n', limit = 3)
            when (parts.size) {
                3 -> SecureTokens(
                    accessToken = parts[1],
                    refreshToken = parts[2],
                    userId = parts[0]
                )
                2 -> SecureTokens(
                    accessToken = parts[0],
                    refreshToken = parts[1]
                )
                else -> {
                    clear()
                    null
                }
            }        } catch (_: Exception) {
            clear()
            null
        }
    }

    @Synchronized
    fun clear() {
        val saved = preferences.edit()
            .remove(KEY_IV)
            .remove(KEY_CIPHERTEXT)
            .commit()

        check(saved) { "Unable to clear authentication tokens." }
    }

    private fun getOrCreateSecretKey(): SecretKey {
        val keyStore = KeyStore.getInstance(ANDROID_KEYSTORE)
        keyStore.load(null)

        val existingKey = keyStore.getKey(KEY_ALIAS, null)
        if (existingKey is SecretKey) {
            return existingKey
        }

        val keyGenerator = KeyGenerator.getInstance(
            KeyProperties.KEY_ALGORITHM_AES,
            ANDROID_KEYSTORE
        )

        keyGenerator.init(
            KeyGenParameterSpec.Builder(
                KEY_ALIAS,
                KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT
            )
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setRandomizedEncryptionRequired(true)
                .build()
        )

        return keyGenerator.generateKey()
    }

    private companion object {
        const val PREFERENCES_NAME = "secure_auth_tokens"
        const val KEY_ALIAS = "uniswap_auth_encryption_key"
        const val KEY_IV = "encrypted_tokens_iv"
        const val KEY_CIPHERTEXT = "encrypted_tokens_data"
        const val ANDROID_KEYSTORE = "AndroidKeyStore"
        const val TRANSFORMATION = "AES/GCM/NoPadding"
        const val GCM_TAG_LENGTH_BITS = 128
    }
}