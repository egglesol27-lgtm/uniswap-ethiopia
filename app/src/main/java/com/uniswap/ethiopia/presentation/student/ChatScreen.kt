package com.uniswap.ethiopia.presentation.student

import androidx.compose.foundation.layout.statusBarsPadding

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel

private val ChatNavy = Color(0xFF0B1220)
private val ChatPanel = Color(0xFF172338)
private val ChatTeal = Color(0xFF14B8A6)
private val ChatWhite = Color(0xFFF8FAFC)
private val ChatMuted = Color(0xFF9CAFC4)
private val ChatError = Color(0xFFFF7777)

@Composable
fun ChatScreen(
    agreementId: String,
    onBack: () -> Unit,
    viewModel: MessagingViewModel = hiltViewModel()
) {
    val state by viewModel.uiState.collectAsState()
    var draft by remember { mutableStateOf("") }
    var awaitingSend by remember { mutableStateOf(false) }

    val listState = rememberLazyListState()

    LaunchedEffect(agreementId) {
        viewModel.loadMessages(agreementId)
    }

    LaunchedEffect(state.messages.size, state.loadingMessages) {
        if (state.messages.isNotEmpty() && !state.loadingMessages) {
            listState.animateScrollToItem(state.messages.lastIndex)
        }
    }

    LaunchedEffect(state.sendingMessage, state.message, state.messages.lastOrNull()?.id) {
        if (awaitingSend && !state.sendingMessage) {
            val lastMessage = state.messages.lastOrNull()

            if (lastMessage?.isMine == true && lastMessage.body == draft) {
                draft = ""
                awaitingSend = false
            } else if (state.message.isNotBlank()) {
                awaitingSend = false
            }
        }
    }

    Surface(
        modifier = Modifier.fillMaxSize()
            .statusBarsPadding(),
        color = ChatNavy
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .imePadding()
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically
            ) {
                TextButton(onClick = onBack) {
                    Text("Back", color = ChatTeal)
                }

                Text(
                    text = "Messages",
                    color = ChatWhite,
                    style = MaterialTheme.typography.titleLarge,
                    fontWeight = FontWeight.Bold
                )

                Spacer(modifier = Modifier.weight(1f))

                TextButton(
                    onClick = { viewModel.loadMessages(agreementId) }
                ) {
                    Text("Refresh", color = ChatTeal)
                }
            }

            Text(
                text = "Secure exchange conversation",
                color = ChatMuted,
                style = MaterialTheme.typography.bodySmall
            )

            if (state.loadingMessages) {
                CircularProgressIndicator(
                    modifier = Modifier.align(Alignment.CenterHorizontally),
                    color = ChatTeal
                )
            }

            if (state.message.isNotBlank()) {
                Text(
                    text = state.message,
                    color = ChatError,
                    style = MaterialTheme.typography.bodySmall
                )
            }

            if (!state.loadingMessages && state.messages.isEmpty() &&
                state.message.isBlank()
            ) {
                Text(
                    text = "No messages yet. Start the conversation.",
                    color = ChatMuted,
                    modifier = Modifier.padding(vertical = 16.dp)
                )
            }

            LazyColumn(
                modifier = Modifier
                    .fillMaxWidth()
                    .weight(1f),
                state = listState,
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                items(
                    items = state.messages,
                    key = { it.id }
                ) { message ->
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = if (message.isMine) {
                            Arrangement.End
                        } else {
                            Arrangement.Start
                        }
                    ) {
                        Column(
                            modifier = Modifier
                                .fillMaxWidth(0.85f)
                                .background(
                                    color = if (message.isMine) {
                                        ChatTeal
                                    } else {
                                        ChatPanel
                                    },
                                    shape = RoundedCornerShape(16.dp)
                                )
                                .padding(12.dp),
                            horizontalAlignment = if (message.isMine) {
                                Alignment.End
                            } else {
                                Alignment.Start
                            }
                        ) {
                            Text(
                                text = message.body,
                                color = if (message.isMine) {
                                    ChatNavy
                                } else {
                                    ChatWhite
                                },
                                style = MaterialTheme.typography.bodyLarge
                            )

                            Text(
                                text = message.createdAt
                                    .replace("T", " ")
                                    .take(16),
                                color = if (message.isMine) {
                                    ChatNavy.copy(alpha = 0.7f)
                                } else {
                                    ChatMuted
                                },
                                style = MaterialTheme.typography.labelSmall,
                                modifier = Modifier.padding(top = 6.dp)
                            )
                        }
                    }
                }
            }

            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                OutlinedTextField(
                    value = draft,
                    onValueChange = { draft = it },
                    modifier = Modifier.weight(1f),
                    placeholder = {
                        Text("Write a message...")
                    },
                    enabled = !state.sendingMessage,
                    maxLines = 4
                )

                Button(
                    onClick = {
                        if (draft.isNotBlank() && !state.sendingMessage) {
                            awaitingSend = true
                            viewModel.sendMessage(draft)
                        }
                    },
                    enabled = draft.isNotBlank() && !state.sendingMessage
                ) {
                    if (state.sendingMessage) {
                        CircularProgressIndicator(
                            modifier = Modifier.size(18.dp),
                            color = ChatWhite,
                            strokeWidth = 2.dp
                        )
                    } else {
                        Text("Send")
                    }
                }
            }
        }
    }
}
