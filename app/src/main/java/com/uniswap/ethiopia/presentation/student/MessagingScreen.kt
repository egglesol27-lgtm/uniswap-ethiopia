
package com.uniswap.ethiopia.presentation.student

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding

import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel

private val MessagingNavy = Color(0xFF0B1220)
private val MessagingPanel = Color(0xFF172338)
private val MessagingTeal = Color(0xFF14B8A6)
private val MessagingWhite = Color(0xFFF8FAFC)
private val MessagingMuted = Color(0xFF9CAFC4)

@Composable
fun MessagingScreen(
    onBack: () -> Unit,
    onConversationClick: (String) -> Unit,
    viewModel: MessagingViewModel = hiltViewModel()
) {
    val state by viewModel.uiState.collectAsState()

    LaunchedEffect(Unit) {
        viewModel.loadConversations()
    }

    Surface(
        modifier = Modifier.fillMaxSize(),
        color = MessagingNavy
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .statusBarsPadding()
                .padding(20.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Column {
                    Button(onClick = onBack) {
                        Text("Back")
                    }

                    Text(
                        text = "Messages",
                        color = MessagingWhite,
                        style = MaterialTheme.typography.headlineSmall,
                        fontWeight = FontWeight.Bold
                    )

                    Text(
                        text = "${state.conversations.size} conversations",
                        color = MessagingMuted
                    )
                }

                TextButton(
                    onClick = viewModel::loadConversations
                ) {
                    Text(
                        text = "Refresh",
                        color = MessagingTeal
                    )
                }
            }

            if (state.loadingConversations) {
                CircularProgressIndicator(
                    color = MessagingTeal,
                    modifier = Modifier.align(Alignment.CenterHorizontally)
                )
            }

            if (state.message.isNotBlank()) {
                Text(
                    text = state.message,
                    color = Color(0xFFFCA5A5)
                )
            }

            if (
                !state.loadingConversations &&
                state.conversations.isEmpty() &&
                state.message.isBlank()
            ) {
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(vertical = 40.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(10.dp)
                ) {
                    Text(
                        text = "No conversations yet",
                        color = MessagingWhite,
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.SemiBold
                    )

                    Text(
                        text = "Conversations with your approved exchange partner will appear here.",
                        color = MessagingMuted,
                        style = MaterialTheme.typography.bodyMedium
                    )
                }
            }

            LazyColumn(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                items(
                    items = state.conversations,
                    key = { it.agreementId }
                ) { conversation ->

                    Card(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable {
                                onConversationClick(conversation.agreementId)
                            },
                        shape = RoundedCornerShape(14.dp),
                        colors = CardDefaults.cardColors(
                            containerColor = MessagingPanel
                        )
                    ) {
                        Column(
                            modifier = Modifier.padding(16.dp),
                            verticalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            Row(
                                modifier = Modifier.fillMaxWidth(),
                                horizontalArrangement = Arrangement.SpaceBetween,
                                verticalAlignment = Alignment.CenterVertically
                            ) {
                                Text(
                                    text = conversation.partnerName,
                                    color = MessagingWhite,
                                    fontWeight = FontWeight.Bold,
                                    style = MaterialTheme.typography.titleMedium,
                                    modifier = Modifier.weight(1f)
                                )

                                if (conversation.unreadCount > 0) {
                                    Surface(
                                        shape = CircleShape,
                                        color = MessagingTeal
                                    ) {
                                        Text(
                                            text = conversation.unreadCount.toString(),
                                            color = MessagingNavy,
                                            fontWeight = FontWeight.Bold,
                                            modifier = Modifier.padding(
                                                horizontal = 9.dp,
                                                vertical = 5.dp
                                            )
                                        )
                                    }
                                }
                            }

                            Text(
                                text = conversation.universityName,
                                color = MessagingTeal,
                                style = MaterialTheme.typography.bodySmall
                            )

                            Text(
                                text = conversation.lastMessage.ifBlank {
                                    "Start your conversation"
                                },
                                color = MessagingMuted,
                                style = MaterialTheme.typography.bodyMedium
                            )

                            Row(
                                modifier = Modifier.fillMaxWidth(),
                                horizontalArrangement = Arrangement.End
                            ) {
                                Text(
                                    text = conversation.lastMessageAt,
                                    color = MessagingMuted,
                                    style = MaterialTheme.typography.labelSmall
                                )
                            }
                        }
                    }
                }
            }
        }
    }
}
