package Models

import (
	"time"
	"wan-api-kol-event/Const"
)

type Kol struct {
	KolID                int64     `gorm:"primaryKey;column:KolID"`
	UserProfileID        int64     `gorm:"column:UserProfileID"`
	Language             string    `gorm:"column:Language"`
	Education            string    `gorm:"column:Education"`
	ExpectedSalary       int64     `gorm:"column:ExpectedSalary"`
	ExpectedSalaryEnable bool      `gorm:"column:ExpectedSalaryEnable"`
	ChannelSettingTypeID int64     `gorm:"column:ChannelSettingTypeID"`
	IDFrontURL           string    `gorm:"column:IDFrontURL"`
	IDBackURL            string    `gorm:"column:IDBackURL"`
	PortraitURL          string    `gorm:"column:PortraitURL"`
	RewardID             int64     `gorm:"column:RewardID"`
	PaymentMethodID      int64     `gorm:"column:PaymentMethodID"`
	TestimonialsID       int64     `gorm:"column:TestimonialsID"`
	VerificationStatus   bool      `gorm:"column:VerificationStatus"`
	Enabled              bool      `gorm:"column:Enabled"`
	ActiveDate           time.Time `gorm:"column:ActiveDate"`
	Active               bool      `gorm:"column:Active"`
	CreatedBy            string    `gorm:"column:CreatedBy"`
	CreatedDate          time.Time `gorm:"column:CreatedDate"`
	ModifiedBy           string    `gorm:"column:ModifiedBy"`
	ModifiedDate         time.Time `gorm:"column:ModifiedDate"`
	IsRemove             bool      `gorm:"column:IsRemove"`
	IsOnBoarding         bool      `gorm:"column:IsOnBoarding"`
	Code                 string    `gorm:"column:Code"`
	PortraitRightURL     string    `gorm:"column:PortraitRightURL"`
	PortraitLeftURL      string    `gorm:"column:PortraitLeftURL"`
	LivenessStatus       bool      `gorm:"column:LivenessStatus"`
}

func (Kol) TableName() string {
	return Const.TABLE_KOL
}
