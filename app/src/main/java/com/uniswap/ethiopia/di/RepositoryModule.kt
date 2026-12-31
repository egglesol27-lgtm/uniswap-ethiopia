
package com.uniswap.ethiopia.di

import com.uniswap.ethiopia.data.repository.AuthRepositoryImpl
import com.uniswap.ethiopia.data.repository.MessagingRepositoryImpl
import com.uniswap.ethiopia.data.repository.UniversityRepositoryImpl
import com.uniswap.ethiopia.domain.repository.AuthRepository
import com.uniswap.ethiopia.domain.repository.MessagingRepository
import com.uniswap.ethiopia.domain.repository.UniversityRepository
import dagger.Binds
import dagger.Module
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import javax.inject.Singleton

@Module
@InstallIn(SingletonComponent::class)
abstract class RepositoryModule {

    @Binds
    @Singleton
    abstract fun bindUniversityRepository(
        implementation: UniversityRepositoryImpl
    ): UniversityRepository

    @Binds
    @Singleton
    abstract fun bindAuthRepository(
        implementation: AuthRepositoryImpl
    ): AuthRepository

    @Binds
    @Singleton
    abstract fun bindMessagingRepository(
        implementation: MessagingRepositoryImpl
    ): MessagingRepository
}
