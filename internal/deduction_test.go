package furusato_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	furusato "github.com/takanakahiko/furusato/internal"
)

// deductionOf は、change による課税所得の減少額を所得税と住民税について返す.
func deductionOf(
	base furusato.TaxCalculationInput, change func(*furusato.TaxCalculationInput),
) (int, int) {
	changed := base
	change(&changed)

	return base.TaxableIncomeForIncomeTax() - changed.TaxableIncomeForIncomeTax(),
		base.TaxableIncomeForResidentTax() - changed.TaxableIncomeForResidentTax()
}

// 本人の合計所得金額と配偶者の年齢による配偶者控除の額.
func TestSpouseDeduction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		totalIncome     int
		elderly         bool
		wantIncomeTax   int
		wantResidentTax int
	}{
		{9_000_000, false, 380_000, 330_000},
		{9_000_001, false, 260_000, 220_000},
		{9_500_000, false, 260_000, 220_000},
		{9_500_001, false, 130_000, 110_000},
		{10_000_000, false, 130_000, 110_000},
		{10_000_001, false, 0, 0},
		{9_000_000, true, 480_000, 380_000},
		{9_000_001, true, 320_000, 260_000},
		{9_500_001, true, 160_000, 130_000},
		{10_000_001, true, 0, 0},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d/%t", tt.totalIncome, tt.elderly), func(t *testing.T) {
			t.Parallel()

			incomeTax, residentTax := deductionOf(
				furusato.TaxCalculationInput{MiscellaneousIncome: tt.totalIncome},
				func(input *furusato.TaxCalculationInput) {
					input.SpouseDeduction = true
					input.ElderlySpouse = tt.elderly
					input.SpouseIncome = 620_000
				},
			)

			assert.Equal(t, tt.wantIncomeTax, incomeTax, "所得税")
			assert.Equal(t, tt.wantResidentTax, residentTax, "住民税")
		})
	}
}

// 国税庁 No.1195 と横浜市の表のとおりになる. 金額の単位は万円で、本人の所得が900万円以下、950万円以下、1,000万円以下の順.
func TestSpouseSpecialDeduction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		spouseIncome int
		incomeTax    [3]int
		residentTax  [3]int
	}{
		{620_001, [3]int{38, 26, 13}, [3]int{33, 22, 11}},
		{950_000, [3]int{38, 26, 13}, [3]int{33, 22, 11}},
		{1_000_000, [3]int{36, 24, 12}, [3]int{33, 22, 11}},
		{1_050_000, [3]int{31, 21, 11}, [3]int{31, 21, 11}},
		{1_100_000, [3]int{26, 18, 9}, [3]int{26, 18, 9}},
		{1_150_000, [3]int{21, 14, 7}, [3]int{21, 14, 7}},
		{1_200_000, [3]int{16, 11, 6}, [3]int{16, 11, 6}},
		{1_250_000, [3]int{11, 8, 4}, [3]int{11, 8, 4}},
		{1_300_000, [3]int{6, 4, 2}, [3]int{6, 4, 2}},
		{1_330_000, [3]int{3, 2, 1}, [3]int{3, 2, 1}},
		{1_330_001, [3]int{0, 0, 0}, [3]int{0, 0, 0}},
	}

	for _, tt := range tests {
		for tier, totalIncome := range []int{9_000_000, 9_500_000, 10_000_000} {
			t.Run(fmt.Sprintf("%d/%d", tt.spouseIncome, totalIncome), func(t *testing.T) {
				t.Parallel()

				incomeTax, residentTax := deductionOf(
					furusato.TaxCalculationInput{MiscellaneousIncome: totalIncome},
					func(input *furusato.TaxCalculationInput) {
						input.SpouseDeduction = true
						input.SpouseIncome = tt.spouseIncome
					},
				)

				assert.Equal(t, tt.incomeTax[tier]*10_000, incomeTax, "所得税")
				assert.Equal(t, tt.residentTax[tier]*10_000, residentTax, "住民税")
			})
		}
	}
}

