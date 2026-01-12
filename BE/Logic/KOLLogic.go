package Logic

import (
	"wan-api-kol-event/DTO"
	"wan-api-kol-event/Initializers"
	"wan-api-kol-event/Models"
)

// * Get Kols from the database based on the range of pageIndex and pageSize
// ! USE GORM TO QUERY THE DATABASE
// ? There are some support function that can be access in Utils folder (/BE/Utils)
// --------------------------------------------------------------------------------
// @params: pageIndex
// @params: pageSize
// @return: List of KOLs and error message
func GetKolLogic(pageIndex int64, pageSize int64) ([]*DTO.KolDTO, int64, error) {
	var kols []Models.Kol
	var totalCount int64

	// Calculate offset for pagination
	offset := (pageIndex - 1) * pageSize

	// Get total count
	if err := Initializers.DB.Model(&Models.Kol{}).Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	// Query KOLs with pagination
	if err := Initializers.DB.
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&kols).Error; err != nil {
		return nil, 0, err
	}

	// Convert Models to DTOs
	kolDTOs := make([]*DTO.KolDTO, len(kols))
	for i, kol := range kols {
		kolDTOs[i] = &DTO.KolDTO{
			KolID:                kol.KolID,
			UserProfileID:        kol.UserProfileID,
			Language:             kol.Language,
			Education:            kol.Education,
			ExpectedSalary:       kol.ExpectedSalary,
			ExpectedSalaryEnable: kol.ExpectedSalaryEnable,
			ChannelSettingTypeID: kol.ChannelSettingTypeID,
			IDFrontURL:           kol.IDFrontURL,
			IDBackURL:            kol.IDBackURL,
			PortraitURL:          kol.PortraitURL,
			RewardID:             kol.RewardID,
			PaymentMethodID:      kol.PaymentMethodID,
			TestimonialsID:       kol.TestimonialsID,
			VerificationStatus:   convertVerificationStatus(kol.VerificationStatus),
			Enabled:              kol.Enabled,
			ActiveDate:           kol.ActiveDate,
			Active:               kol.Active,
			CreatedBy:            kol.CreatedBy,
			CreatedDate:          kol.CreatedDate,
			ModifiedBy:           kol.ModifiedBy,
			ModifiedDate:         kol.ModifiedDate,
			IsRemove:             kol.IsRemove,
			IsOnBoarding:         kol.IsOnBoarding,
			Code:                 kol.Code,
			PortraitRightURL:     kol.PortraitRightURL,
			PortraitLeftURL:      kol.PortraitLeftURL,
			LivenessStatus:       convertLivenessStatus(kol.LivenessStatus),
		}
	}

	return kolDTOs, totalCount, nil
}

func convertVerificationStatus(status bool) string {
	if status {
		return "Verified"
	}
	return "Pending"
}

func convertLivenessStatus(status bool) string {
	if status {
		return "Passed"
	}
	return "Failed"
}
