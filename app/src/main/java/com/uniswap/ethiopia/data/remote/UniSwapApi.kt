
package com.uniswap.ethiopia.data.remote

import com.uniswap.ethiopia.data.remote.dto.AuthResponseDto
import com.uniswap.ethiopia.data.remote.dto.OfficerRecoveryRequestsResponseDto
import com.uniswap.ethiopia.data.remote.dto.RecoveryMessageResponseDto
import com.uniswap.ethiopia.data.remote.dto.PasswordResetCompleteRequestDto
import com.uniswap.ethiopia.data.remote.dto.PasswordRecoveryRequestDto
import com.uniswap.ethiopia.data.remote.dto.DepartmentsResponseDto
import com.uniswap.ethiopia.data.remote.dto.LoginRequestDto
import com.uniswap.ethiopia.data.remote.dto.TemporaryPasswordRequestDto
import com.uniswap.ethiopia.data.remote.dto.RegisterStudentRequestDto
import com.uniswap.ethiopia.data.remote.dto.UniversitiesResponseDto
import com.uniswap.ethiopia.data.remote.dto.PreferenceRequestDto
import com.uniswap.ethiopia.data.remote.dto.PreferenceResponseDto
import com.uniswap.ethiopia.data.remote.dto.PreferenceMessageDto
import com.uniswap.ethiopia.data.remote.dto.MatchesResponseDto
import com.uniswap.ethiopia.data.remote.dto.CreateAgreementRequestDto
import com.uniswap.ethiopia.data.remote.dto.AgreementDecisionRequestDto
import com.uniswap.ethiopia.data.remote.dto.AgreementDecisionResponseDto
import com.uniswap.ethiopia.data.remote.dto.AgreementsResponseDto
import com.uniswap.ethiopia.data.remote.dto.UniversityAgreementsResponseDto
import com.uniswap.ethiopia.data.remote.dto.UniversityDecisionResponseDto
import com.uniswap.ethiopia.data.remote.dto.AdminDashboardDto
import com.uniswap.ethiopia.data.remote.dto.AdminUniversityDto
import com.uniswap.ethiopia.data.remote.dto.AdminUniversitiesResponseDto
import com.uniswap.ethiopia.data.remote.dto.CreateUniversityRequestDto
import com.uniswap.ethiopia.data.remote.dto.UniversityStatusRequestDto
import com.uniswap.ethiopia.data.remote.dto.UniversityStatusResponseDto
import com.uniswap.ethiopia.data.remote.dto.AdminOfficersResponseDto
import com.uniswap.ethiopia.data.remote.dto.AdminOfficerDto
import com.uniswap.ethiopia.data.remote.dto.CreateOfficerRequestDto
import com.uniswap.ethiopia.data.remote.dto.OfficerStatusResponseDto
import com.uniswap.ethiopia.data.remote.dto.AdminDepartmentDto
import com.uniswap.ethiopia.data.remote.dto.AdminDepartmentsResponseDto
import com.uniswap.ethiopia.data.remote.dto.CreateDepartmentRequestDto
import com.uniswap.ethiopia.data.remote.dto.DepartmentStatusResponseDto
import com.uniswap.ethiopia.data.remote.dto.NotificationsResponseDto
import com.uniswap.ethiopia.data.remote.dto.NotificationReadResponseDto
import com.uniswap.ethiopia.data.remote.dto.ConversationsResponseDto
import com.uniswap.ethiopia.data.remote.dto.MessagesResponseDto
import com.uniswap.ethiopia.data.remote.dto.SendMessageRequestDto
import com.uniswap.ethiopia.data.remote.dto.SendMessageResponseDto
import com.uniswap.ethiopia.data.remote.dto.MarkMessagesReadResponseDto

import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.Header
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Path

interface UniSwapApi {

    @GET("admin/dashboard")
    suspend fun getAdminDashboard(
        @Header("Authorization") token: String
    ): AdminDashboardDto

    @GET("admin/universities")
    suspend fun getAdminUniversities(
        @Header("Authorization") token: String
    ): AdminUniversitiesResponseDto

    @POST("admin/universities")
    suspend fun createAdminUniversity(
        @Header("Authorization") token: String,
        @Body request: CreateUniversityRequestDto
    ): AdminUniversityDto

    @PUT("admin/universities/{id}")
    suspend fun updateAdminUniversity(
        @Header("Authorization") token: String,
        @Path("id") id: String,
        @Body request: CreateUniversityRequestDto
    ): AdminUniversityDto

    @GET("admin/officers")
    suspend fun getAdminOfficers(
        @Header("Authorization") token: String
    ): AdminOfficersResponseDto

    @POST("admin/officers")
    suspend fun createAdminOfficer(
        @Header("Authorization") token: String,
        @Body request: CreateOfficerRequestDto
    ): AdminOfficerDto

    @retrofit2.http.PATCH("admin/officers/{id}/status")
    suspend fun setAdminOfficerStatus(
        @Header("Authorization") token: String,
        @Path("id") id: String,
        @Body request: UniversityStatusRequestDto
    ): OfficerStatusResponseDto

    @retrofit2.http.PATCH("admin/universities/{id}/status")
    suspend fun setAdminUniversityStatus(
        @Header("Authorization") token: String,
        @Path("id") id: String,
        @Body request: UniversityStatusRequestDto
    ): UniversityStatusResponseDto

