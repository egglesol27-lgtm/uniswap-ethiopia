
package com.uniswap.ethiopia.presentation.navigation

import androidx.compose.runtime.Composable
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationBarItemDefaults
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.sp
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import com.uniswap.ethiopia.data.local.SecureTokenStore
import com.uniswap.ethiopia.presentation.auth.LoginScreen
import com.uniswap.ethiopia.presentation.auth.ChangeTemporaryPasswordScreen
import com.uniswap.ethiopia.presentation.auth.RegisterScreen
import com.uniswap.ethiopia.presentation.auth.PasswordRecoveryScreen
import com.uniswap.ethiopia.presentation.components.PublicInfoScreen
import com.uniswap.ethiopia.presentation.components.PublicPageSection
import com.uniswap.ethiopia.presentation.student.StudentDashboardScreen
import com.uniswap.ethiopia.presentation.student.ExchangePreferencesScreen
import com.uniswap.ethiopia.presentation.student.DiscoverStudentsScreen
import com.uniswap.ethiopia.presentation.student.AgreementsScreen
import com.uniswap.ethiopia.presentation.student.MyMatchesScreen
import com.uniswap.ethiopia.presentation.student.NotificationsScreen
import com.uniswap.ethiopia.presentation.student.MessagingScreen
import com.uniswap.ethiopia.presentation.student.ChatScreen
import com.uniswap.ethiopia.presentation.welcome.UniSwapWelcomeScreen
import com.uniswap.ethiopia.presentation.university.UniversityAgreementsScreen
import com.uniswap.ethiopia.presentation.admin.AdminScreen
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.ViewModel
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject

@HiltViewModel
class StudentSessionViewModel @Inject constructor(
    private val tokenStore: SecureTokenStore
) : ViewModel() {
    fun logout() {
        tokenStore.clear()
    }
}

object AppRoutes {
    const val WELCOME = "welcome"
    const val ABOUT = "about"
    const val HOW_IT_WORKS = "how_it_works"
    const val RULES = "rules"
    const val HELP = "help"
    const val REGISTER = "register"
    const val LOGIN = "login"
    const val PASSWORD_RECOVERY = "auth/password-recovery"
    const val CHANGE_TEMPORARY_PASSWORD = "auth/change-temporary-password"
    const val PREFERENCES = "student/preferences"
    const val DISCOVER = "student/discover"
    const val AGREEMENTS = "student/agreements"
    const val NOTIFICATIONS = "student/notifications"
    const val MESSAGES = "student/messages"
    const val CHAT = "student/messages/{agreementId}"

    fun chat(agreementId: String) = "student/messages/$agreementId"

    const val MY_MATCHES = "student/matches/{userId}"
    fun myMatches(userId: String) = "student/matches/$userId"
    const val UNIVERSITY = "university/agreements"
    const val ADMIN = "admin/dashboard"
    const val STUDENT = "student/{userId}"
    fun student(userId: String) = "student/$userId"
}

