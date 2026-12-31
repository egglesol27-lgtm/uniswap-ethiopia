package com.uniswap.ethiopia.domain.model

data class University(
    val id: String,
    val name: String,
    val code: String,
    val region: String,
    val city: String
)

data class Department(
    val id: String,
    val universityId: String,
    val name: String
)