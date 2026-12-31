package com.uniswap.ethiopia.domain.model

data class StudentRegistration(
    val fullName: String,
    val universityStudentId: String,
    val email: String,
    val universityId: String,
    val departmentId: String,
    val yearOfStudy: Int,
    val semester: Int,
    val cgpa: Double,
    val password: String
)