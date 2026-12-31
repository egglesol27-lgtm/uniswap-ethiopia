package com.uniswap.ethiopia.data.repository

import com.uniswap.ethiopia.data.remote.UniSwapApi
import com.uniswap.ethiopia.domain.model.Department
import com.uniswap.ethiopia.domain.model.University
import com.uniswap.ethiopia.domain.repository.UniversityRepository
import javax.inject.Inject

class UniversityRepositoryImpl @Inject constructor(
    private val api: UniSwapApi
) : UniversityRepository {

    override suspend fun getUniversities(): List<University> {
        return api.getUniversities().universities.map { dto ->
            University(
                id = dto.id,
                name = dto.name,
                code = dto.code,
                region = dto.region,
                city = dto.city
            )
        }
    }

    override suspend fun getDepartments(universityId: String): List<Department> {
        return api.getDepartments(universityId).departments.map { dto ->
            Department(
                id = dto.id,
                universityId = dto.universityId,
                name = dto.name
            )
        }
    }
}