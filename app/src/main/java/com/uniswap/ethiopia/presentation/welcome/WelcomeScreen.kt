package com.uniswap.ethiopia.presentation.welcome

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.uniswap.ethiopia.presentation.navigation.AppRoutes

private val Navy = Color(0xFF0B1220)
private val SurfaceNavy = Color(0xFF142238)
private val Teal = Color(0xFF14B8A6)
private val MutedText = Color(0xFF9CAFC4)
private val White = Color(0xFFF8FAFC)

@Composable
fun UniSwapWelcomeScreen(
    onNavigate: (String) -> Unit
) {
    Surface(
        modifier = Modifier.fillMaxSize(),
        color = Navy
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 24.dp, vertical = 28.dp),
            verticalArrangement = Arrangement.spacedBy(24.dp)
        ) {
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                Box(
                    modifier = Modifier
                        .background(Teal, RoundedCornerShape(14.dp))
                        .padding(horizontal = 14.dp, vertical = 10.dp),
                    contentAlignment = Alignment.Center
                ) {
                    Text(
                        text = "U",
                        color = Navy,
                        fontSize = 25.sp,
                        fontWeight = FontWeight.ExtraBold
                    )
                }

                Column {
                    Text(
                        text = "UniSwap",
                        color = White,
                        fontSize = 21.sp,
                        fontWeight = FontWeight.Bold
                    )
                    Text(
                        text = "ETHIOPIA",
                        color = Teal,
                        fontSize = 10.sp,
                        fontWeight = FontWeight.Bold,
                        letterSpacing = 3.sp
                    )
                }
            }

            Spacer(modifier = Modifier.height(12.dp))

            Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
                Text(
                    text = "YOUR UNIVERSITY JOURNEY, YOUR CHOICE.",
                    color = Teal,
                    fontSize = 11.sp,
                    fontWeight = FontWeight.Bold,
                    letterSpacing = 1.5.sp
                )

                Text(
                    text = "Find your\nnext opportunity.",
                    color = White,
                    fontSize = 42.sp,
                    lineHeight = 49.sp,
                    fontWeight = FontWeight.ExtraBold
                )

                Text(
                    text = "Connect with students across Ethiopia and explore university exchange opportunities built on mutual agreement.",
                    color = MutedText,
                    fontSize = 16.sp,
                    lineHeight = 25.sp
                )
            }



            Card(
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(24.dp),
                colors = CardDefaults.cardColors(containerColor = SurfaceNavy)
            ) {
                Column(
                    modifier = Modifier.padding(22.dp),
                    verticalArrangement = Arrangement.spacedBy(14.dp)
                ) {
                    Text(
                        text = "A fair exchange starts with agreement.",
                        color = White,
                        fontSize = 20.sp,
                        lineHeight = 27.sp,
                        fontWeight = FontWeight.Bold
                    )
                    Text(
                        text = "UniSwap connects two students who want to exchange universities. Both students and both universities make their own independent decisions.",
                        color = MutedText,
                        fontSize = 14.sp,
                        lineHeight = 22.sp
                    )
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        Box(
                            modifier = Modifier
                                .background(Teal, CircleShape)
                                .padding(5.dp)
                        )
                        Text(
                            text = "Student-to-student exchange",
                            color = Teal,
                            fontSize = 12.sp,
                            fontWeight = FontWeight.SemiBold
                        )
                    }
                }
            }

            Text(
                text = "HOW IT WORKS",
                color = Teal,
                fontSize = 11.sp,
                fontWeight = FontWeight.Bold,
                letterSpacing = 1.5.sp
            )

            FeatureCard(
                number = "01",
                title = "Discover a compatible student",
                description = "Explore exchange opportunities based on university, department, year of study and academic preferences."
            )

            FeatureCard(
                number = "02",
                title = "Both students agree",
                description = "Each student independently reviews the proposed exchange and decides whether to participate."
            )

            FeatureCard(
                number = "03",
                title = "Both universities review",
                description = "Each university independently reviews and decides. The exchange is approved only when both universities approve."
            )

            Text(
                text = "EXPLORE UNISWAP",
                color = Teal,
                fontSize = 11.sp,
                fontWeight = FontWeight.Bold,
                letterSpacing = 1.5.sp
            )

            OutlinedButton(
                onClick = { onNavigate(AppRoutes.ABOUT) },
                modifier = Modifier.fillMaxWidth()
            ) {
                Text("About UniSwap", color = Teal)
            }

            OutlinedButton(
                onClick = { onNavigate(AppRoutes.HOW_IT_WORKS) },
                modifier = Modifier.fillMaxWidth()
            ) {
                Text("How It Works", color = Teal)
            }

            OutlinedButton(
                onClick = { onNavigate(AppRoutes.RULES) },
                modifier = Modifier.fillMaxWidth()
            ) {
                Text("Exchange Rules", color = Teal)
            }

            OutlinedButton(
                onClick = { onNavigate(AppRoutes.HELP) },
                modifier = Modifier.fillMaxWidth()
            ) {
                Text("Help & Support", color = Teal)
            }


            Text(
                text = "Built for students. Guided by mutual agreement.",
                modifier = Modifier.fillMaxWidth(),
                color = MutedText,
                fontSize = 12.sp,
                textAlign = TextAlign.Center
            )

            Text(
                text = "UNISWAP ETHIOPIA",
                modifier = Modifier.fillMaxWidth(),
                color = Teal,
                fontSize = 10.sp,
                fontWeight = FontWeight.Bold,
                letterSpacing = 2.sp,
                textAlign = TextAlign.Center
            )
        }
    }
}

@Composable
private fun FeatureCard(
    number: String,
    title: String,
    description: String
) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = SurfaceNavy)
    ) {
        Row(
            modifier = Modifier.padding(18.dp),
            horizontalArrangement = Arrangement.spacedBy(16.dp),
            verticalAlignment = Alignment.Top
        ) {
            Text(
                text = number,
                color = Teal,
                fontSize = 16.sp,
                fontWeight = FontWeight.ExtraBold
            )
            Column(verticalArrangement = Arrangement.spacedBy(7.dp)) {
                Text(
                    text = title,
                    color = White,
                    fontSize = 15.sp,
                    fontWeight = FontWeight.Bold
                )
                Text(
                    text = description,
                    color = MutedText,
                    fontSize = 13.sp,
                    lineHeight = 20.sp
                )
            }
        }
    }
}
