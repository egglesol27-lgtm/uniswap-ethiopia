package com.uniswap.ethiopia.presentation.student

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel

private val MatchesNavy = Color(0xFF0B1220)
private val MatchesPanel = Color(0xFF172338)
private val MatchesTeal = Color(0xFF14B8A6)
private val MatchesWhite = Color(0xFFF8FAFC)
private val MatchesMuted = Color(0xFF9CAFC4)

@Composable
fun MyMatchesScreen(
    userId: String,
    onBack: () -> Unit,
    viewModel: AgreementsViewModel = hiltViewModel()
) {
    val state by viewModel.uiState.collectAsState()

    LaunchedEffect(userId) {
        viewModel.load()
    }

    val myAgreements = state.agreements.filter {
        it.initiatorStudentId == userId || it.partnerStudentId == userId
    }

    Surface(
        modifier = Modifier.fillMaxSize(),
        color = MatchesNavy
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .padding(20.dp)
        ) {
            Text(
                text = "My Matches",
                style = MaterialTheme.typography.headlineMedium,
                color = MatchesWhite,
                fontWeight = FontWeight.Bold
            )

            Spacer(modifier = Modifier.height(8.dp))

            Text(
                text = "Students you have exchanged invitations with.",
                color = MatchesMuted,
                style = MaterialTheme.typography.bodyMedium
            )

            Spacer(modifier = Modifier.height(16.dp))

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                Button(
                    onClick = onBack,
                    colors = ButtonDefaults.buttonColors(
                        containerColor = MatchesPanel,
                        contentColor = MatchesWhite
                    )
                ) {
                    Text("Back")
                }

                Button(
                    onClick = { viewModel.load() },
                    colors = ButtonDefaults.buttonColors(
                        containerColor = MatchesTeal,
                        contentColor = MatchesNavy
                    )
                ) {
                    Text("Refresh")
                }
            }

            Spacer(modifier = Modifier.height(16.dp))

            if (state.loading) {
                CircularProgressIndicator(color = MatchesTeal)
                Spacer(modifier = Modifier.height(12.dp))
            }

            if (state.message.isNotBlank()) {
                Text(
                    text = state.message,
                    color = MatchesMuted,
                    style = MaterialTheme.typography.bodyMedium
                )
                Spacer(modifier = Modifier.height(12.dp))
            }

            if (!state.loading && myAgreements.isEmpty()) {
                Text(
                    text = "No matches yet. Discover compatible students and send an invitation to get started.",
                    color = MatchesMuted,
                    style = MaterialTheme.typography.bodyLarge
                )
            }

            myAgreements.forEach { agreement ->
                val isInitiator = agreement.initiatorStudentId == userId
                val otherStudentName = if (isInitiator) {
                    agreement.partnerName
                } else {
                    agreement.initiatorName
                }
                val direction = if (isInitiator) {
                    "You sent the invitation"
                } else {
                    "You received the invitation"
                }
                val status = when (agreement.status.uppercase()) {
                    "PENDING_STUDENT" -> if (agreement.myDecisionPending) {
                        "Your response is required"
                    } else {
                        "Waiting for the other student"
                    }
                    "PENDING_UNIVERSITY" -> "Both students agreed - awaiting university review"
                    "REJECTED" -> "Exchange invitation declined"
                    "APPROVED" -> "Exchange approved"
                    else -> agreement.status.replace("_", " ")
                }

                Card(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(bottom = 12.dp),
                    colors = CardDefaults.cardColors(
                        containerColor = MatchesPanel
                    )
                ) {
                    Column(modifier = Modifier.padding(16.dp)) {
                        Text(
                            text = otherStudentName,
                            color = MatchesWhite,
                            style = MaterialTheme.typography.titleLarge,
                            fontWeight = FontWeight.Bold
                        )

                        Spacer(modifier = Modifier.height(6.dp))

                        Text(
                            text = direction,
                            color = MatchesTeal,
                            style = MaterialTheme.typography.bodyMedium
                        )

                        Spacer(modifier = Modifier.height(10.dp))

                        Text(
                            text = "Status: $status",
                            color = MatchesWhite,
                            style = MaterialTheme.typography.bodyMedium
                        )

                        Spacer(modifier = Modifier.height(6.dp))

                        Text(
                            text = "Your decision: ${if (isInitiator) agreement.initiatorDecision else agreement.partnerDecision}",
                            color = MatchesMuted,
                            style = MaterialTheme.typography.bodySmall
                        )

                        Text(
                            text = "Other student's decision: ${if (isInitiator) agreement.partnerDecision else agreement.initiatorDecision}",
                            color = MatchesMuted,
                            style = MaterialTheme.typography.bodySmall
                        )
                    }
                }
            }
        }
    }
}