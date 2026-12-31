package com.uniswap.ethiopia.presentation.student

import androidx.compose.foundation.background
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

private val ExchangeNavy=Color(0xFF0B1220)
private val ExchangePanel=Color(0xFF172338)
private val ExchangeTeal=Color(0xFF14B8A6)
private val ExchangeWhite=Color(0xFFF8FAFC)
private val ExchangeMuted=Color(0xFF9CAFC4)

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ExchangePreferencesScreen(onBack:()->Unit,viewModel:ExchangeViewModel= hiltViewModel()){
    val state by viewModel.state.collectAsState()
    var universityMenu by remember{mutableStateOf(false)}
    var departmentMenu by remember{mutableStateOf(false)}
    val university=state.universities.firstOrNull{it.id==state.universityId}
    val department=state.departments.firstOrNull{it.id==state.departmentId}
    Surface(Modifier.fillMaxSize(),color=ExchangeNavy){
        Column(Modifier.fillMaxSize().statusBarsPadding().verticalScroll(rememberScrollState()).padding(20.dp),verticalArrangement=Arrangement.spacedBy(14.dp)){
            TextButton(onClick=onBack){Text("← Back",color=ExchangeTeal)}
            Text("Exchange Preferences",style=MaterialTheme.typography.headlineSmall,color=ExchangeWhite,fontWeight=FontWeight.Bold)
            Text("Choose the university and academic placement you want to exchange into.",color=ExchangeMuted)
            if(state.preferencesLocked){
                Text("Both universities have approved your exchange. Your exchange preferences are locked and can no longer be changed.",color=ExchangeTeal)
            }
            ExposedDropdownMenuBox(expanded=universityMenu && !state.preferencesLocked,onExpandedChange={if(!state.preferencesLocked)universityMenu=!universityMenu}){
                OutlinedTextField(value=university?.name ?: "Choose target university",onValueChange={},readOnly=true,enabled=!state.preferencesLocked,label={Text("Desired university")},trailingIcon={ExposedDropdownMenuDefaults.TrailingIcon(universityMenu)},modifier=Modifier.menuAnchor(ExposedDropdownMenuAnchorType.PrimaryNotEditable).fillMaxWidth(),colors=exchangeFieldColors())
                ExposedDropdownMenu(expanded=universityMenu,onDismissRequest={universityMenu=false}){
                    state.universities.forEach{u->DropdownMenuItem(text={Text(u.name)},enabled=!state.preferencesLocked,onClick={viewModel.selectUniversity(u.id);universityMenu=false})}
                }
            }
            ExposedDropdownMenuBox(expanded=departmentMenu && !state.preferencesLocked,onExpandedChange={if(!state.preferencesLocked)departmentMenu=!departmentMenu&&state.departments.isNotEmpty()}){
                OutlinedTextField(value=department?.name ?: "Choose target department",onValueChange={},readOnly=true,enabled=!state.preferencesLocked,label={Text("Desired department")},trailingIcon={ExposedDropdownMenuDefaults.TrailingIcon(departmentMenu)},modifier=Modifier.menuAnchor(ExposedDropdownMenuAnchorType.PrimaryNotEditable).fillMaxWidth(),colors=exchangeFieldColors())
                ExposedDropdownMenu(expanded=departmentMenu,onDismissRequest={departmentMenu=false}){
                    state.departments.forEach{d->DropdownMenuItem(text={Text(d.name)},enabled=!state.preferencesLocked,onClick={viewModel.selectDepartment(d.id);departmentMenu=false})}
                }
            }
            OutlinedTextField(state.year,viewModel::updateYear,enabled=!state.preferencesLocked,label={Text("Desired year of study (1–10)")},modifier=Modifier.fillMaxWidth(),colors=exchangeFieldColors())
            OutlinedTextField(state.semester,viewModel::updateSemester,enabled=!state.preferencesLocked,label={Text("Desired semester (1–3)")},modifier=Modifier.fillMaxWidth(),colors=exchangeFieldColors())

            OutlinedTextField(state.campus,viewModel::updateCampus,enabled=!state.preferencesLocked,label={Text("Preferred campus (optional)")},modifier=Modifier.fillMaxWidth(),colors=exchangeFieldColors())
            state.message?.let{Text(it,color=ExchangeTeal)}
            Button(onClick=viewModel::savePreferences,enabled=!state.loading && !state.preferencesLocked,modifier=Modifier.fillMaxWidth(),colors=ButtonDefaults.buttonColors(containerColor=ExchangeTeal),shape=RoundedCornerShape(12.dp)){
                Text(if(state.loading)"Saving…" else "Save Exchange Preferences",color=ExchangeNavy,fontWeight=FontWeight.Bold)
            }
        }
    }
}