// 国税庁 No.1177 と横浜市の表のとおりになる.
func TestSpecificRelativeDeduction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		incomes         []int
		wantIncomeTax   int
		wantResidentTax int
	}{
		{[]int{620_001}, 630_000, 450_000},
		{[]int{850_000}, 630_000, 450_000},
		{[]int{900_000}, 610_000, 450_000},
		{[]int{950_000}, 510_000, 450_000},
		{[]int{1_000_000}, 410_000, 410_000},
		{[]int{1_050_000}, 310_000, 310_000},
		{[]int{1_100_000}, 210_000, 210_000},
		{[]int{1_150_000}, 110_000, 110_000},
		{[]int{1_200_000}, 60_000, 60_000},
		{[]int{1_230_000}, 30_000, 30_000},
		{[]int{1_230_001}, 0, 0},
		{[]int{900_000, 1_100_000}, 820_000, 660_000},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.incomes), func(t *testing.T) {
			t.Parallel()

			incomeTax, residentTax := deductionOf(
				furusato.TaxCalculationInput{MiscellaneousIncome: 8_000_000},
				func(input *furusato.TaxCalculationInput) { input.SpecificRelativeIncomes = tt.incomes },
			)

			assert.Equal(t, tt.wantIncomeTax, incomeTax, "所得税")
			assert.Equal(t, tt.wantResidentTax, residentTax, "住民税")
		})
	}
}

func TestOtherDeductions(t *testing.T) {
	t.Parallel()

	type input = furusato.TaxCalculationInput

	tests := []struct {
		name            string
		totalIncome     int
		change          func(*input)
		wantIncomeTax   int
		wantResidentTax int
	}{
		{"障害者", 4_000_000, func(i *input) { i.DisabledCount = 1 }, 270_000, 260_000},
		{"特別障害者", 4_000_000, func(i *input) { i.SpecialDisabledCount = 1 }, 400_000, 300_000},
		{"同居特別障害者", 4_000_000, func(i *input) { i.CohabitingSpecialDisabledCount = 1 }, 750_000, 530_000},
		{"ひとり親", 5_000_000, func(i *input) { i.SingleParent = furusato.SingleFather }, 350_000, 300_000},
		{"ひとり親・所得500万円超", 5_000_001, func(i *input) { i.SingleParent = furusato.SingleMother }, 0, 0},
		{"寡婦", 5_000_000, func(i *input) { i.SingleParent = furusato.Widow }, 270_000, 260_000},
		{"iDeCo", 4_000_000, func(i *input) { i.SmallBusinessMutualAid = 276_000 }, 276_000, 276_000},
		{"医療費控除は200万円まで", 8_000_000, func(i *input) { i.MedicalExpenses = 3_000_000 }, 2_000_000, 2_000_000},
		{"新制度の生命保険・端数切り上げ", 4_000_000, func(i *input) { i.LifeInsuranceGeneral = 40_001 }, 30_001, 24_001},
		{"旧制度の生命保険だけ", 4_000_000, func(i *input) { i.OldLifeInsuranceGeneral = 120_000 }, 50_000, 35_000},
		{
			"新旧両方で旧制度が多い", 4_000_000,
			func(i *input) { i.LifeInsurancePension, i.OldLifeInsurancePension = 80_000, 100_000 },
			50_000, 35_000,
		},
		{
			"新旧両方で合計が上限", 4_000_000,
			func(i *input) { i.LifeInsurancePension, i.OldLifeInsurancePension = 80_000, 20_000 },
			40_000, 28_000,
		},
		{
			"23歳未満の扶養親族がいれば一般生命保険は6万円まで", 4_000_000,
			func(i *input) { i.LifeInsuranceGeneral, i.HasDependentUnder23 = 120_000, true },
			60_000, 28_000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			incomeTax, residentTax := deductionOf(input{MiscellaneousIncome: tt.totalIncome}, tt.change)

			assert.Equal(t, tt.wantIncomeTax, incomeTax, "所得税")
			assert.Equal(t, tt.wantResidentTax, residentTax, "住民税")
		})
	}
}

// 本人の合計所得金額が89万円を超えると勤労学生控除を受けられない.
// この所得では所得税の課税所得が基礎控除だけで0円になるため、住民税で確かめる.
func TestWorkingStudentDeduction(t *testing.T) {
	t.Parallel()

	base := furusato.TaxCalculationInput{SalaryIncome: 1_600_000}
	enable := func(input *furusato.TaxCalculationInput) { input.WorkingStudent = true }

	_, residentTax := deductionOf(base, enable)
	assert.Equal(t, 260_000, residentTax, "所得86万円")

	base.SalaryIncome = 1_630_001
	_, residentTax = deductionOf(base, enable)
	assert.Equal(t, 0, residentTax, "所得89万円超")
}

