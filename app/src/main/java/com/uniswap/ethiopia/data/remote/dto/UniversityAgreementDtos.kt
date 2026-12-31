package com.uniswap.ethiopia.data.remote.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class UniversityAgreementDto(
    @SerialName("agreement_id") val agreementId:String,
    val status:String,
    @SerialName("created_at") val createdAt:String="",
    @SerialName("initiator_name") val initiatorName:String,
    @SerialName("partner_name") val partnerName:String,
    @SerialName("initiator_university") val initiatorUniversity:String,
    @SerialName("partner_university") val partnerUniversity:String,
    @SerialName("my_university_decision") val myUniversityDecision:String="PENDING",
    @SerialName("other_university_decision") val otherUniversityDecision:String="PENDING",
    @SerialName("can_decide") val canDecide:Boolean=false
)

@Serializable
data class UniversityAgreementsResponseDto(val agreements:List<UniversityAgreementDto> = emptyList())

@Serializable
data class UniversityDecisionResponseDto(
    @SerialName("agreement_id") val agreementId:String="",
    val status:String="",
    @SerialName("university_decision") val universityDecision:String=""
)
