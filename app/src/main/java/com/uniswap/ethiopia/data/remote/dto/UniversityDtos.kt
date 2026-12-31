package com.uniswap.ethiopia.data.remote.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class UniversityDto(
    val id: String,
    val name: String,
    val code: String,
    val region: String = "",
    val city: String = ""
)

@Serializable
data class UniversitiesResponseDto(
    val universities: List<UniversityDto>
)

@Serializable
data class DepartmentDto(
    val id: String,
    @SerialName("university_id")
    val universityId: String,
    val name: String
)

@Serializable
data class DepartmentsResponseDto(
    val departments: List<DepartmentDto>
)