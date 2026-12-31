package com.uniswap.ethiopia.data.remote.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class PreferenceRequestDto(
    @SerialName("desired_university_id") val universityId:String,
    @SerialName("desired_department_id") val departmentId:String,
    @SerialName("desired_year_of_study") val year:Int,
    @SerialName("desired_semester") val semester:Int,
    @SerialName("desired_campus") val campus:String="",
    @SerialName("is_active") val active:Boolean=true
)

@Serializable
data class PreferenceResponseDto(
    @SerialName("desired_university_id") val universityId:String,
    @SerialName("desired_department_id") val departmentId:String,
    @SerialName("desired_year_of_study") val year:Int,
    @SerialName("desired_semester") val semester:Int,
    @SerialName("minimum_cgpa") val minimumCgpa:Double,
    @SerialName("desired_campus") val campus:String="",
    @SerialName("is_active") val active:Boolean=true,
    @SerialName("is_locked") val locked:Boolean=false
)

@Serializable
data class PreferenceMessageDto(val message:String="")

@Serializable
data class MatchDto(
    @SerialName("student_id") val studentId:String,
    @SerialName("full_name") val fullName:String,
    val university:String,
    val department:String,
    @SerialName("year_of_study") val year:Int,
    val semester:Int,
    val cgpa:Double
)

@Serializable
data class MatchesResponseDto(val matches:List<MatchDto> = emptyList())
