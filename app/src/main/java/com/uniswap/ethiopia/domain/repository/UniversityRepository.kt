package com.uniswap.ethiopia.domain.repository

import com.uniswap.ethiopia.domain.model.Department
import com.uniswap.ethiopia.domain.model.University

interface UniversityRepository {
    suspend fun getUniversities(): List<University>
    suspend fun getDepartments(universityId: String): List<Department>
}