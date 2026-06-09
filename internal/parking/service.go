package parking

import "math"

type FeePreviewRequest struct {
	PlateNumber      string  `json:"plateNumber"`
	ParkedHours      float64 `json:"parkedHours"`
	MemberPlan       string  `json:"memberPlan"`
	HasNightDiscount bool    `json:"hasNightDiscount"`
}

type FeePreview struct {
	PlateNumber   string  `json:"plateNumber"`
	BaseAmount    float64 `json:"baseAmount"`
	DiscountRate  float64 `json:"discountRate"`
	PayableAmount float64 `json:"payableAmount"`
}

type Service struct{}

func (Service) PreviewFee(request FeePreviewRequest) FeePreview {
	discount := 0.0
	if request.MemberPlan == "monthly" {
		discount = 1
	} else if request.HasNightDiscount {
		discount = 0.2
	}

	baseAmount := round(request.ParkedHours * 6)
	payable := round(baseAmount * (1 - discount))
	return FeePreview{
		PlateNumber:   request.PlateNumber,
		BaseAmount:    baseAmount,
		DiscountRate:  discount,
		PayableAmount: payable,
	}
}

func round(value float64) float64 {
	return math.Round(value*100) / 100
}
