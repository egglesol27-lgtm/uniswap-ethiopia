package com.uniswap.ethiopia.domain.model

data class StudentAccount(
    val id: String,
    val fullName: String,
    val universityStudentId: String,
    val email: String,
    val universityName: String,
    val department: String,
    val yearOfStudy: String,
    val semester: String,
    val cgpa: Double
)
