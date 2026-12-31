package com.uniswap.ethiopia.data.remote.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class CreateAgreementRequestDto(@SerialName("partner_student_id") val partnerStudentId:String)

@Serializable
data class AgreementDecisionRequestDto(val decision:String,val reason:String="")

@Serializable
data class AgreementDecisionResponseDto(
    @SerialName("agreement_id") val agreementId:String="",
    val status:String="",
    val decision:String=""
)

@Serializable
data class AgreementDto(
    @SerialName("agreement_id") val agreementId:String,
    val status:String,
    @SerialName("initiator_decision") val initiatorDecision:String,
    @SerialName("partner_decision") val partnerDecision:String,
    @SerialName("created_at") val createdAt:String="",
    @SerialName("initiator_name") val initiatorName:String,
    @SerialName("partner_name") val partnerName:String,
    @SerialName("initiator_student_id") val initiatorStudentId:String,
    @SerialName("partner_student_id") val partnerStudentId:String,
    @SerialName("my_decision_pending") val myDecisionPending:Boolean=false
)

@Serializable
data class AgreementsResponseDto(val agreements:List<AgreementDto> = emptyList())
