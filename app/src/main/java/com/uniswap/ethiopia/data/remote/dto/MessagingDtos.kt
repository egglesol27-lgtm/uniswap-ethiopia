

package com.uniswap.ethiopia.data.remote.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class ConversationDto(
    @SerialName("agreement_id")
    val agreementId: String,
    @SerialName("partner_user_id")
    val partnerUserId: String,
    @SerialName("partner_name")
    val partnerName: String,
    @SerialName("university_name")
    val universityName: String,
    @SerialName("last_message")
    val lastMessage: String = "",
    @SerialName("last_message_at")
    val lastMessageAt: String = "",
    @SerialName("unread_count")
    val unreadCount: Int = 0
)

@Serializable
data class ConversationsResponseDto(
    val conversations: List<ConversationDto> = emptyList()
)

@Serializable
data class MessageDto(
    val id: String,
    @SerialName("sender_user_id")
    val senderUserId: String,
    val body: String,
    @SerialName("created_at")
    val createdAt: String,
    @SerialName("is_read")
    val isRead: Boolean = false,
    @SerialName("is_mine")
    val isMine: Boolean = false
)

@Serializable
data class MessagesResponseDto(
    val messages: List<MessageDto> = emptyList()
)

@Serializable
data class SendMessageRequestDto(
    val body: String
)

@Serializable
data class SendMessageResponseDto(
    val message: MessageDto
)

@Serializable
data class MarkMessagesReadResponseDto(
    @SerialName("updated_count")
    val updatedCount: Int = 0
)
