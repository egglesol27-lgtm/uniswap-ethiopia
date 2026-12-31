package com.uniswap.ethiopia.data.remote.dto

import kotlinx.serialization.Serializable

@Serializable
data class AdminDashboardDto(
    val users: Long = 0,
    val students: Long = 0,
    val university_officers: Long = 0,
    val universities: Long = 0,
    val active_universities: Long = 0,
    val agreements: Long = 0,
    val pending_agreements: Long = 0,
    val approved_agreements: Long = 0,
    val rejected_agreements: Long = 0
)

@Serializable
data class AdminUniversityDto(
    val id: String,
    val name: String,
    val code: String,
    val region: String = "",
    val city: String = "",
    val is_active: Boolean = true
)

@Serializable
data class AdminUniversitiesResponseDto(
    val universities: List<AdminUniversityDto> = emptyList()
)

@Serializable
data class CreateUniversityRequestDto(
    val name: String,
    val code: String,
    val region: String,
    val city: String
)

@Serializable
data class UniversityStatusRequestDto(val active: Boolean)

@Serializable
data class UniversityStatusResponseDto(val id: String, val is_active: Boolean)

@Serializable
data class AdminOfficerDto(
    val id: String,
    val full_name: String,
    val email: String,
    val is_active: Boolean,
    val university_id: String,
    val university_name: String = "",
    val university_code: String = ""
)

@Serializable
data class AdminOfficersResponseDto(
    val officers: List<AdminOfficerDto> = emptyList()
)

@Serializable
data class CreateOfficerRequestDto(
    val full_name: String,
    val email: String,
    val password: String,
    val university_id: String
)

@Serializable
data class OfficerStatusResponseDto(
    val id: String,
    val is_active: Boolean
)

@Serializable
data class AdminDepartmentDto(
    val id: String,
    val university_id: String,
    val name: String,
    val is_active: Boolean = true
)

@Serializable
data class AdminDepartmentsResponseDto(
    val departments: List<AdminDepartmentDto> = emptyList()
)

@Serializable
data class CreateDepartmentRequestDto(
    val name: String
)

@Serializable
data class DepartmentStatusResponseDto(
    val id: String,
    val is_active: Boolean
)