    @GET("admin/universities/{id}/departments")
    suspend fun getAdminDepartments(
        @Header("Authorization") token: String,
        @Path("id") universityId: String
    ): AdminDepartmentsResponseDto

    @POST("admin/universities/{id}/departments")
    suspend fun createAdminDepartment(
        @Header("Authorization") token: String,
        @Path("id") universityId: String,
        @Body request: CreateDepartmentRequestDto
    ): AdminDepartmentDto

    @PUT("admin/departments/{id}")
    suspend fun updateAdminDepartment(
        @Header("Authorization") token: String,
        @Path("id") id: String,
        @Body request: CreateDepartmentRequestDto
    ): AdminDepartmentDto

    @retrofit2.http.PATCH("admin/departments/{id}/status")
    suspend fun setAdminDepartmentStatus(
        @Header("Authorization") token: String,
        @Path("id") id: String,
        @Body request: UniversityStatusRequestDto
    ): DepartmentStatusResponseDto

    @POST("agreements")
    suspend fun createAgreement(
        @Header("Authorization") token: String,
        @Body request: CreateAgreementRequestDto
    ): AgreementDecisionResponseDto

    @GET("agreements/university")
    suspend fun getUniversityAgreements(
        @Header("Authorization") token: String
    ): UniversityAgreementsResponseDto

    @POST("agreements/{id}/university-decision")
    suspend fun decideUniversityAgreement(
        @Header("Authorization") token: String,
        @Path("id") agreementId: String,
        @Body request: AgreementDecisionRequestDto
    ): UniversityDecisionResponseDto

    @GET("agreements")
    suspend fun getAgreements(
        @Header("Authorization") token: String
    ): AgreementsResponseDto

    @POST("agreements/{id}/decision")
    suspend fun decideAgreement(
        @Header("Authorization") token: String,
        @Path("id") agreementId: String,
        @Body request: AgreementDecisionRequestDto
    ): AgreementDecisionResponseDto

    @GET("preferences/me")
    suspend fun getMyPreferences(
        @Header("Authorization") token: String
    ): PreferenceResponseDto

    @retrofit2.http.PUT("preferences/me")
    suspend fun savePreferences(
        @Header("Authorization") token: String,
        @Body request: PreferenceRequestDto
    ): PreferenceMessageDto

    @GET("matching")
    suspend fun discoverMatches(
        @Header("Authorization") token: String
    ): MatchesResponseDto

    @GET("notifications")
    suspend fun getNotifications(
        @Header("Authorization") token: String
    ): NotificationsResponseDto

    @retrofit2.http.PATCH("notifications/{id}/read")
    suspend fun markNotificationRead(
        @Header("Authorization") token: String,
        @Path("id") id: String
    ): NotificationReadResponseDto

    @retrofit2.http.PATCH("notifications/read-all")
    suspend fun markAllNotificationsRead(
        @Header("Authorization") token: String
    ): NotificationReadResponseDto

    // Messaging

    @GET("messages/conversations")
    suspend fun getConversations(
        @Header("Authorization") token: String
    ): ConversationsResponseDto

    @GET("messages/conversations/{agreementId}")
    suspend fun getMessages(
        @Header("Authorization") token: String,
        @Path("agreementId") agreementId: String
    ): MessagesResponseDto

    @POST("messages/conversations/{agreementId}")
    suspend fun sendMessage(
        @Header("Authorization") token: String,
        @Path("agreementId") agreementId: String,
        @Body request: SendMessageRequestDto
    ): SendMessageResponseDto

    @retrofit2.http.PATCH("messages/conversations/{agreementId}/read")
    suspend fun markMessagesRead(
        @Header("Authorization") token: String,
        @Path("agreementId") agreementId: String
    ): MarkMessagesReadResponseDto

    @GET("universities")
    suspend fun getUniversities(): UniversitiesResponseDto

    @GET("universities/{id}/departments")
    suspend fun getDepartments(
        @Path("id") universityId: String
    ): DepartmentsResponseDto

    @POST("auth/register")
    suspend fun registerStudent(
        @Body request: RegisterStudentRequestDto
    ): AuthResponseDto

    @POST("auth/login")
    suspend fun login(
        @Body request: LoginRequestDto
    ): AuthResponseDto

    @POST("auth/change-temporary-password")
    suspend fun changeTemporaryPassword(
        @Header("Authorization") token: String,
        @Body request: TemporaryPasswordRequestDto
    ): AuthResponseDto

    @POST("auth/password-recovery/request")
    suspend fun requestPasswordRecovery(
        @Body request: PasswordRecoveryRequestDto
    ): RecoveryMessageResponseDto

    @POST("auth/password-reset/complete")
    suspend fun completePasswordReset(
        @Body request: PasswordResetCompleteRequestDto
    ): RecoveryMessageResponseDto

    @GET("admin/officer-password-recovery-requests")
    suspend fun getOfficerPasswordRecoveryRequests(
        @Header("Authorization") token: String
    ): OfficerRecoveryRequestsResponseDto

    @POST("admin/officer-password-recovery-requests/{id}/send-reset-link")
    suspend fun sendOfficerPasswordResetLink(
        @Header("Authorization") token: String,
        @Path("id") requestId: String
    ): RecoveryMessageResponseDto}
