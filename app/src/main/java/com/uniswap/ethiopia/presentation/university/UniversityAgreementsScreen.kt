package com.uniswap.ethiopia.presentation.university

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel

@Composable
fun UniversityAgreementsScreen(
    onLogout:()->Unit,
    viewModel:UniversityAgreementsViewModel = hiltViewModel()
) {
    val state by viewModel.state.collectAsState()
    val navy=Color(0xFF0B1220)
    val teal=Color(0xFF14B8A6)

    LaunchedEffect(Unit) { viewModel.load() }

    Surface(Modifier.fillMaxSize(),color=navy) {
        Column(Modifier.fillMaxSize().statusBarsPadding().padding(18.dp)) {
            Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.SpaceBetween) {
                Column {
                    Text("UNIVERSITY PORTAL",color=teal,fontWeight=FontWeight.Bold)
                    Text("Exchange reviews",color=Color.White,style=MaterialTheme.typography.headlineSmall,fontWeight=FontWeight.Bold)
                }
                TextButton(onClick=onLogout) { Text("Sign out",color=teal) }
            }
            Spacer(Modifier.height(12.dp))
            Text("Review exchanges involving your university. Each institution makes its own independent decision.",color=Color(0xFFB8C5D6))
            if(state.message.isNotBlank()) {
                Spacer(Modifier.height(8.dp))
                Text(state.message,color=Color(0xFFFBBF24))
            }
            if(state.loading) {
                LinearProgressIndicator(Modifier.fillMaxWidth(),color=teal)
            }
            if(!state.loading && state.agreements.isEmpty()) {
                Spacer(Modifier.height(28.dp))
                Text("No university review requests found.",color=Color.White)
            }
            LazyColumn(verticalArrangement=Arrangement.spacedBy(12.dp),contentPadding=PaddingValues(vertical=16.dp)) {
                items(state.agreements,key={it.agreementId}) { agreement ->
                    var reason by remember(agreement.agreementId) { mutableStateOf("") }
                    Card(colors=CardDefaults.cardColors(containerColor=Color(0xFF172438)),modifier=Modifier.fillMaxWidth()) {
                        Column(Modifier.padding(16.dp),verticalArrangement=Arrangement.spacedBy(8.dp)) {
                            Text("${agreement.initiatorName}  ↔  ${agreement.partnerName}",color=Color.White,fontWeight=FontWeight.Bold)
                            Text("${agreement.initiatorUniversity}  ↔  ${agreement.partnerUniversity}",color=Color(0xFFB8C5D6))
                            Text("Exchange status: ${agreement.status.replace('_',' ')}",color=teal)
                            Text("Your university: ${agreement.myUniversityDecision}",color=Color.White)
                            Text("Other university: ${agreement.otherUniversityDecision}",color=Color(0xFFB8C5D6))
                            if(agreement.canDecide && agreement.myUniversityDecision=="PENDING") {
                                OutlinedTextField(
                                    value=reason,
                                    onValueChange={reason=it},
                                    modifier=Modifier.fillMaxWidth(),
                                    label={Text("Reason (required for rejection)")},
                                    minLines=2
                                )
                                Row(horizontalArrangement=Arrangement.spacedBy(10.dp)) {
                                    Button(
                                        onClick={viewModel.decide(agreement.agreementId,"APPROVE","")},
                                        enabled=!state.loading,
                                        colors=ButtonDefaults.buttonColors(containerColor=teal)
                                    ) { Text("Approve",color=navy) }
                                    OutlinedButton(
                                        onClick={viewModel.decide(agreement.agreementId,"REJECT",reason)},
                                        enabled=!state.loading && reason.trim().length>=10
                                    ) { Text("Reject") }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
