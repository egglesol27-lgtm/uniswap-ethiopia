
package com.uniswap.ethiopia.data.repository

import com.uniswap.ethiopia.data.remote.UniSwapApi
import com.uniswap.ethiopia.data.remote.dto.ConversationDto
import com.uniswap.ethiopia.data.remote.dto.MessageDto
import com.uniswap.ethiopia.data.remote.dto.SendMessageRequestDto
import com.uniswap.ethiopia.domain.repository.MessagingRepository
import javax.inject.Inject

class MessagingRepositoryImpl @Inject constructor(
    private val api: UniSwapApi
) : MessagingRepository {

    override suspend fun getConversations(
        accessToken: String
    ): List<ConversationDto> {
        return api.getConversations(
            token = "Bearer $accessToken"
        ).conversations
    }

    override suspend fun getMessages(
        accessToken: String,
        agreementId: String
    ): List<MessageDto> {
        return api.getMessages(
            token = "Bearer $accessToken",
            agreementId = agreementId
        ).messages
    }

    override suspend fun sendMessage(
        accessToken: String,
        agreementId: String,
        body: String
    ): MessageDto {
        return api.sendMessage(
            token = "Bearer $accessToken",
            agreementId = agreementId,
            request = SendMessageRequestDto(
                body = body
            )
        ).message
    }

    override suspend fun markMessagesRead(
        accessToken: String,
        agreementId: String
    ): Int {
        return api.markMessagesRead(
            token = "Bearer $accessToken",
            agreementId = agreementId
        ).updatedCount
    }
}