@Composable
fun UniSwapNavigation() {
    val navController = rememberNavController()
    val backStackEntry by navController.currentBackStackEntryAsState()
    val currentRoute = backStackEntry?.destination?.route

    val publicItems = listOf(
        Triple("Home", AppRoutes.WELCOME, "H"),
        Triple("About", AppRoutes.ABOUT, "A"),
        Triple("How It Works", AppRoutes.HOW_IT_WORKS, "W"),
        Triple("Rules", AppRoutes.RULES, "R"),
        Triple("Help", AppRoutes.HELP, "?"),
        Triple("Sign In", AppRoutes.LOGIN, "→")
    )

    Scaffold(
        bottomBar = {
            if (publicItems.any { it.second == currentRoute } && currentRoute != AppRoutes.LOGIN) {
                NavigationBar(
                    containerColor = Color(0xFF142238)
                ) {
                    publicItems.forEach { (label, route, abbreviation) ->
                        NavigationBarItem(
                            selected = currentRoute == route,
                            onClick = {
                                navController.navigate(route) {
                                    popUpTo(AppRoutes.WELCOME) {
                                        inclusive = false
                                    }
                                    launchSingleTop = true
                                }
                            },
                            icon = {
                                Text(
                                    text = abbreviation,
                                    fontWeight = androidx.compose.ui.text.font.FontWeight.Bold
                                )
                            },
                            label = {
                                Text(
                                    text = label,
                                    maxLines = 1,
                                    fontSize = 10.sp
                                )
                            },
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
        }
    ) { innerPadding ->
        NavHost(
            navController = navController,
            modifier = Modifier.padding(innerPadding),
            startDestination = AppRoutes.WELCOME
        ) {
        composable(AppRoutes.WELCOME) {
            UniSwapWelcomeScreen(
                onNavigate = { navController.navigate(it) }
            )
        }

        composable(AppRoutes.ABOUT) {
            PublicInfoScreen(
                title = "About UniSwap",
                introduction = "UniSwap Ethiopia connects students interested in exchanging university placements.",
                sections = listOf(
                    PublicPageSection("Our Purpose", "We connect students interested in mutually agreed exchanges."),
                    PublicPageSection("Independent Decisions", "Both students and both universities make independent decisions."),
                    PublicPageSection("Our Principle", "Both students must agree before university review; both universities must approve for final approval.")
                ),
                onBack = { navController.popBackStack() }
            )
        }

        composable(AppRoutes.HOW_IT_WORKS) {
            PublicInfoScreen(
                title = "How It Works",
                introduction = "An exchange involves exactly two students and four independent decisions.",
                sections = listOf(
                    PublicPageSection("01 — Discover", "Students explore compatible exchange opportunities."),
                    PublicPageSection("02 — Student Agreement", "Both students independently accept before university review."),
                    PublicPageSection("03 — University Review", "Each university independently reviews the exchange."),
                    PublicPageSection("04 — Final Approval", "Both universities must approve.")
                ),
                onBack = { navController.popBackStack() }
            )
        }

        composable(AppRoutes.RULES) {
            PublicInfoScreen(
                title = "Exchange Rules",
                introduction = "Every exchange must follow platform and university requirements.",
                sections = listOf(
                    PublicPageSection("Two Students Only", "An exchange involves exactly two distinct students."),
                    PublicPageSection("Mutual Agreement", "Both students must agree before university review."),
                    PublicPageSection("Independent Approval", "Each university decides only for its own institution."),
                    PublicPageSection("Accurate Information", "Students must provide accurate academic and university information."),
                    PublicPageSection("No Guaranteed Exchange", "A match does not guarantee approval.")
                ),
                onBack = { navController.popBackStack() }
            )
        }

        composable(AppRoutes.HELP) {
            PublicInfoScreen(
                title = "Help & Support",
                introduction = "Guidance for using UniSwap Ethiopia.",
                sections = listOf(
                    PublicPageSection("Account", "Register with accurate student information."),
                    PublicPageSection("Finding an Exchange", "Complete preferences after signing in."),
                    PublicPageSection("Decisions", "Track student and university decisions in your account.")
                ),
                onBack = { navController.popBackStack() }
            )
        }

        composable(AppRoutes.REGISTER) {
            RegisterScreen(
                onBack = { navController.popBackStack() },
                onLogin = { navController.navigate(AppRoutes.LOGIN) }
            )
        }

        composable(AppRoutes.LOGIN) {
            LoginScreen(
                onBack = { navController.popBackStack() },
                onRegister = { navController.navigate(AppRoutes.REGISTER) },
                onForgotPassword = { navController.navigate(AppRoutes.PASSWORD_RECOVERY) },
                onLoginSuccess = { userId, role, mustChangePassword ->
                    if (mustChangePassword) {
                        navController.navigate(AppRoutes.CHANGE_TEMPORARY_PASSWORD) {
                            popUpTo(AppRoutes.WELCOME) { inclusive = false }
                            launchSingleTop = true
                        }
                    } else {
                        navController.navigate(
                            when (role) {
                                "UNIVERSITY_OFFICER" -> AppRoutes.UNIVERSITY
                                "SYSTEM_ADMIN" -> AppRoutes.ADMIN
                                else -> AppRoutes.student(userId)
                            }
                        ) {
                            popUpTo(AppRoutes.WELCOME) { inclusive = false }
                            launchSingleTop = true
                        }
                    }
                }
            )
        }

        composable(AppRoutes.PASSWORD_RECOVERY) {
            PasswordRecoveryScreen(
                onBack = { navController.popBackStack() }
            )
        }

        composable(AppRoutes.CHANGE_TEMPORARY_PASSWORD) {
            ChangeTemporaryPasswordScreen(
                onPasswordChanged = { userId, role ->
                    navController.navigate(
                        when (role) {
                            "UNIVERSITY_OFFICER" -> AppRoutes.UNIVERSITY
                            "SYSTEM_ADMIN" -> AppRoutes.ADMIN
                            else -> AppRoutes.student(userId)
                        }
                    ) {
                        popUpTo(AppRoutes.CHANGE_TEMPORARY_PASSWORD) { inclusive = true }
                        launchSingleTop = true
                    }
                }
            )
        }

        composable(
            route = AppRoutes.STUDENT,
            arguments = listOf(navArgument("userId") { type = NavType.StringType })
        ) { entry ->
            val userId = entry.arguments?.getString("userId").orEmpty()
            val sessionViewModel: StudentSessionViewModel = hiltViewModel()

            StudentDashboardScreen(
                userId = userId,
                onPreferences = { navController.navigate(AppRoutes.PREFERENCES) },
                onDiscover = { navController.navigate(AppRoutes.DISCOVER) },
                onMyMatches = { navController.navigate(AppRoutes.myMatches(userId)) },
                onAgreements = { navController.navigate(AppRoutes.AGREEMENTS) },
                onNotifications = { navController.navigate(AppRoutes.NOTIFICATIONS) },
                onMessages = { navController.navigate(AppRoutes.MESSAGES) },
                onLogout = {
                    sessionViewModel.logout()
                    navController.navigate(AppRoutes.WELCOME) {
                        popUpTo(0) { inclusive = true }
                        launchSingleTop = true
                    }
                }
            )
        }

        composable(AppRoutes.PREFERENCES) {
            ExchangePreferencesScreen(onBack = { navController.popBackStack() })
        }

        composable(AppRoutes.DISCOVER) {
            DiscoverStudentsScreen(onBack = { navController.popBackStack() })
        }

        composable(AppRoutes.AGREEMENTS) {
            AgreementsScreen(onBack = { navController.popBackStack() })
        }

        composable(AppRoutes.NOTIFICATIONS) {
            NotificationsScreen(onBack = { navController.popBackStack() })
        }

        // Actual messaging conversation list
        composable(AppRoutes.MESSAGES) {
            MessagingScreen(
                onBack = { navController.popBackStack() },
                onConversationClick = { agreementId ->
                    navController.navigate(AppRoutes.chat(agreementId))
                }
            )
        }

        // Actual chat screen
        composable(
            route = AppRoutes.CHAT,
            arguments = listOf(
                navArgument("agreementId") { type = NavType.StringType }
            )
        ) { entry ->
            val agreementId = entry.arguments?.getString("agreementId").orEmpty()

            ChatScreen(
                agreementId = agreementId,
                onBack = { navController.popBackStack() }
            )
        }

        composable(
            route = AppRoutes.MY_MATCHES,
            arguments = listOf(navArgument("userId") { type = NavType.StringType })
        ) { entry ->
            val studentId = entry.arguments?.getString("userId").orEmpty()
            MyMatchesScreen(
                userId = studentId,
                onBack = { navController.popBackStack() }
            )
        }

        composable(AppRoutes.ADMIN) {
            val sessionViewModel: StudentSessionViewModel = hiltViewModel()

            AdminScreen(
                onLogout = {
                    sessionViewModel.logout()
                    navController.navigate(AppRoutes.WELCOME) {
                        popUpTo(0) { inclusive = true }
                        launchSingleTop = true
                    }
                }
            )
        }

        composable(AppRoutes.UNIVERSITY) {
            val sessionViewModel: StudentSessionViewModel = hiltViewModel()

            UniversityAgreementsScreen(
                onLogout = {
                    sessionViewModel.logout()
                    navController.navigate(AppRoutes.WELCOME) {
                        popUpTo(0) { inclusive = true }
                        launchSingleTop = true
                    }
                }
            )
        }
    }
    }
}