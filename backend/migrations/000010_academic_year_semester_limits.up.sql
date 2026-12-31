DO $$
BEGIN
    LOCK TABLE student_profiles, student_exchange_preferences
        IN ACCESS EXCLUSIVE MODE;

    IF EXISTS (
        SELECT 1 FROM student_profiles
        WHERE year_of_study NOT BETWEEN 1 AND 7
           OR semester NOT BETWEEN 1 AND 2
    ) OR EXISTS (
        SELECT 1 FROM student_exchange_preferences
        WHERE desired_year_of_study NOT BETWEEN 1 AND 7
           OR desired_semester NOT BETWEEN 1 AND 2
    ) THEN
        RAISE EXCEPTION 'Cannot apply academic limits: out-of-range academic records exist.';
    END IF;

    EXECUTE $sql$
        ALTER TABLE student_profiles
            DROP CONSTRAINT student_profiles_year_of_study_check,
            ADD CONSTRAINT student_profiles_year_of_study_check
                CHECK (year_of_study BETWEEN 1 AND 7),
            DROP CONSTRAINT student_profiles_semester_check,
            ADD CONSTRAINT student_profiles_semester_check
                CHECK (semester BETWEEN 1 AND 2)
    $sql$;

    EXECUTE $sql$
        ALTER TABLE student_exchange_preferences
            DROP CONSTRAINT student_exchange_preferences_desired_year_of_study_check,
            ADD CONSTRAINT student_exchange_preferences_desired_year_of_study_check
                CHECK (desired_year_of_study BETWEEN 1 AND 7),
            DROP CONSTRAINT student_exchange_preferences_desired_semester_check,
            ADD CONSTRAINT student_exchange_preferences_desired_semester_check
                CHECK (desired_semester BETWEEN 1 AND 2)
    $sql$;
END
$$;
