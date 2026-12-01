CREATE TABLE PS_GameDefs_ClassProgression (
    Race INTEGER NOT NULL CHECK (Race BETWEEN 0 AND 3),
    Job INTEGER NOT NULL CHECK (Job BETWEEN 0 AND 5),
    BaseStr INTEGER NOT NULL CHECK (BaseStr BETWEEN 0 AND 32767),
    BaseDex INTEGER NOT NULL CHECK (BaseDex BETWEEN 0 AND 32767),
    BaseRec INTEGER NOT NULL CHECK (BaseRec BETWEEN 0 AND 32767),
    BaseInt INTEGER NOT NULL CHECK (BaseInt BETWEEN 0 AND 32767),
    BaseWis INTEGER NOT NULL CHECK (BaseWis BETWEEN 0 AND 32767),
    BaseLuc INTEGER NOT NULL CHECK (BaseLuc BETWEEN 0 AND 32767),
    LevelStr INTEGER NOT NULL CHECK (LevelStr BETWEEN 0 AND 32767),
    LevelDex INTEGER NOT NULL CHECK (LevelDex BETWEEN 0 AND 32767),
    LevelRec INTEGER NOT NULL CHECK (LevelRec BETWEEN 0 AND 32767),
    LevelInt INTEGER NOT NULL CHECK (LevelInt BETWEEN 0 AND 32767),
    LevelWis INTEGER NOT NULL CHECK (LevelWis BETWEEN 0 AND 32767),
    LevelLuc INTEGER NOT NULL CHECK (LevelLuc BETWEEN 0 AND 32767),
    StatPointsPerLevel INTEGER NOT NULL CHECK (StatPointsPerLevel BETWEEN 0 AND 32767),
    SkillPointsPerLevel INTEGER NOT NULL CHECK (SkillPointsPerLevel BETWEEN 0 AND 32767),
    PRIMARY KEY (Race, Job)
) STRICT;

-- The starting attributes include the original racial bonus.
INSERT INTO PS_GameDefs_ClassProgression VALUES
    (0, 0, 14, 12,  9,  8,  7, 15, 1, 0, 0, 0, 0, 0, 9, 5),
    (0, 1, 10,  9, 12, 10, 10, 14, 0, 0, 1, 0, 0, 0, 9, 5),
    (0, 5,  8,  9, 10, 12, 14, 12, 0, 0, 0, 0, 1, 0, 9, 5),
    (1, 2, 10, 19,  9,  7,  8, 12, 0, 1, 0, 0, 0, 0, 9, 5),
    (1, 3, 11, 14, 10,  7, 10, 13, 0, 0, 0, 0, 0, 1, 9, 5),
    (1, 4,  7, 13,  9, 15, 12,  9, 0, 0, 0, 1, 0, 0, 9, 5),
    (2, 2, 10, 15,  9,  9, 10, 12, 0, 1, 0, 0, 0, 0, 9, 5),
    (2, 4,  7,  9,  9, 17, 14,  9, 0, 0, 0, 1, 0, 0, 9, 5),
    (2, 5,  8,  9, 10, 14, 16,  8, 0, 0, 0, 0, 1, 0, 9, 5),
    (3, 0, 16, 12, 11,  8,  7, 11, 1, 0, 0, 0, 0, 0, 9, 5),
    (3, 1, 12,  9, 14, 10, 10, 10, 0, 0, 1, 0, 0, 0, 9, 5),
    (3, 3, 13, 10, 12,  7, 10, 13, 0, 0, 0, 0, 0, 1, 9, 5);
