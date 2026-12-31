
package com.uniswap.ethiopia.presentation.student

import androidx.compose.foundation.clickable
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

private val Navy = Color(0xFF0B1220)
private val Panel = Color(0xFF172338)
private val Teal = Color(0xFF14B8A6)
private val White = Color(0xFFF8FAFC)
private val Muted = Color(0xFF9CAFC4)

@Composable
fun StudentDashboardScreen(
    userId: String,
    onLogout: () -> Unit,
    onPreferences: () -> Unit = {},
    onDiscover: () -> Unit = {},
    onMyMatches: () -> Unit = {},
    onAgreements: () -> Unit = {},
    onNotifications: () -> Unit = {},
    onMessages: () -> Unit = {}
) {
    val sections = listOf(
        "Discover Students" to "Find compatible exchange opportunities.",
        "My Matches" to "Review students who match your preferences.",
        "Exchange Agreements" to "Track student and university decisions.",
        "Messages" to "Communicate securely with exchange partners.",
        "Notifications" to "Stay informed about exchange updates.",
        "My Profile" to "Manage your student information and preferences."
    )

    Surface(
        modifier = Modifier.fillMaxSize(),
        color = Navy
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .statusBarsPadding()
                .padding(20.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween
            ) {
                Column {
                    Text("UNISWAP ETHIOPIA", color = Teal, fontWeight = FontWeight.Bold)
                    Text("Student Dashboard", color = White, fontSize = 25.sp, fontWeight = FontWeight.Bold)
                }
                TextButton(onClick = onLogout) {
                    Text("Logout", color = Teal)
                }
            }

            Card(
                colors = CardDefaults.cardColors(containerColor = Panel),
                shape = RoundedCornerShape(16.dp)
            ) {
                Column(Modifier.padding(18.dp)) {
                    Text("Welcome back", color = Muted)
                    Text("Your exchange journey starts here.", color = White, fontSize = 18.sp, fontWeight = FontWeight.SemiBold)
                    Spacer(Modifier.height(8.dp))
                    Text("Account ID: $userId", color = Muted, fontSize = 11.sp)
                }
            }

            Text("YOUR STUDENT SPACE", color = Teal, fontWeight = FontWeight.Bold)

            sections.forEachIndexed { index, section ->
                Card(
                    modifier = Modifier.fillMaxWidth().then(
                        when (index) {
                            0 -> Modifier.clickable { onDiscover() }
                            1 -> Modifier.clickable { onMyMatches() }
                            2 -> Modifier.clickable { onAgreements() }
                            3 -> Modifier.clickable { onMessages() }
                            4 -> Modifier.clickable { onNotifications() }
                            5 -> Modifier.clickable { onPreferences() }
                            else -> Modifier
                        }
                    ),
                    colors = CardDefaults.cardColors(containerColor = Panel),
                    shape = RoundedCornerShape(14.dp)
                ) {
                    Column(Modifier.padding(16.dp)) {
                        Text(
                            "${index + 1}. ${section.first}",
                            color = White,
                            fontWeight = FontWeight.SemiBold,
                            fontSize = 17.sp
                        )
                        Spacer(Modifier.height(4.dp))
                        Text(section.second, color = Muted, fontSize = 13.sp)
                    }
                }
            }
        }
    }
}