// 令和8年分の基礎控除. 課税所得 = 所得 - 基礎控除.
func TestBasicDeduction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		totalIncome     int
		wantIncomeTax   int
		wantResidentTax int
	}{
		{4_890_000, 1_040_000, 430_000},
		{4_890_001, 670_000, 430_000},
		{6_550_000, 670_000, 430_000},
		{6_550_001, 620_000, 430_000},
		{23_500_000, 620_000, 430_000},
		{24_000_000, 480_000, 430_000},
		{24_500_000, 320_000, 290_000},
		{25_000_000, 160_000, 150_000},
		{25_000_001, 0, 0},
	}

	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.totalIncome), func(t *testing.T) {
			t.Parallel()

			input := furusato.TaxCalculationInput{MiscellaneousIncome: tt.totalIncome}

			assert.Equal(t, tt.totalIncome-tt.wantIncomeTax, input.TaxableIncomeForIncomeTax(), "所得税")
			assert.Equal(t, tt.totalIncome-tt.wantResidentTax, input.TaxableIncomeForResidentTax(), "住民税")
		})
	}
}

// 給与所得. 住民税の課税所得に基礎控除43万円を足して確かめる.
func TestSalaryIncome(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input furusato.TaxCalculationInput
		want  int
	}{
		{"最低保障額74万円", furusato.TaxCalculationInput{SalaryIncome: 2_000_000}, 1_260_000},
		{"219万6,000円以上220万円未満", furusato.TaxCalculationInput{SalaryIncome: 2_199_999}, 1_456_000},
		{"4,000円単位に切り捨て", furusato.TaxCalculationInput{SalaryIncome: 5_003_999}, 3_560_000},
		{"660万円以上は切り捨てない", furusato.TaxCalculationInput{SalaryIncome: 7_001_000}, 5_200_900},
		{"調整控除なし", furusato.TaxCalculationInput{SalaryIncome: 9_000_000}, 7_050_000},
		{
			"所得金額調整控除",
			furusato.TaxCalculationInput{SalaryIncome: 9_000_000, HasDependentUnder23: true},
			7_000_000,
		},
		{
			"所得金額調整控除の上限",
			furusato.TaxCalculationInput{SalaryIncome: 12_000_000, HasDependentUnder23: true},
			9_900_000,
		},
		{
			"事業の赤字に青色申告特別控除は効かない",
			furusato.TaxCalculationInput{
				SalaryIncome: 9_000_000, BusinessIncome: -1_000_000,
				DeclarationMethod: furusato.ElectronicDeclaration,
			},
			6_050_000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.input.TaxableIncomeForResidentTax()+430_000)
		})
	}

	// 給与がなければ給与所得は0円で、ほかの所得を減らさない
	onlyBusiness := furusato.TaxCalculationInput{BusinessIncome: 3_000_000}
	assert.Equal(t, 2_570_000, onlyBusiness.TaxableIncomeForResidentTax())
}

// 青色申告特別控除を引いた後の所得で、基礎控除の区分を決める.
func TestTotalIncomeAfterBlueDeduction(t *testing.T) {
	t.Parallel()

	input := furusato.TaxCalculationInput{
		BusinessIncome:    5_500_000,
		DeclarationMethod: furusato.ElectronicDeclaration,
	}

	// 所得485万円 - 基礎控除104万円
	assert.Equal(t, 3_810_000, input.TaxableIncomeForIncomeTax())
}

// 調整控除. 所得割額 = 課税所得×10.025% - 調整控除（100円未満切り捨て）.
func TestResidentTaxAdjustmentDeduction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input furusato.TaxCalculationInput
		want  int
	}{
		{
			// 課税所得 157万円、差 5万円 → 157,392 - 2,500
			"200万円以下・基礎控除だけ",
			furusato.TaxCalculationInput{MiscellaneousIncome: 2_000_000},
			154_800,
		},
		{
			// 課税所得 129万円、差 5+18 = 23万円 → 129,322 - 11,500
			"200万円以下・特定扶養1人",
			furusato.TaxCalculationInput{MiscellaneousIncome: 2_170_000, SpecificDependentCount: 1},
			117_800,
		},
		{
			// 課税所得 206万円、差 5+18 = 23万円 → 206,515 - (23万 - 6万)×5% = 8,500
			"200万円超・特定扶養1人",
			furusato.TaxCalculationInput{MiscellaneousIncome: 2_940_000, SpecificDependentCount: 1},
			198_000,
		},
		{
			// 課税所得 3万円が差より小さい → 3,007 - 1,500
			"課税所得が差より小さい",
			furusato.TaxCalculationInput{MiscellaneousIncome: 460_000},
			1_500,
		},
		{
			// 課税所得 2,600万円 → 2,606,500円から引かない
			"合計所得2,500万円超は対象外",
			furusato.TaxCalculationInput{MiscellaneousIncome: 26_000_000},
			2_606_500,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.input.ResidentTax(false))
		})
	}
}

