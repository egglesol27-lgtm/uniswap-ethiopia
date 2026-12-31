CREATE TYPE user_role AS ENUM (
    'STUDENT',
    'UNIVERSITY_OFFICER',
    'SYSTEM_ADMIN'
);

CREATE TABLE universities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(200) NOT NULL,
    code VARCHAR(30) NOT NULL UNIQUE,
    region VARCHAR(100),
    city VARCHAR(100),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE departments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    university_id UUID NOT NULL REFERENCES universities(id),
    name VARCHAR(200) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_department_university_name UNIQUE (university_id, name),
    CONSTRAINT uq_department_id_university UNIQUE (id, university_id)
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    role user_role NOT NULL,
    email VARCHAR(255) NOT NULL,
    password_hash TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    email_verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_users_id_role UNIQUE (id, role)
);

CREATE UNIQUE INDEX uq_users_email_lower ON users (LOWER(email));

CREATE TABLE student_profiles (
    user_id UUID NOT NULL,
    role user_role NOT NULL DEFAULT 'STUDENT' CHECK (role = 'STUDENT'),
    university_id UUID NOT NULL REFERENCES universities(id),
    full_name VARCHAR(200) NOT NULL,
    university_student_id VARCHAR(100) NOT NULL,
    department_id UUID NOT NULL,
    year_of_study SMALLINT NOT NULL CHECK (year_of_study BETWEEN 1 AND 10),
    semester SMALLINT NOT NULL CHECK (semester BETWEEN 1 AND 3),
    cgpa NUMERIC(3,2) NOT NULL CHECK (cgpa BETWEEN 0 AND 4),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_student_profiles PRIMARY KEY (user_id),
    CONSTRAINT fk_student_user_role
        FOREIGN KEY (user_id, role) REFERENCES users(id, role) ON DELETE CASCADE,
    CONSTRAINT uq_student_university_student_id UNIQUE (university_student_id),

    CONSTRAINT fk_student_department_university
        FOREIGN KEY (department_id, university_id)
        REFERENCES departments(id, university_id)
);

CREATE TABLE university_officers (
    user_id UUID NOT NULL,
    role user_role NOT NULL DEFAULT 'UNIVERSITY_OFFICER' CHECK (role = 'UNIVERSITY_OFFICER'),
    university_id UUID NOT NULL REFERENCES universities(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT pk_university_officers PRIMARY KEY (user_id),
    CONSTRAINT fk_officer_user_role
        FOREIGN KEY (user_id, role) REFERENCES users(id, role) ON DELETE CASCADE
);

CREATE INDEX idx_student_profiles_university
    ON student_profiles (university_id);

CREATE INDEX idx_student_profiles_department
    ON student_profiles (department_id);

CREATE INDEX idx_university_officers_university
    ON university_officers (university_id);