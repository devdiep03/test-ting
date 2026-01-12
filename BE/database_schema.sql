-- Create KOL Table (PostgreSQL)
-- Run this if you want to manually create the table before running the seed script

CREATE TABLE IF NOT EXISTS "KOL" (
    "KolID" BIGSERIAL PRIMARY KEY,
    "UserProfileID" BIGINT NOT NULL,
    "Language" VARCHAR(10),
    "Education" TEXT,
    "ExpectedSalary" BIGINT,
    "ExpectedSalaryEnable" BOOLEAN DEFAULT FALSE,
    "ChannelSettingTypeID" BIGINT,
    "IDFrontURL" TEXT,
    "IDBackURL" TEXT,
    "PortraitURL" TEXT,
    "RewardID" BIGINT,
    "PaymentMethodID" BIGINT,
    "TestimonialsID" BIGINT,
    "VerificationStatus" BOOLEAN DEFAULT FALSE,
    "Enabled" BOOLEAN DEFAULT TRUE,
    "ActiveDate" TIMESTAMP WITH TIME ZONE,
    "Active" BOOLEAN DEFAULT TRUE,
    "CreatedBy" VARCHAR(255),
    "CreatedDate" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "ModifiedBy" VARCHAR(255),
    "ModifiedDate" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "IsRemove" BOOLEAN DEFAULT FALSE,
    "IsOnBoarding" BOOLEAN DEFAULT FALSE,
    "Code" VARCHAR(50) UNIQUE,
    "PortraitRightURL" TEXT,
    "PortraitLeftURL" TEXT,
    "LivenessStatus" BOOLEAN DEFAULT FALSE
);

-- Create indexes for better query performance
CREATE INDEX idx_kol_user_profile ON "KOL"("UserProfileID");
CREATE INDEX idx_kol_code ON "KOL"("Code");
CREATE INDEX idx_kol_active ON "KOL"("Active", "IsRemove");
CREATE INDEX idx_kol_verification ON "KOL"("VerificationStatus");

-- Note: The seed.go script will automatically create the table using GORM AutoMigrate
-- This SQL is provided as a reference or for manual setup
