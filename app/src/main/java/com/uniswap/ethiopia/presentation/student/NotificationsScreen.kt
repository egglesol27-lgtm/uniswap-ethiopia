package com.uniswap.ethiopia.presentation.student

import androidx.compose.foundation.background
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

private val NotificationsNavy = Color(0xFF0B1220)
private val NotificationsPanel = Color(0xFF172338)
private val NotificationsTeal = Color(0xFF14B8A6)
private val NotificationsWhite = Color(0xFFF8FAFC)
private val NotificationsMuted = Color(0xFF9CAFC4)

@Composable
fun NotificationsScreen(
    onBack: () -> Unit,
    viewModel: NotificationsViewModel = hiltViewModel()
) {
    val state by viewModel.uiState.collectAsState()

    LaunchedEffect(Unit) {
        viewModel.load()
    }

    Surface(
        modifier = Modifier.fillMaxSize(),
        color = NotificationsNavy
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
                        "Notifications",
                        color = NotificationsWhite,
                        style = MaterialTheme.typography.headlineSmall,
                        fontWeight = FontWeight.Bold
                    )
                    Text(
                        "${state.unreadCount} unread",
                        color = NotificationsMuted
                    )
                }

                if (state.unreadCount > 0) {
                    TextButton(onClick = viewModel::markAllRead) {
                        Text("Mark all read", color = NotificationsTeal)
                    }
                }
            }

            if (state.loading) {
                CircularProgressIndicator(color = NotificationsTeal)
            }

            if (state.message.isNotBlank()) {
                Text(state.message, color = Color(0xFFFCA5A5))
            }

            if (!state.loading && state.notifications.isEmpty()) {
                Text(
                    "You're all caught up. No notifications yet.",
                    color = NotificationsMuted,
                    modifier = Modifier.padding(vertical = 24.dp)
                )
            }

            LazyColumn(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                items(state.notifications, key = { it.id }) { notification ->
                    Card(
                        modifier = Modifier.fillMaxWidth(),
                        shape = RoundedCornerShape(14.dp),
                        colors = CardDefaults.cardColors(
                            containerColor = NotificationsPanel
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
                                    notification.title,
                                    color = NotificationsWhite,
                                    fontWeight = FontWeight.SemiBold,
                                    modifier = Modifier.weight(1f)
                                )
                                if (!notification.isRead) {
                                    Text(
                                        "NEW",
                                        color = NotificationsTeal,
                                        fontWeight = FontWeight.Bold
                                    )
                                }
                            }

                            Text(
                                notification.message,
                                color = NotificationsMuted
                            )

                            Text(
                                notification.createdAt,
                                color = NotificationsMuted,
                                style = MaterialTheme.typography.labelSmall
                            )

                            if (!notification.isRead) {
                                Button(
                                    onClick = { viewModel.markRead(notification.id) }
                                ) {
                                    Text("Mark as read")
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
