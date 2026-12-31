ALTER TABLE student_profiles
    DROP CONSTRAINT student_profiles_year_of_study_check,
    ADD CONSTRAINT student_profiles_year_of_study_check
        CHECK (year_of_study BETWEEN 1 AND 10),
    DROP CONSTRAINT student_profiles_semester_check,
    ADD CONSTRAINT student_profiles_semester_check
        CHECK (semester BETWEEN 1 AND 3);

ALTER TABLE student_exchange_preferences
    DROP CONSTRAINT student_exchange_preferences_desired_year_of_study_check,
    ADD CONSTRAINT student_exchange_preferences_desired_year_of_study_check
        CHECK (desired_year_of_study BETWEEN 1 AND 10),
    DROP CONSTRAINT student_exchange_preferences_desired_semester_check,
    ADD CONSTRAINT student_exchange_preferences_desired_semester_check
        CHECK (desired_semester BETWEEN 1 AND 3);
