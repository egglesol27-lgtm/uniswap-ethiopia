package com.uniswap.ethiopia.presentation.admin

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel

@Composable
fun AdminScreen(
    onLogout: () -> Unit,
    viewModel: AdminViewModel = hiltViewModel()
) {
    var selectedSection by remember { mutableIntStateOf(0) }
    val listState = rememberLazyListState()
    val adminSections = listOf("Overview", "Universities", "Departments", "Officers")
    val state by viewModel.state.collectAsState()
    val navy = Color(0xFF0B1220)
    val teal = Color(0xFF14B8A6)

    var name by remember { mutableStateOf("") }
    var code by remember { mutableStateOf("") }
    var region by remember { mutableStateOf("") }
    var city by remember { mutableStateOf("") }

    var officerName by remember { mutableStateOf("") }
    var officerEmail by remember { mutableStateOf("") }
    var officerPassword by remember { mutableStateOf("") }
    var selectedUniversityId by remember { mutableStateOf("") }
    var universityMenuExpanded by remember { mutableStateOf(false) }

    var editingId by remember { mutableStateOf<String?>(null) }
    var editName by remember { mutableStateOf("") }
    var editCode by remember { mutableStateOf("") }
    var editRegion by remember { mutableStateOf("") }
    var editCity by remember { mutableStateOf("") }
    var departmentMenuExpanded by remember { mutableStateOf(false) }
    var departmentName by remember { mutableStateOf("") }
    var editingDepartmentId by remember { mutableStateOf<String?>(null) }
    var editingDepartmentName by remember { mutableStateOf("") }

    LaunchedEffect(Unit) {
        viewModel.load()
    }

    LaunchedEffect(state.creationVersion) {
        if (state.creationVersion > 0) {
            name = ""
            code = ""
            region = ""
            city = ""
        }
    }


    LaunchedEffect(state.updateVersion) {
        if (state.updateVersion > 0) {
            editingId = null
            editName = ""
            editCode = ""
            editRegion = ""
            editCity = ""
        }
    }

    LaunchedEffect(state.officerCreationVersion) {
        if (state.officerCreationVersion > 0) {
            officerName = ""
            officerEmail = ""
            officerPassword = ""
            selectedUniversityId = ""
        }
    }
    LaunchedEffect(state.departmentCreationVersion) {
        if (state.departmentCreationVersion > 0) {
            departmentName = ""
        }
    }

    LaunchedEffect(state.departmentUpdateVersion) {
        if (state.departmentUpdateVersion > 0) {
            editingDepartmentId = null
            editingDepartmentName = ""
        }
    }
    LaunchedEffect(selectedSection) {
        listState.scrollToItem(0)
    }

    Scaffold(
        bottomBar = {
            NavigationBar(containerColor = Color(0xFF142238)) {
                adminSections.forEachIndexed { index, label ->
                    NavigationBarItem(
                        selected = selectedSection == index,
                        onClick = { selectedSection = index },
                        icon = { Text(label.take(1), fontWeight = FontWeight.Bold) },
                        label = { Text(label, maxLines = 1, fontSize = 10.sp) },
                        colors = NavigationBarItemDefaults.colors(
                            selectedIconColor = Color(0xFF0B1220),
                            selectedTextColor = Color(0xFF14B8A6),
                            indicatorColor = Color(0xFF14B8A6),
                            unselectedIconColor = Color(0xFF9CAFC4),
                            unselectedTextColor = Color(0xFF9CAFC4)
                        )
                    )
                }
            }
        }
    ) { innerPadding ->
    Surface(
        modifier = Modifier.fillMaxSize().padding(innerPadding),
        color = navy
    ) {
        LazyColumn(
            state = listState,
            modifier = Modifier
                .fillMaxSize()
                .statusBarsPadding()
                .padding(horizontal = 18.dp),
            contentPadding = PaddingValues(top = 18.dp, bottom = 32.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)
        ) {
            item {
                Row(
                    Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween
                ) {
                    Column {
                        Text(
                            "SYSTEM ADMINISTRATION",
                            color = teal,
                            fontWeight = FontWeight.Bold
                        )
                        Text(
                            adminSections[selectedSection],
                            color = Color.White,
                            style = MaterialTheme.typography.headlineSmall,
                            fontWeight = FontWeight.Bold
                        )
                    }
                    TextButton(onClick = onLogout) {
                        Text("Sign out", color = teal)
                    }
                }
            }

            item {
                Text(
                    listOf("Monitor platform activity and statistics.", "Register and manage participating universities.", "Add and manage university departments.", "Create and manage university officers.")[selectedSection],
                    color = Color(0xFFB8C5D6)
                )
            }

            if (state.message.isNotBlank()) {
                item {
                    Text(
                        state.message,
                        color = if (
                            state.message.contains("successfully", ignoreCase = true) ||
                            state.message.contains("updated", ignoreCase = true)
                        ) teal else Color(0xFFFBBF24)
                    )
                }
            }

            if (state.loading) {
                item {
                    LinearProgressIndicator(
                        Modifier.fillMaxWidth(),
                        color = teal
                    )
                }
            }

            if (selectedSection == 0) {
            state.dashboard?.let { d ->
                item {
                    Text(
                        "PLATFORM STATISTICS",
                        color = teal,
                        fontWeight = FontWeight.Bold
                    )
                }

                item {
                    Row(
                        Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        StatCard("Users", d.users.toString(), Modifier.weight(1f))
                        StatCard("Students", d.students.toString(), Modifier.weight(1f))
                    }
                }

                item {
                    Row(
                        Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        StatCard("Officers", d.university_officers.toString(), Modifier.weight(1f))
                        StatCard("Universities", d.universities.toString(), Modifier.weight(1f))
                    }
                }

                item {
                    Row(
                        Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        StatCard("Active universities", d.active_universities.toString(), Modifier.weight(1f))
                        StatCard("Agreements", d.agreements.toString(), Modifier.weight(1f))
                    }
                }

                item {
                    Row(
                        Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        StatCard("Pending", d.pending_agreements.toString(), Modifier.weight(1f))
                        StatCard("Approved", d.approved_agreements.toString(), Modifier.weight(1f))
                        StatCard("Rejected", d.rejected_agreements.toString(), Modifier.weight(1f))
                    }
                }
            }
            }

            if (selectedSection == 1) {
            item {
                Text(
                    "REGISTER UNIVERSITY",
                    color = teal,
                    fontWeight = FontWeight.Bold
                )
            }

            item {
                Card(
                    colors = CardDefaults.cardColors(
                        containerColor = Color(0xFF172438)
                    )
                ) {
                    Column(
                        Modifier.padding(14.dp),
                        verticalArrangement = Arrangement.spacedBy(9.dp)
                    ) {
                        OutlinedTextField(
                            value = name,
                            onValueChange = { name = it },
                            modifier = Modifier.fillMaxWidth(),
                            label = { Text("University name") },
                            singleLine = true
                        )

                        OutlinedTextField(
                            value = code,
                            onValueChange = { code = it },
                            modifier = Modifier.fillMaxWidth(),
                            label = { Text("University code") },
                            singleLine = true
                        )

                        OutlinedTextField(
                            value = region,
                            onValueChange = { region = it },
                            modifier = Modifier.fillMaxWidth(),
                            label = { Text("Region") },
                            singleLine = true
                        )

                        OutlinedTextField(
                            value = city,
                            onValueChange = { city = it },
                            modifier = Modifier.fillMaxWidth(),
                            label = { Text("City") },
                            singleLine = true
                        )

                        Button(
                            onClick = {
                                viewModel.createUniversity(name, code, region, city)
                            },
                            modifier = Modifier.fillMaxWidth(),
                            enabled = !state.loading &&
                                name.isNotBlank() &&
                                code.isNotBlank() &&
                                region.isNotBlank() &&
                                city.isNotBlank(),
                            colors = ButtonDefaults.buttonColors(
                                containerColor = teal
                            )
                        ) {
                            Text("Add university", color = navy)
                        }
                    }
                }
            }

            item {
                Row(
                    Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween
                ) {
                    Text(
                        "UNIVERSITY DIRECTORY",
                        color = teal,
                        fontWeight = FontWeight.Bold
                    )
                    Text(
                        "${state.universities.size} records",
                        color = Color(0xFFB8C5D6)
                    )
                }
            }

            if (state.universities.isEmpty()) {
                item {
                    Text(
                        "No universities registered yet.",
                        color = Color(0xFFB8C5D6)
                    )
                }
            }

            items(
                items = state.universities,
                key = { university -> university.id }
            ) { university ->
                Card(
                    colors = CardDefaults.cardColors(
                        containerColor = Color(0xFF172438)
                    )
                ) {
                    Column(
                        Modifier
                            .fillMaxWidth()
                            .padding(14.dp),
                        verticalArrangement = Arrangement.spacedBy(5.dp)
                    ) {
                        Text(
                            university.name,
                            color = Color.White,
                            fontWeight = FontWeight.Bold
                        )

                        Text(
                            "${university.code} • ${university.city}, ${university.region}",
                            color = Color(0xFFB8C5D6)
                        )

                        Text(
                            if (university.is_active) "Active" else "Inactive",
                            color = if (university.is_active) teal else Color(0xFFFBBF24)
                        )

                        if (editingId == university.id) {
                            OutlinedTextField(
                                value = editName,
                                onValueChange = { editName = it },
                                label = { Text("University name") },
                                modifier = Modifier.fillMaxWidth(),
                                singleLine = true
                            )
                            OutlinedTextField(
                                value = editCode,
                                onValueChange = { editCode = it },
                                label = { Text("University code") },
                                modifier = Modifier.fillMaxWidth(),
                                singleLine = true
                            )
                            OutlinedTextField(
                                value = editRegion,
                                onValueChange = { editRegion = it },
                                label = { Text("Region") },
                                modifier = Modifier.fillMaxWidth(),
                                singleLine = true
                            )
                            OutlinedTextField(
                                value = editCity,
                                onValueChange = { editCity = it },
                                label = { Text("City") },
                                modifier = Modifier.fillMaxWidth(),
                                singleLine = true
                            )
                            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                Button(
                                    onClick = {
                                        viewModel.updateUniversity(
                                            university.id,
                                            editName,
                                            editCode,
                                            editRegion,
                                            editCity
                                        )
                                    },
                                    enabled = !state.loading &&
                                        editName.isNotBlank() &&
                                        editCode.isNotBlank() &&
                                        editRegion.isNotBlank() &&
                                        editCity.isNotBlank()
                                ) {
                                    Text("Save changes")
                                }
                                OutlinedButton(
                                    onClick = { editingId = null },
                                    enabled = !state.loading
                                ) {
                                    Text("Cancel")
                                }
                            }
                        } else {
                            OutlinedButton(
                                onClick = {
                                    editingId = university.id
                                    editName = university.name
                                    editCode = university.code
                                    editRegion = university.region
                                    editCity = university.city
                                },
                                enabled = !state.loading
                            ) {
                                Text("Edit details")
                            }
                        }

                        OutlinedButton(
                            onClick = {
                                viewModel.setUniversityActive(
                                    university.id,
                                    !university.is_active
                                )
                            },
                            enabled = !state.loading
                        ) {
                            Text(
                                if (university.is_active) "Deactivate" else "Activate"
                            )
                        }
                    }
                }
            }

            }
            if (selectedSection == 2) {
            item {
                Text(
                    "DEPARTMENT MANAGEMENT",
                    color = teal,
                    fontWeight = FontWeight.Bold
                )
            }

            item {
                Card(
                    colors = CardDefaults.cardColors(
                        containerColor = Color(0xFF172438)
                    )
                ) {
                    Column(
                        Modifier
                            .fillMaxWidth()
                            .padding(14.dp),
                        verticalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        Text(
                            "Select university",
                            color = Color.White,
                            fontWeight = FontWeight.Bold
                        )

                        Box {
                            OutlinedButton(
                                onClick = { departmentMenuExpanded = true },
                                modifier = Modifier.fillMaxWidth(),
                                enabled = !state.loading
                            ) {
                                Text(
                                    state.universities.firstOrNull {
                                        it.id == state.departmentUniversityId
                                    }?.name ?: "Choose a university"
                                )
                            }

                            DropdownMenu(
                                expanded = departmentMenuExpanded,
                                onDismissRequest = {
                                    departmentMenuExpanded = false
                                }
                            ) {
                                state.universities.forEach { university ->
                                    DropdownMenuItem(
                                        text = { Text(university.name) },
                                        onClick = {
                                            departmentMenuExpanded = false
                                            editingDepartmentId = null
                                            editingDepartmentName = ""
                                            viewModel.loadDepartments(university.id)
                                        }
                                    )
                                }
                            }
                        }

                        if (state.departmentUniversityId.isNotBlank()) {
                            OutlinedTextField(
                                value = departmentName,
                                onValueChange = { departmentName = it },
                                label = { Text("New department name") },
                                modifier = Modifier.fillMaxWidth(),
                                singleLine = true
                            )

                            Button(
                                onClick = {
                                    viewModel.createDepartment(
                                        state.departmentUniversityId,
                                        departmentName
                                    )
                                },
                                enabled = !state.loading && departmentName.isNotBlank(),
                                modifier = Modifier.fillMaxWidth()
                            ) {
                                Text("Add department")
                            }

                            HorizontalDivider(color = Color(0xFF40516A))

                            if (state.departments.isEmpty()) {
                                Text(
                                    "No departments registered for this university.",
                                    color = Color(0xFFB8C5D6)
                                )
                            }

                            state.departments.forEach { department ->
                                Column(
                                    modifier = Modifier
                                        .fillMaxWidth()
                                        .padding(vertical = 6.dp),
                                    verticalArrangement = Arrangement.spacedBy(8.dp)
                                ) {
                                    Text(
                                        department.name,
                                        color = Color.White,
                                        fontWeight = FontWeight.Bold
                                    )

                                    Text(
                                        if (department.is_active) "Active" else "Inactive",
                                        color = if (department.is_active) teal else Color(0xFFFBBF24)
                                    )

                                    if (editingDepartmentId == department.id) {
                                        OutlinedTextField(
                                            value = editingDepartmentName,
                                            onValueChange = {
                                                editingDepartmentName = it
                                            },
                                            label = { Text("Department name") },
                                            modifier = Modifier.fillMaxWidth(),
                                            singleLine = true
                                        )

                                        Row(
                                            horizontalArrangement = Arrangement.spacedBy(8.dp)
                                        ) {
                                            Button(
                                                onClick = {
                                                    viewModel.updateDepartment(
                                                        department.id,
                                                        editingDepartmentName
                                                    )
                                                },
                                                enabled = !state.loading &&
                                                    editingDepartmentName.isNotBlank()
                                            ) {
                                                Text("Save")
                                            }

                                            OutlinedButton(
                                                onClick = {
                                                    editingDepartmentId = null
                                                    editingDepartmentName = ""
                                                },
                                                enabled = !state.loading
                                            ) {
                                                Text("Cancel")
                                            }
                                        }
                                    } else {
                                        Row(
                                            horizontalArrangement = Arrangement.spacedBy(8.dp)
                                        ) {
                                            OutlinedButton(
                                                onClick = {
                                                    editingDepartmentId = department.id
                                                    editingDepartmentName = department.name
                                                },
                                                enabled = !state.loading
                                            ) {
                                                Text("Edit")
                                            }

                                            OutlinedButton(
                                                onClick = {
                                                    viewModel.setDepartmentActive(
                                                        department.id,
                                                        !department.is_active
                                                    )
                                                },
                                                enabled = !state.loading
                                            ) {
                                                Text(
                                                    if (department.is_active) {
                                                        "Deactivate"
                                                    } else {
                                                        "Activate"
                                                    }
                                                )
                                            }
                                        }
                                    }

                                    HorizontalDivider(color = Color(0xFF40516A))
                                }
                            }
                        }
                    }
                }
            }
            }
            if (selectedSection == 3) {
            item {
                Text(
                    "REGISTER UNIVERSITY OFFICER",
                    color = teal,
                    fontWeight = FontWeight.Bold
                )
            }

            item {
                Card(
                    colors = CardDefaults.cardColors(
                        containerColor = Color(0xFF172438)
                    )
                ) {
                    Column(
                        Modifier
                            .fillMaxWidth()
                            .padding(14.dp),
                        verticalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        Text(
                            "Create an officer account and assign it to one university.",
                            color = Color(0xFFB8C5D6)
                        )

                        OutlinedTextField(
                            value = officerName,
                            onValueChange = { officerName = it },
                            modifier = Modifier.fillMaxWidth(),
                            label = { Text("Officer full name") },
                            singleLine = true
                        )

                        OutlinedTextField(
                            value = officerEmail,
                            onValueChange = { officerEmail = it },
                            modifier = Modifier.fillMaxWidth(),
                            label = { Text("Officer email") },
                            singleLine = true
                        )

                        OutlinedTextField(
                            value = officerPassword,
                            onValueChange = { officerPassword = it },
                            modifier = Modifier.fillMaxWidth(),
                            label = { Text("Initial password (minimum 8 characters)") },
                            singleLine = true,
                            visualTransformation = androidx.compose.ui.text.input.PasswordVisualTransformation()
                        )

                        val activeUniversities = state.universities.filter { it.is_active }
                        val selectedUniversity = activeUniversities.firstOrNull {
                            it.id == selectedUniversityId
                        }

                        Box(Modifier.fillMaxWidth()) {
                            OutlinedButton(
                                onClick = { universityMenuExpanded = true },
                                modifier = Modifier.fillMaxWidth(),
                                enabled = activeUniversities.isNotEmpty() && !state.loading
                            ) {
                                Text(
                                    selectedUniversity?.let {
                                        "${it.name} (${it.code})"
                                    } ?: "Select assigned university"
                                )
                            }

                            DropdownMenu(
                                expanded = universityMenuExpanded,
                                onDismissRequest = { universityMenuExpanded = false }
                            ) {
                                activeUniversities.forEach { university ->
                                    DropdownMenuItem(
                                        text = {
                                            Text("${university.name} (${university.code})")
                                        },
                                        onClick = {
                                            selectedUniversityId = university.id
                                            universityMenuExpanded = false
                                        }
                                    )
                                }
                            }
                        }

                        if (activeUniversities.isEmpty()) {
                            Text(
                                "Register and activate a university before creating an officer.",
                                color = Color(0xFFFBBF24)
                            )
                        }

                        Button(
                            onClick = {
                                viewModel.createOfficer(
                                    officerName,
                                    officerEmail,
                                    officerPassword,
                                    selectedUniversityId
                                )
                            },
                            modifier = Modifier.fillMaxWidth(),
                            enabled = !state.loading &&
                                officerName.isNotBlank() &&
                                officerEmail.isNotBlank() &&
                                officerPassword.length >= 8 &&
                                selectedUniversityId.isNotBlank(),
                            colors = ButtonDefaults.buttonColors(
                                containerColor = teal
                            )
                        ) {
                            Text("Create university officer", color = navy)
                        }
                    }
                }
            }

            item {
                Row(
                    Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween
                ) {
                    Text(
                        "UNIVERSITY OFFICERS",
                        color = teal,
                        fontWeight = FontWeight.Bold
                    )
                    Text(
                        "${state.officers.size} records",
                        color = Color(0xFFB8C5D6)
                    )
                }
            }

            if (state.officers.isEmpty()) {
                item {
                    Text(
                        "No university officers registered yet.",
                        color = Color(0xFFB8C5D6)
                    )
                }
            }

            items(
                items = state.officers,
                key = { officer -> officer.id }
            ) { officer ->
                Card(
                    colors = CardDefaults.cardColors(
                        containerColor = Color(0xFF172438)
                    )
                ) {
                    Column(
                        Modifier
                            .fillMaxWidth()
                            .padding(14.dp),
                        verticalArrangement = Arrangement.spacedBy(6.dp)
                    ) {
                        Text(
                            officer.full_name,
                            color = Color.White,
                            fontWeight = FontWeight.Bold
                        )
                        Text(officer.email, color = Color(0xFFB8C5D6))
                        Text(
                            "${officer.university_name} (${officer.university_code})",
                            color = Color(0xFFB8C5D6)
                        )
                        Text(
                            if (officer.is_active) "Active" else "Inactive",
                            color = if (officer.is_active) teal else Color(0xFFFBBF24)
                        )
                        OutlinedButton(
                            onClick = {
                                viewModel.setOfficerActive(
                                    officer.id,
                                    !officer.is_active
                                )
                            },
                            enabled = !state.loading
                        ) {
                            Text(
                                if (officer.is_active) "Deactivate officer"
                                else "Activate officer"
                            )
                        }
                    }
                }

            }

            item {
                Row(
                    Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween
                ) {
                    Text(
                        "OFFICER PASSWORD RECOVERY",
                        color = teal,
                        fontWeight = FontWeight.Bold
                    )
                    TextButton(
                        onClick = { viewModel.loadOfficerRecoveryRequests() }
                    ) {
                        Text("Refresh", color = teal)
                    }
                }
            }

            if (state.recoveryMessage.isNotBlank()) {
                item {
                    Text(state.recoveryMessage, color = Color(0xFFFBBF24))
                }
            }

            if (state.officerRecoveryRequests.isEmpty()) {
                item {
                    Text(
                        "No pending officer recovery requests.",
                        color = Color(0xFFB8C5D6)
                    )
                }
            }

            items(
                items = state.officerRecoveryRequests,
                key = { request -> request.id }
            ) { request ->
                Card(
                    colors = CardDefaults.cardColors(
                        containerColor = Color(0xFF172438)
                    )
                ) {
                    Column(
                        Modifier.fillMaxWidth().padding(14.dp),
                        verticalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        Text(
                            request.fullName,
                            color = Color.White,
                            fontWeight = FontWeight.Bold
                        )
                        Text(request.email, color = Color(0xFFB8C5D6))
                        Text(
                            "Requested: ${request.requestedAt}",
                            color = Color(0xFFB8C5D6)
                        )
                        Text(
                            "Status: ${request.status}",
                            color = teal
                        )
                        Button(
                            onClick = {
                                viewModel.sendOfficerPasswordResetLink(request.id)
                            },
                            enabled = state.sendingRecoveryRequestId == null &&
                                request.status != "SENDING",
                            modifier = Modifier.fillMaxWidth(),
                            colors = ButtonDefaults.buttonColors(
                                containerColor = teal
                            )
                        ) {
                            Text(
                                if (request.status == "LINK_SENT") "Resend reset link"
                                else "Send reset link",
                                color = navy
                            )
                        }
                        if (state.sendingRecoveryRequestId == request.id) {
                            LinearProgressIndicator(
                                Modifier.fillMaxWidth(),
                                color = teal
                            )
                        }
                    }
                }
            }
            }
            }
        }
    }
    }

@Composable
private fun StatCard(
    label: String,
    value: String,
    modifier: Modifier = Modifier
) {
    Card(
        modifier = modifier,
        colors = CardDefaults.cardColors(
            containerColor = Color(0xFF172438)
        )
    ) {
        Column(
            Modifier
                .fillMaxWidth()
                .padding(12.dp),
            verticalArrangement = Arrangement.spacedBy(4.dp)
        ) {
            Text(
                value,
                color = Color.White,
                style = MaterialTheme.typography.titleLarge,
                fontWeight = FontWeight.Bold
            )
            Text(
                label,
                color = Color(0xFFB8C5D6),
                style = MaterialTheme.typography.labelSmall
            )
        }
    }
}
