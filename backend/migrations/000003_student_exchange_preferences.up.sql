CREATE TABLE student_exchange_preferences (
    user_id UUID PRIMARY KEY REFERENCES student_profiles(user_id) ON DELETE CASCADE,
    desired_university_id UUID NOT NULL REFERENCES universities(id),
    desired_department_id UUID NOT NULL,
    desired_year_of_study SMALLINT NOT NULL CHECK (desired_year_of_study BETWEEN 1 AND 10),
    desired_semester SMALLINT NOT NULL CHECK (desired_semester BETWEEN 1 AND 3),
    minimum_cgpa NUMERIC(3,2) NOT NULL DEFAULT 0 CHECK (minimum_cgpa BETWEEN 0 AND 4),
    desired_campus VARCHAR(150),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (desired_department_id, desired_university_id)
        REFERENCES departments(id, university_id)
);
CREATE INDEX idx_exchange_preferences_target
ON student_exchange_preferences(desired_university_id, desired_department_id)
WHERE is_active = TRUE;
