package main

import (
	"fmt"
	"log"
	"time"
	"wan-api-kol-event/Initializers"
	"wan-api-kol-event/Models"
)

func init() {
	Initializers.LoadEnvironmentVariables()
	Initializers.ConnectToDB()
}

func main() {
	// Create sample KOL data
	kols := []Models.Kol{
		{
			KolID:                101,
			UserProfileID:        2001,
			Language:             "en",
			Education:            "Bachelor's in Computer Science",
			ExpectedSalary:       70000,
			ExpectedSalaryEnable: true,
			ChannelSettingTypeID: 1,
			IDFrontURL:           "https://example.com/id-front-101.jpg",
			IDBackURL:            "https://example.com/id-back-101.jpg",
			PortraitURL:          "https://example.com/portrait-101.jpg",
			RewardID:             301,
			PaymentMethodID:      401,
			TestimonialsID:       501,
			VerificationStatus:   true,
			Enabled:              true,
			ActiveDate:           time.Now().Add(-30 * 24 * time.Hour),
			Active:               true,
			CreatedBy:            "admin",
			CreatedDate:          time.Now().Add(-60 * 24 * time.Hour),
			ModifiedBy:           "admin",
			ModifiedDate:         time.Now().Add(-10 * 24 * time.Hour),
			IsRemove:             false,
			IsOnBoarding:         true,
			Code:                 "KOL2024001",
			PortraitRightURL:     "https://example.com/portrait-right-101.jpg",
			PortraitLeftURL:      "https://example.com/portrait-left-101.jpg",
			LivenessStatus:       true,
		},
		{
			KolID:                102,
			UserProfileID:        2002,
			Language:             "vn",
			Education:            "Bachelor's in Marketing",
			ExpectedSalary:       50000,
			ExpectedSalaryEnable: false,
			ChannelSettingTypeID: 2,
			IDFrontURL:           "https://example.com/id-front-102.jpg",
			IDBackURL:            "https://example.com/id-back-102.jpg",
			PortraitURL:          "https://example.com/portrait-102.jpg",
			RewardID:             302,
			PaymentMethodID:      402,
			TestimonialsID:       502,
			VerificationStatus:   false,
			Enabled:              true,
			ActiveDate:           time.Now().Add(-29 * 24 * time.Hour),
			Active:               true,
			CreatedBy:            "admin",
			CreatedDate:          time.Now().Add(-59 * 24 * time.Hour),
			ModifiedBy:           "admin",
			ModifiedDate:         time.Now().Add(-9 * 24 * time.Hour),
			IsRemove:             false,
			IsOnBoarding:         false,
			Code:                 "KOL2024002",
			PortraitRightURL:     "https://example.com/portrait-right-102.jpg",
			PortraitLeftURL:      "https://example.com/portrait-left-102.jpg",
			LivenessStatus:       false,
		},
	}

	// Generate 28 more KOLs to reach 30 total
	for i := 3; i <= 30; i++ {
		language := "en"
		if i%3 == 0 {
			language = "vn"
		} else if i%5 == 0 {
			language = "jp"
		}

		education := []string{
			"Bachelor's in Computer Science",
			"Bachelor's in Marketing",
			"Master's in Business Administration",
			"Bachelor's in Communications",
			"Bachelor's in Design",
			"Master's in Data Science",
		}[i%6]

		kol := Models.Kol{
			KolID:                int64(100 + i),
			UserProfileID:        int64(2000 + i),
			Language:             language,
			Education:            education,
			ExpectedSalary:       int64(40000 + (i * 2000)),
			ExpectedSalaryEnable: i%2 == 0,
			ChannelSettingTypeID: int64((i % 3) + 1),
			IDFrontURL:           fmt.Sprintf("https://example.com/id-front-%d.jpg", 100+i),
			IDBackURL:            fmt.Sprintf("https://example.com/id-back-%d.jpg", 100+i),
			PortraitURL:          fmt.Sprintf("https://example.com/portrait-%d.jpg", 100+i),
			RewardID:             int64(300 + i),
			PaymentMethodID:      int64(400 + i),
			TestimonialsID:       int64(500 + i),
			VerificationStatus:   i%3 != 0,
			Enabled:              true,
			ActiveDate:           time.Now().Add(time.Duration(-i) * 24 * time.Hour),
			Active:               true,
			CreatedBy:            "admin",
			CreatedDate:          time.Now().Add(time.Duration(-(i + 30)) * 24 * time.Hour),
			ModifiedBy:           "admin",
			ModifiedDate:         time.Now().Add(time.Duration(-i/2) * 24 * time.Hour),
			IsRemove:             false,
			IsOnBoarding:         i%4 == 0,
			Code:                 fmt.Sprintf("KOL2024%03d", i),
			PortraitRightURL:     fmt.Sprintf("https://example.com/portrait-right-%d.jpg", 100+i),
			PortraitLeftURL:      fmt.Sprintf("https://example.com/portrait-left-%d.jpg", 100+i),
			LivenessStatus:       i%4 != 0,
		}
		kols = append(kols, kol)
	}

	// Auto-migrate the schema
	err := Initializers.DB.AutoMigrate(&Models.Kol{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Insert KOLs into the database
	for _, kol := range kols {
		result := Initializers.DB.Create(&kol)
		if result.Error != nil {
			log.Printf("Failed to insert KOL %d: %v\n", kol.KolID, result.Error)
		} else {
			fmt.Printf("Successfully inserted KOL: %s (ID: %d)\n", kol.Code, kol.KolID)
		}
	}

	fmt.Printf("\n✅ Seeding completed! Total KOLs inserted: %d\n", len(kols))
}
