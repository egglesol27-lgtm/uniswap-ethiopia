package com.uniswap.ethiopia.presentation.student

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel

private val AgreementNavy=Color(0xFF0B1220)
private val AgreementPanel=Color(0xFF172338)
private val AgreementTeal=Color(0xFF14B8A6)
private val AgreementWhite=Color(0xFFF8FAFC)
private val AgreementMuted=Color(0xFF9CAFC4)

@Composable
fun AgreementsScreen(onBack:()->Unit,viewModel:AgreementsViewModel=hiltViewModel()) {
    val state by viewModel.uiState.collectAsState()
    LaunchedEffect(Unit) { viewModel.load() }
    Surface(Modifier.fillMaxSize(),color=AgreementNavy) {
        Column(Modifier.fillMaxSize().statusBarsPadding().padding(18.dp)) {
            Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.SpaceBetween) {
                Text("Exchange Agreements",color=AgreementWhite,style=MaterialTheme.typography.headlineSmall,fontWeight=FontWeight.Bold)
                TextButton(onClick=onBack) { Text("Back",color=AgreementTeal) }
            }
            Spacer(Modifier.height(10.dp))
            Row(horizontalArrangement=Arrangement.spacedBy(8.dp)) {
                Button(onClick={viewModel.load()},enabled=!state.loading,colors=ButtonDefaults.buttonColors(containerColor=AgreementTeal)) { Text("Refresh") }
                if(state.loading) CircularProgressIndicator(Modifier.size(24.dp),color=AgreementTeal)
            }
            if(state.message.isNotBlank()) {
                Spacer(Modifier.height(8.dp))
                Text(state.message,color=AgreementTeal)
            }
            Spacer(Modifier.height(12.dp))
            if(!state.loading && state.agreements.isEmpty()) {
                Text("No exchange agreements yet. Discover compatible students to start an exchange.",color=AgreementMuted)
            }
            Column(Modifier.weight(1f).verticalScroll(rememberScrollState()),verticalArrangement=Arrangement.spacedBy(12.dp)) {
                state.agreements.forEach { agreement ->
                    Card(colors=CardDefaults.cardColors(containerColor=AgreementPanel),shape=RoundedCornerShape(14.dp),modifier=Modifier.fillMaxWidth()) {
                        Column(Modifier.padding(16.dp),verticalArrangement=Arrangement.spacedBy(7.dp)) {
                            Text("${agreement.initiatorName}  ↔  ${agreement.partnerName}",color=AgreementWhite,fontWeight=FontWeight.Bold)
                            Text("Status: ${agreement.status.replace('_',' ')}",color=AgreementTeal,fontWeight=FontWeight.SemiBold)
                            Text("Student A: ${agreement.initiatorDecision}  •  Student B: ${agreement.partnerDecision}",color=AgreementMuted)
                            if(agreement.myDecisionPending) {
                                Text("Your response is required.",color=AgreementWhite)
                                Row(horizontalArrangement=Arrangement.spacedBy(8.dp)) {
                                    Button(onClick={viewModel.decide(agreement.agreementId,"ACCEPT")},enabled=!state.loading,colors=ButtonDefaults.buttonColors(containerColor=AgreementTeal)) { Text("Accept") }
                                    OutlinedButton(onClick={viewModel.decide(agreement.agreementId,"DECLINE")},enabled=!state.loading) { Text("Decline",color=AgreementWhite) }
                                }
                            } else {
                                Text(if(agreement.status=="PENDING_UNIVERSITY") "Both students agreed. Awaiting university decisions." else "Your decision is not pending.",color=AgreementMuted)
                            }
                        }
                    }
                }
            }
        }
    }
}