// 復興特別所得税は住宅ローン控除を引いた後の所得税額にかかる.
func TestHousingLoanDeduction(t *testing.T) {
	t.Parallel()

	// 所得税の課税所得 700万円 → 974,000円（国税庁 No.2260 の例）
	input := furusato.TaxCalculationInput{MiscellaneousIncome: 7_620_000}
	assert.Equal(t, 994_400, input.IncomeTax(true))

	input.HousingLoanDeduction = 200_000
	assert.Equal(t, 790_200, input.IncomeTax(true), "(974,000 - 200,000) × 1.021")

	// 所得税の課税所得 96万円 → 所得税 48,000円、引ききれない額 352,000円
	low := furusato.TaxCalculationInput{MiscellaneousIncome: 2_000_000}
	before := low.ResidentTax(false)
	assert.Equal(t, 154_800, before)

	low.HousingLoanDeduction = 400_000

	// (96万 + 104万 - 48万) = 152万円の7%は 106,400円、5%は 76,000円. 2026年以降の入居は 96万円の5%で 48,000円
	for year, limit := range map[int]int{0: 106_400, 2021: 106_400, 2022: 76_000, 2025: 76_000, 2026: 48_000} {
		low.HousingLoanMoveInYear = year
		// 所得割額 154,892円から引く
		assert.Equal(t, (154_892-limit)/100*100, low.ResidentTax(false), "入居年 %d", year)
	}
}

// ふるさと納税の上限は、住宅ローン控除を住民税から引いても変わらない.
func TestFurusatonozeiLimitIgnoresHousingLoan(t *testing.T) {
	t.Parallel()

	input := furusato.TaxCalculationInput{SalaryIncome: 5_000_000, SocialInsurance: 700_000}
	want := input.FurusatonozeiLimit()
	input.HousingLoanDeduction = 300_000

	assert.Equal(t, want, input.FurusatonozeiLimit())
}

// 特例分の割合は、住民税の課税所得から人的控除差調整額を引いた額で決まる.
func TestFurusatoSpecialDeductionRate(t *testing.T) {
	t.Parallel()

	// 所得税の課税所得は 6,930,000円（20%）、住民税側は 7,140,000 - 50,000 - 140,000 = 6,950,000円（69.58%）
	input := furusato.TaxCalculationInput{MiscellaneousIncome: 7_570_000}
	// 基本分 9,800 + 特例分 98,000×69.58% = 68,188
	assert.Equal(t, 78_000, input.FurusatoDeductionOfResidentTax(100_000))

	// 1,000円増えると 66.517% になる. 基本分 9,800 + 特例分 65,186
	input.MiscellaneousIncome += 1000
	assert.Equal(t, 75_000, input.FurusatoDeductionOfResidentTax(100_000))
}

// 寄附金控除で税率の区分が下がるときは、下がった区分の税率で計算する.
func TestIncomeTaxBracketAfterDonation(t *testing.T) {
	t.Parallel()

	// 課税所得 7,000,000円 → 6,902,000円
	// 994,454円 → (6,902,000×20% - 427,500)×1.021 = 972,910円
	input := furusato.TaxCalculationInput{MiscellaneousIncome: 7_620_000}
	assert.Equal(t, 994_400-972_900, input.FurusatoDeductionOfIncomeTax(100_000))
}

// 自己負担額以下の寄附では何も控除されない.
func TestFurusatoDeductionBelowSelfPayment(t *testing.T) {
	t.Parallel()

	input := furusato.TaxCalculationInput{MiscellaneousIncome: 7_620_000}

	assert.Equal(t, 0, input.FurusatoDeductionOfIncomeTax(1000))
	assert.Equal(t, 0, input.FurusatoDeductionOfResidentTax(1000))
}

func TestLoadInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{"新しい項目を書いていない設定", "salaryIncome: 5000000\ndeclarationMethod: none\n", false},
		{"新しい項目を書いた設定", "specificRelativeIncomes: [900000]\nsingleParent: mother\n", false},
		{"特定扶養親族に当たる所得", "specificRelativeIncomes: [620000]\n", true},
		{"ひとり親の区分の誤り", "singleParent: yes-please\n", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "furusato.yml")
			require.NoError(t, os.WriteFile(path, []byte(tt.yaml), 0o600))

			_, err := furusato.LoadInput(path)
			if tt.wantErr {
				require.Error(t, err)

				return
			}

			require.NoError(t, err)
		})
	}
}

func TestTemplateIsLoadable(t *testing.T) {
	t.Parallel()

	_, err := furusato.LoadInput("../furusato.template.yml")
	require.NoError(t, err)
}