@Composable
fun DiscoverStudentsScreen(onBack:()->Unit,viewModel:ExchangeViewModel= hiltViewModel()){
    val state by viewModel.state.collectAsState()
    LaunchedEffect(Unit){viewModel.discover()}
    Surface(Modifier.fillMaxSize(),color=ExchangeNavy){
        Column(Modifier.fillMaxSize().statusBarsPadding().padding(20.dp)){
            TextButton(onClick=onBack){Text("← Back",color=ExchangeTeal)}
            Text("Discover Students",style=MaterialTheme.typography.headlineSmall,color=ExchangeWhite,fontWeight=FontWeight.Bold)
            Text("Students with reciprocal exchange preferences.",color=ExchangeMuted)
            Spacer(Modifier.height(12.dp))
            if(state.loading) CircularProgressIndicator(color=ExchangeTeal)
            state.message?.let{Text(it,color=ExchangeMuted,modifier=Modifier.padding(vertical=12.dp))}
            Column(Modifier.weight(1f).verticalScroll(rememberScrollState()),verticalArrangement=Arrangement.spacedBy(12.dp)){
                state.matches.forEach{match->
                    Card(colors=CardDefaults.cardColors(containerColor=ExchangePanel),shape=RoundedCornerShape(14.dp),modifier=Modifier.fillMaxWidth()){
                        Column(Modifier.padding(16.dp),verticalArrangement=Arrangement.spacedBy(5.dp)){
                            Text(match.fullName,color=ExchangeWhite,fontWeight=FontWeight.Bold,style=MaterialTheme.typography.titleMedium)
                            Text(match.university,color=ExchangeTeal)
                            Text(match.department,color=ExchangeMuted)
                            Text("Year ${match.year} • Semester ${match.semester} • CGPA ${match.cgpa}",color=ExchangeMuted)
                            Text("Potential reciprocal match — not an approved exchange.",color=ExchangeTeal,style=MaterialTheme.typography.labelSmall)
                            val agreementStatus=state.agreementStatuses[match.studentId]
                            Button(
                                onClick={viewModel.inviteToExchange(match.studentId)},
                                enabled=agreementStatus==null && state.invitingStudentId==null,
                                modifier=Modifier.fillMaxWidth(),
                                colors=ButtonDefaults.buttonColors(containerColor=ExchangeTeal),
                                shape=RoundedCornerShape(10.dp)
                            ){
                                Text(
                                    when {
                                        agreementStatus!=null -> agreementStatus
                                        state.invitingStudentId==match.studentId -> "Sending…"
                                        else -> "Invite to Exchange"
                                    },
                                    color=ExchangeNavy,
                                    fontWeight=FontWeight.Bold
                                )
                            }
                        }
                    }
                }
            }
            OutlinedButton(onClick=viewModel::discover,modifier=Modifier.fillMaxWidth()){
                Text("Refresh Matches",color=ExchangeTeal)
            }
        }
    }
}

@Composable
private fun exchangeFieldColors()=OutlinedTextFieldDefaults.colors(
    focusedTextColor=ExchangeWhite,unfocusedTextColor=ExchangeWhite,
    focusedLabelColor=ExchangeTeal,unfocusedLabelColor=ExchangeMuted,
    focusedBorderColor=ExchangeTeal,unfocusedBorderColor=ExchangeMuted,
    cursorColor=ExchangeTeal
)
