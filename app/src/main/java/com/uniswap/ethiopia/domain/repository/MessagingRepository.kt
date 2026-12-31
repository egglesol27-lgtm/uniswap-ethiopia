
package com.uniswap.ethiopia.domain.repository

import com.uniswap.ethiopia.data.remote.dto.ConversationDto
import com.uniswap.ethiopia.data.remote.dto.MessageDto

interface MessagingRepository {

    suspend fun getConversations(
        accessToken: String
    ): List<ConversationDto>

    suspend fun getMessages(
        accessToken: String,
        agreementId: String
    ): List<MessageDto>

    suspend fun sendMessage(
        accessToken: String,
        agreementId: String,
        body: String
    ): MessageDto

    suspend fun markMessagesRead(
        accessToken: String,
        agreementId: String
    ): Int
}
