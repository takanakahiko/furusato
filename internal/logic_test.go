package furusato_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	furusato "github.com/takanakahiko/furusato/internal"
)

func TestFurusatonozeiLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                     string
		input                    furusato.TaxCalculationInput
		wantLimit                int
		wantIncomeTaxDeduction   int
		wantResidentTaxDeduction int
	}{
		{
			name: "年収500万・独身・控除なし",
			input: furusato.TaxCalculationInput{
				SalaryIncome:      5_000_000,
				SocialInsurance:   700_000,
				DeclarationMethod: furusato.NoneDeclaration,
			},
			wantLimit:                62_452,
			wantIncomeTaxDeduction:   6_200,
			wantResidentTaxDeduction: 54_300,
		},
		{
			name: "年収700万・独身・控除なし",
			input: furusato.TaxCalculationInput{
				SalaryIncome:      7_000_000,
				SocialInsurance:   1_000_000,
				DeclarationMethod: furusato.NoneDeclaration,
			},
			wantLimit:                109_943,
			wantIncomeTaxDeduction:   22_100,
			wantResidentTaxDeduction: 85_900,
		},
		{
			name: "年収1000万・独身・各種控除あり",
			input: furusato.TaxCalculationInput{
				SalaryIncome:         10_404_928,
				SocialInsurance:      1_199_515,
				EarthquakeInsurance:  31_302,
				LifeInsuranceGeneral: 100_000,
				HousingLoanDeduction: 280_000,
				DeclarationMethod:    furusato.ElectronicDeclaration,
			},
			wantLimit:                196_723,
			wantIncomeTaxDeduction:   39_800,
			wantResidentTaxDeduction: 154_900,
		},
		{
			name: "年収400万・配偶者控除あり",
			input: furusato.TaxCalculationInput{
				SalaryIncome:      4_000_000,
				SocialInsurance:   600_000,
				SpouseDeduction:   true,
				DeclarationMethod: furusato.NoneDeclaration,
			},
			wantLimit:                34_473,
			wantIncomeTaxDeduction:   1_700,
			wantResidentTaxDeduction: 30_800,
		},
		{
			name: "年収600万・扶養1人",
			input: furusato.TaxCalculationInput{
				SalaryIncome:      6_000_000,
				SocialInsurance:   850_000,
				DependentCount:    1,
				DeclarationMethod: furusato.NoneDeclaration,
			},
			wantLimit:                69_222,
			wantIncomeTaxDeduction:   6_900,
			wantResidentTaxDeduction: 60_300,
		},
		{
			name: "年収2000万・事業所得あり・各種控除フル",
			input: furusato.TaxCalculationInput{
				SalaryIncome:         20_000_000,
				BusinessIncome:       1_000_000,
				SocialInsurance:      2_000_000,
				MedicalExpenses:      300_000,
				EarthquakeInsurance:  50_000,
				LifeInsuranceGeneral: 100_000,
				LifeInsuranceMedical: 60_000,
				LifeInsurancePension: 80_000,
				DeclarationMethod:    furusato.ElectronicDeclaration,
			},
			wantLimit:                559_513,
			wantIncomeTaxDeduction:   188_000,
			wantResidentTaxDeduction: 369_700,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			limit := tt.input.FurusatonozeiLimit()
			incomeTaxDeduction := tt.input.FurusatoDeductionOfIncomeTax(limit)
			residentTaxDeduction := tt.input.FurusatoDeductionOfResidentTax(limit)

			assert.Equal(t, tt.wantLimit, limit, "FurusatonozeiLimit")
			assert.Equal(t, tt.wantIncomeTaxDeduction, incomeTaxDeduction, "FurusatoDeductionOfIncomeTax")
			assert.Equal(t, tt.wantResidentTaxDeduction, residentTaxDeduction, "FurusatoDeductionOfResidentTax")
		})
	}
}

// 配偶者控除は所得税で38万円、住民税で33万円.
func TestTaxableIncomeWithSpouse(t *testing.T) {
	t.Parallel()

	withoutSpouse := furusato.TaxCalculationInput{
		SalaryIncome:      4_000_000,
		SocialInsurance:   600_000,
		DeclarationMethod: furusato.NoneDeclaration,
	}
	withSpouse := withoutSpouse
	withSpouse.SpouseDeduction = true

	assert.Equal(t, 1_280_000, withoutSpouse.TaxableIncomeForIncomeTax(), "所得税・配偶者控除なし")
	assert.Equal(t, 900_000, withSpouse.TaxableIncomeForIncomeTax(), "所得税・配偶者控除あり")
	assert.Equal(t, 1_730_000, withoutSpouse.TaxableIncomeForResidentTax(), "住民税・配偶者控除なし")
	assert.Equal(t, 1_400_000, withSpouse.TaxableIncomeForResidentTax(), "住民税・配偶者控除あり")
}

// 限度額を超えて寄附した場合、特例分は住民税所得割額の2割で頭打ちになり、基本分だけが増える.
func TestFurusatoDeductionOfResidentTaxOverLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		input          furusato.TaxCalculationInput
		furusatoAmount int
		want           int
	}{
		{
			// 所得割額 241,107円 → 特例分の上限 48,221円、基本分 198,000円×10.025% = 19,849円
			name: "年収500万・独身・控除なしで20万円寄附",
			input: furusato.TaxCalculationInput{
				SalaryIncome:      5_000_000,
				SocialInsurance:   700_000,
				DeclarationMethod: furusato.NoneDeclaration,
			},
			furusatoAmount: 200_000,
			want:           68_100,
		},
		{
			// 所得割額 677,295円 → 特例分の上限 135,459円、基本分 498,000円×10.025% = 49,924円
			name: "年収1000万・独身・各種控除ありで50万円寄附",
			input: furusato.TaxCalculationInput{
				SalaryIncome:         10_404_928,
				SocialInsurance:      1_199_515,
				EarthquakeInsurance:  31_302,
				LifeInsuranceGeneral: 100_000,
				HousingLoanDeduction: 280_000,
				DeclarationMethod:    furusato.ElectronicDeclaration,
			},
			furusatoAmount: 500_000,
			want:           185_300,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.input.FurusatoDeductionOfResidentTax(tt.furusatoAmount))
		})
	}
}
