# UniSwap Ethiopia 🇪🇹

**A University Student Placement Exchange Platform**

UniSwap Ethiopia is a student placement exchange platform designed to connect university students in Ethiopia who want to exchange their current university placements through a mutually agreed and university-approved process.

The platform helps students discover reciprocal exchange opportunities based on their academic information and placement preferences.

## 🎯 Project Overview

Students sometimes want to change their university placement but may struggle to find another student with compatible academic preferences.

UniSwap Ethiopia addresses this challenge by providing a structured platform where two eligible students can discover a reciprocal exchange opportunity, agree to the exchange, and submit it for approval by their respective universities.

## ✨ Key Features

- **Student Authentication:** Secure student login using university student ID and password.
- **Student Profiles:** Manage academic and university information.
- **Reciprocal Matching:** Discover students whose university, department, year of study, and semester preferences match in both directions.
- **Exchange Agreements:** Students can review and agree to proposed exchanges.
- **University Approval:** Each university independently reviews and approves or rejects the exchange.
- **Notifications:** Receive updates about exchange agreements and decisions.
- **Messaging:** Communicate with the other student involved in an exchange.
- **Role-Based Access:** Separate interfaces and permissions for students, university officers, and system administrators.
- **Password Recovery:** Account recovery functionality.

## 🔄 How It Works

1. Students register or log in to the platform.
2. Students provide their current academic information and desired placement preferences.
3. The system identifies reciprocal exchange opportunities.
4. Both students must agree to the proposed exchange.
5. Each student's university independently reviews the exchange.
6. The exchange is finalized only when both universities approve it.

**Important:** An exchange requires agreement from both students and approval from both universities. A rejection by either university stops the exchange.

## 👥 User Roles

| Role | Responsibilities |
|---|---|
| Student | Manage academic information, discover matches, agree to exchanges, and communicate. |
| University Officer | Review and approve or reject exchange agreements for their university. |
| System Administrator | Manage the platform and university officer accounts. |

## 🛠️ Technology Stack

### Android Application
- Kotlin
- Jetpack Compose
- Android SDK
- Retrofit
- Hilt
- Kotlin Coroutines

### Backend
- Go (Golang)
- Gin Web Framework
- PostgreSQL
- pgx
- JWT Authentication

### Development Tools
- Android Studio
- Go
- PostgreSQL
- Git and GitHub
- Docker

## 🏗️ Project Structure

```text
uniswap-ethiopia/
│
├── app/                  # Android application
├── backend/              # Go backend API
├── gradle/               # Gradle configuration
├── build.gradle.kts
├── settings.gradle.kts
├── gradlew
├── gradlew.bat
└── README.md
```

## 🚀 Getting Started

### Prerequisites

- Android Studio
- Android SDK
- JDK compatible with the project Gradle configuration
- Go
- PostgreSQL
- Git

### 1. Clone the repository

```bash
git clone https://github.com/egglesol27-lgtm/uniswap-ethiopia.git
cd uniswap-ethiopia
```

### 2. Configure the backend

Navigate to the backend directory:

```bash
cd backend
```

Configure the required environment variables, including the database connection and authentication settings, using your local environment configuration.

Do not commit `.env` files, passwords, JWT secrets, or other credentials.

### 3. Start the backend

From the project root, run the backend using your configured environment:

```bash
go run ./backend/cmd/api
```

### 4. Run the Android application

1. Open the project in Android Studio.
2. Configure the Android SDK and required local properties.
3. Configure the API base URL for your development environment.
4. Sync the Gradle project.
5. Build and run the application using an Android emulator or compatible Android device.

## 🔐 Security

The project follows security-focused development practices, including:

- Role-based access control.
- Secure authentication.
- Password hashing.
- Protected API endpoints.
- Environment-based configuration for sensitive credentials.

## 📸 Screenshots

Application screenshots will be added here.

## 🗺️ Project Goals

UniSwap Ethiopia aims to make university placement exchange more accessible, transparent, and organized by connecting students with reciprocal placement preferences and providing a structured university approval process.

## 👨‍💻 Author

**Keralem Melese**

Software Engineering Student

## 📄 License

License information will be added after a license is selected.

---

*UniSwap Ethiopia — Connecting students through mutual university placement exchange.*