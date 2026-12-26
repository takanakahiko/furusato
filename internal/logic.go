package furusato

import "fmt"

const (
	// residentTaxRate は住民税率（10万分率）.
	// 横浜市: 市民税8% + 県民税2.025%(2% + 水源環境保全税0.025%) = 10.025%.
	residentTaxRate = 10_025

	// taxRateDenominator は10万分率の分母.
	taxRateDenominator = 100_000

	// furusatoBasicDeductionPercent はふるさと納税の住民税基本分の割合（%）.
	// 超過課税があっても、地方税法第37条の2・第314条の7により10%.
	furusatoBasicDeductionPercent = 10

	// furusatoSpecialDeductionLimitPercent はふるさと納税の特例分の上限（調整控除後の住民税所得割額に対する%）.
	furusatoSpecialDeductionLimitPercent = 20

	// furusatoSelfPayment はふるさと納税の自己負担額.
	furusatoSelfPayment = 2000

	// basicDeductionDifference は調整控除で使う基礎控除の人的控除額の差.
	basicDeductionDifference = 50_000

	// basicDeductionBaseline は、所得税の基礎控除がこの額を超える分を、
	// ふるさと納税の特例分の割合の判定と、住民税の住宅ローン控除の上限で調整するための額.
	basicDeductionBaseline = 480_000
)

// taxType は税区分を表す.
type taxType int

const (
	// incomeTaxType は所得税.
	incomeTaxType taxType = iota
	// residentTaxType は住民税.
	residentTaxType
)

// incomeTaxBasicDeduction は所得税の基礎控除（令和8年分・令和9年分）.
// https://www.nta.go.jp/users/gensen/2026kiso/index.htm
// https://www.nta.go.jp/publication/pamph/gensen/2026kaisei.pdf
func incomeTaxBasicDeduction(totalIncome int) int {
	switch {
	case totalIncome <= 4_890_000:
		return 1_040_000
	case totalIncome <= 6_550_000:
		return 670_000
	case totalIncome <= 23_500_000:
		return 620_000
	case totalIncome <= 24_000_000:
		return 480_000
	case totalIncome <= 24_500_000:
		return 320_000
	case totalIncome <= 25_000_000:
		return 160_000
	default:
		return 0
	}
}

// residentTaxBasicDeduction は住民税の基礎控除（地方税法第34条・第314条の2）.
func residentTaxBasicDeduction(totalIncome int) int {
	switch {
	case totalIncome <= 24_000_000:
		return 430_000
	case totalIncome <= 24_500_000:
		return 290_000
	case totalIncome <= 25_000_000:
		return 150_000
	default:
		return 0
	}
}

// blueDeduction は青色申告控除額.
func blueDeduction(method DeclarationMethod, businessIncome int) int {
	var baseDeduction int

	switch method {
	case NoneDeclaration:
		baseDeduction = 0
	case ElectronicDeclaration:
		baseDeduction = 650_000
	case PaperDeclaration:
		baseDeduction = 550_000
	case SimpleDeclaration:
		baseDeduction = 100_000
	default:
		fmt.Println("不正な申請方法が指定されました。青色申告控除なしを適用します。")

		baseDeduction = 0
	}

	// 事業所得が赤字のときは控除しない
	return max(0, min(baseDeduction, businessIncome))
}

// salaryIncomeAfterDeduction は給与所得控除後の給与等の金額（令和8年分・令和9年分）.
// 660万円未満は所得税法別表第五により、収入を4,000円単位に切り捨てて計算する.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1410.htm
func salaryIncomeAfterDeduction(income int) int {
	truncated := income / 4000 * 4000

	switch {
	case income < 741_000:
		return 0
	case income < 2_191_000:
		return income - 740_000
	case income < 2_193_000:
		return 1_451_000
	case income < 2_196_000:
		return 1_453_000
	case income < 2_200_000:
		return 1_456_000
	case income < 3_600_000:
		return truncated*7/10 - 80_000
	case income < 6_600_000:
		return truncated*8/10 - 440_000
	case income <= 8_500_000:
		return income*9/10 - 1_100_000
	default:
		return income - 1_950_000
	}
}

// hasDependentUnder23 は23歳未満の扶養親族がいるかどうか.
func hasDependentUnder23(input TaxCalculationInput) bool {
	return input.HasDependentUnder23 || input.SpecificDependentCount > 0
}

// salaryIncomeAdjustment は子ども・特別障害者等を有する者等の所得金額調整控除.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1411.htm
func salaryIncomeAdjustment(input TaxCalculationInput) int {
	hasSpecialDisabled := input.SpecialDisabledCount > 0 || input.CohabitingSpecialDisabledCount > 0

	if !hasDependentUnder23(input) && !hasSpecialDisabled {
		return 0
	}

	return divideRoundingUp(max(0, min(input.SalaryIncome, 10_000_000)-8_500_000), 10)
}

// totalIncome は合計所得金額.
// 給与所得控除、所得金額調整控除、青色申告特別控除を引いた後の額.
func totalIncome(input TaxCalculationInput) int {
	businessIncome := input.BusinessIncome - blueDeduction(input.DeclarationMethod, input.BusinessIncome)

	return salaryIncomeAfterDeduction(input.SalaryIncome) - salaryIncomeAdjustment(input) +
		input.MiscellaneousIncome + businessIncome
}

// earthquakeInsuranceDeduction は地震保険料控除額.
// 所得税: 支払額全額（上限50,000円）
// 住民税: 支払額の1/2（上限25,000円）
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1145.htm
func earthquakeInsuranceDeduction(input TaxCalculationInput, taxType taxType) int {
	var deduction, maxDeduction int

	switch taxType {
	case incomeTaxType:
		deduction = input.EarthquakeInsurance
		maxDeduction = 50_000
	case residentTaxType:
		deduction = input.EarthquakeInsurance / 2
		maxDeduction = 25_000
	default:
		return 0
	}

	return min(deduction, maxDeduction)
}

// lifeInsuranceBracket は生命保険料控除の1区分の控除額.
// 保険料のうち full までは全額、full から half までは1/2、half から quarter までは1/4を足した額になる.
// 1円未満の端数は切り上げる.
// https://www.nta.go.jp/taxes/tetsuzuki/shinsei/annai/gensen/pdf/2026bun_04.pdf
func lifeInsuranceBracket(premium, full, half, quarter int) int {
	switch {
	case premium <= full:
		return premium
	case premium <= half:
		return full + divideRoundingUp(premium-full, 2)
	default:
		return full + (half-full)/2 + divideRoundingUp(min(premium, quarter)-half, 4)
	}
}

// newLifeInsuranceDeduction は新制度（2012年1月1日以降の契約）の1区分の控除額.
func newLifeInsuranceDeduction(premium int, taxType taxType) int {
	if taxType == residentTaxType {
		return lifeInsuranceBracket(premium, 12_000, 32_000, 56_000)
	}

	return lifeInsuranceBracket(premium, 20_000, 40_000, 80_000)
}

// oldLifeInsuranceDeduction は旧制度（2011年12月31日以前の契約）の1区分の控除額.
func oldLifeInsuranceDeduction(premium int, taxType taxType) int {
	if taxType == residentTaxType {
		return lifeInsuranceBracket(premium, 15_000, 40_000, 70_000)
	}

	return lifeInsuranceBracket(premium, 25_000, 50_000, 100_000)
}

// lifeInsuranceDeduction は生命保険料控除の合計額.
// 所得税: 各区分上限40,000円（旧制度だけなら50,000円）、合計上限120,000円
// 住民税: 各区分上限28,000円（旧制度だけなら35,000円）、合計上限70,000円
// 令和8年分・令和9年分の所得税は、23歳未満の扶養親族がいれば一般生命保険料（新制度）の上限が60,000円になる.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1140.htm
func lifeInsuranceDeduction(input TaxCalculationInput, taxType taxType) int {
	categoryLimit, totalLimit := 40_000, 120_000
	if taxType == residentTaxType {
		categoryLimit, totalLimit = 28_000, 70_000
	}

	// 新制度と旧制度の両方がある区分は、合計（上限あり）と旧制度だけの額の大きいほう
	combine := func(newDeduction, oldDeduction, limit int) int {
		return max(oldDeduction, min(newDeduction+oldDeduction, limit))
	}

	generalLimit := categoryLimit
	newGeneral := newLifeInsuranceDeduction(input.LifeInsuranceGeneral, taxType)

	if taxType == incomeTaxType && hasDependentUnder23(input) {
		generalLimit = 60_000
		newGeneral = lifeInsuranceBracket(input.LifeInsuranceGeneral, 30_000, 60_000, 120_000)
	}

	general := combine(newGeneral, oldLifeInsuranceDeduction(input.OldLifeInsuranceGeneral, taxType), generalLimit)
	medical := newLifeInsuranceDeduction(input.LifeInsuranceMedical, taxType)
	pension := combine(
		newLifeInsuranceDeduction(input.LifeInsurancePension, taxType),
		oldLifeInsuranceDeduction(input.OldLifeInsurancePension, taxType),
		categoryLimit,
	)

	return min(general+medical+pension, totalLimit)
}

// medicalDeduction は医療費控除（上限200万円）.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1120.htm
func medicalDeduction(input TaxCalculationInput) int {
	// 医療費控除
	totalIncome := totalIncome(input)

	// 医療費控除のしきい値（所得の5%または10万円のいずれか低い方）
	threshold := min(max(0, totalIncome)*5/100, 100_000)

	// 医療費控除
	return min(max(0, input.MedicalExpenses-threshold), 2_000_000)
}

// TaxableIncomeForIncomeTax は所得税にかかる課税所得.
func (input TaxCalculationInput) TaxableIncomeForIncomeTax() int {
	return taxableIncome(input, incomeTaxType)
}

// TaxableIncomeForResidentTax は住民税にかかる課税所得.
func (input TaxCalculationInput) TaxableIncomeForResidentTax() int {
	return taxableIncome(input, residentTaxType)
}

// taxableIncome は課税所得（1,000円未満の切り捨て前）.
func taxableIncome(input TaxCalculationInput, taxType taxType) int {
	totalIncome := totalIncome(input)

	// 基礎控除
	basicDeduction := incomeTaxBasicDeduction(totalIncome)
	if taxType == residentTaxType {
		basicDeduction = residentTaxBasicDeduction(totalIncome)
	}

	taxableIncome := totalIncome - basicDeduction -
		personalDeductions(input).amount(taxType) -
		medicalDeduction(input) -
		input.SocialInsurance -
		input.SmallBusinessMutualAid -
		earthquakeInsuranceDeduction(input, taxType) -
		lifeInsuranceDeduction(input, taxType)

	return max(0, taxableIncome)
}

// incomeTaxRate は所得税率（%）と控除額（復興特別所得税を含まない）.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/2260.htm
func incomeTaxRate(taxableIncome int) (int, int) {
	switch {
	case taxableIncome < 1_950_000:
		return 5, 0
	case taxableIncome < 3_300_000:
		return 10, 97_500
	case taxableIncome < 6_950_000:
		return 20, 427_500
	case taxableIncome < 9_000_000:
		return 23, 636_000
	case taxableIncome < 18_000_000:
		return 33, 1_536_000
	case taxableIncome < 40_000_000:
		return 40, 2_796_000
	default:
		return 45, 4_796_000
	}
}

// incomeTaxBase は、ふるさと納税の寄附金控除を引いて1,000円未満を切り捨てた、所得税の課税所得金額.
func incomeTaxBase(input TaxCalculationInput) int {
	// ふるさと納税は税からではなく課税所得から控除する。対象は総所得金額等の40%まで
	// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1150.htm
	donation := min(input.furusatoAmount, max(0, totalIncome(input))*40/100)
	donationDeduction := max(0, donation-furusatoSelfPayment)

	// 課税所得金額を1000円未満の端数切り捨て
	// https://www.nta.go.jp/publication/pamph/koho/kurashi/html/02_1.htm
	return truncateTo1000(max(0, taxableIncome(input, incomeTaxType)-donationDeduction))
}

// incomeTaxBeforeCredit は、住宅ローン控除と復興特別所得税を計算する前の所得税額.
func incomeTaxBeforeCredit(input TaxCalculationInput) int {
	base := incomeTaxBase(input)
	// 税率は寄附金控除を引いた後の課税所得金額で決まる
	rate, deduction := incomeTaxRate(base)

	return base*rate/100 - deduction
}

// IncomeTax は所得税(復興特別所得税を含む).
// applyHousingLoanDeduction が true の場合、住宅ローン控除を適用する.
func (input TaxCalculationInput) IncomeTax(applyHousingLoanDeduction bool) int {
	incomeTax := incomeTaxBeforeCredit(input)

	// 住宅ローン控除
	if applyHousingLoanDeduction {
		incomeTax = max(0, incomeTax-input.HousingLoanDeduction)
	}

	// 復興特別所得税（2.1%）は、住宅ローン控除を引いた後の所得税額にかかる
	// https://www.nta.go.jp/publication/pamph/koho/kurashi/pdf/000.pdf
	incomeTax += incomeTax * 21 / 1000

	// 100円未満の端数切り捨て
	// https://www.nta.go.jp/publication/pamph/koho/kurashi/html/01_1.htm
	// > 100円未満切捨て
	return truncateTo100(incomeTax)
}

// basicDeductionOverBaseline は、所得税の基礎控除のうち48万円を超える額.
func basicDeductionOverBaseline(input TaxCalculationInput) int {
	return max(0, incomeTaxBasicDeduction(totalIncome(input))-basicDeductionBaseline)
}

// housingLoanDeductionForResidentTax は住民税から控除できる住宅ローン控除額.
// 所得税から控除しきれなかった額を住民税から控除できる（上限あり、地方税法附則第5条の4）.
// https://www.soumu.go.jp/main_sosiki/jichi_zeisei/czaisei/czaisei_seido/090929.html
func housingLoanDeductionForResidentTax(input TaxCalculationInput) int {
	// 所得税から控除しきれない額
	remainingDeduction := max(0, input.HousingLoanDeduction-incomeTaxBeforeCredit(input))

	// 住民税からの控除上限額は、2021年までの入居（消費税8%か10%）なら所得税の課税総所得金額等の7%（最高136,500円）、
	// 2022年以降の入居なら5%（最高97,500円）.
	// 2025年までの入居では、所得税の基礎控除のうち48万円を超える額を課税総所得金額等に足す.
	limitBase := incomeTaxBase(input)
	if input.HousingLoanMoveInYear <= 2025 {
		limitBase += basicDeductionOverBaseline(input)
	}

	if input.HousingLoanMoveInYear <= 2021 {
		return min(remainingDeduction, limitBase*7/100, 136_500)
	}

	return min(remainingDeduction, limitBase*5/100, 97_500)
}

// residentTaxAdjustmentDeduction は住民税の調整控除（地方税法第37条・第314条の6）.
// taxableIncome は1,000円未満を切り捨てた住民税の課税所得.
func residentTaxAdjustmentDeduction(input TaxCalculationInput, taxableIncome int) int {
	if totalIncome(input) > 25_000_000 {
		return 0
	}

	difference := basicDeductionDifference + personalDeductions(input).difference

	if taxableIncome <= 2_000_000 {
		return min(difference, taxableIncome) * 5 / 100
	}

	return max(difference-(taxableIncome-2_000_000), 50_000) * 5 / 100
}

// residentTaxAfterAdjustment は、調整控除だけを引いた住民税所得割額.
// ふるさと納税の特例分の上限（2割）は、住宅ローン控除を引く前のこの額で決まる（地方税法第37条の2・第314条の7）.
func residentTaxAfterAdjustment(input TaxCalculationInput) int {
	// 1000円未満の端数切り捨て
	// https://www.city.tokyo-nakano.lg.jp/kurashi/zeikin/jyuminzei-kazei/jyuminzei-keisanrei.html
	// > 課税標準額は、所得合計額から所得控除合計額を差し引いた額（1,000円未満切り捨て）です。
	taxableIncome := truncateTo1000(taxableIncome(input, residentTaxType))

	return taxableIncome*residentTaxRate/taxRateDenominator - residentTaxAdjustmentDeduction(input, taxableIncome)
}

// furusatoSpecialDeductionRate はふるさと納税の特例分の割合（10万分率、復興特別所得税を反映済み）.
// 所得税の課税所得ではなく、住民税の課税総所得金額から人的控除差調整額を引いた額で決まる.
// https://www.city.yokohama.lg.jp/kurashi/koseki-zei-hoken/zeikin/y-shizei/kojin-shiminzei-kenminzei/kojin-shiminzei-shosai/zeigakukoujoR8.html
//
//nolint:lll // URLが長いため
func furusatoSpecialDeductionRate(input TaxCalculationInput) int {
	adjustment := basicDeductionDifference + personalDeductions(input).difference + basicDeductionOverBaseline(input)
	base := truncateTo1000(taxableIncome(input, residentTaxType)) - adjustment

	switch {
	case base < 0:
		return 90_000
	case base <= 1_950_000:
		return 84_895
	case base <= 3_300_000:
		return 79_790
	case base <= 6_950_000:
		return 69_580
	case base <= 9_000_000:
		return 66_517
	case base <= 18_000_000:
		return 56_307
	case base <= 40_000_000:
		return 49_160
	default:
		return 44_055
	}
}

// furusatoResidentTaxCredit はふるさと納税による住民税の寄附金税額控除（基本分と特例分）.
func furusatoResidentTaxCredit(input TaxCalculationInput) int {
	// 基本分の対象は総所得金額等の30%まで
	basicTarget := min(input.furusatoAmount, max(0, totalIncome(input))*30/100)
	basic := max(0, basicTarget-furusatoSelfPayment) * furusatoBasicDeductionPercent / 100

	// 特例分（調整控除後の住民税所得割額の2割が上限）
	// https://www.soumu.go.jp/main_sosiki/jichi_zeisei/czaisei/czaisei_seido/furusato/mechanism/deduction.html
	specialTarget := max(0, input.furusatoAmount-furusatoSelfPayment)
	special := specialTarget * furusatoSpecialDeductionRate(input) / taxRateDenominator
	specialLimit := residentTaxAfterAdjustment(input) * furusatoSpecialDeductionLimitPercent / 100

	return basic + min(special, specialLimit)
}

// ResidentTax は住民税所得割額(均等割額は含まない).
// applyFurusatoDeduction が true の場合、ふるさと納税による控除を適用する.
func (input TaxCalculationInput) ResidentTax(applyFurusatoDeduction bool) int {
	residentTax := residentTaxAfterAdjustment(input) - housingLoanDeductionForResidentTax(input)

	if applyFurusatoDeduction {
		residentTax -= furusatoResidentTaxCredit(input)
	}

	return truncateTo100(max(0, residentTax))
}

// FurusatoDeductionOfIncomeTax はふるさと納税による所得税の控除額.
func (input TaxCalculationInput) FurusatoDeductionOfIncomeTax(furusatoAmount int) int {
	inputWithFurusato := input
	inputWithFurusato.furusatoAmount = furusatoAmount

	return input.IncomeTax(true) - inputWithFurusato.IncomeTax(true)
}

// FurusatoDeductionOfResidentTax はふるさと納税による住民税の控除額.
func (input TaxCalculationInput) FurusatoDeductionOfResidentTax(furusatoAmount int) int {
	inputWithFurusato := input
	inputWithFurusato.furusatoAmount = furusatoAmount

	return input.ResidentTax(false) - inputWithFurusato.ResidentTax(true)
}

// FurusatonozeiLimit はふるさと納税の控除上限額.
// 住民税の特例分が、調整控除後の所得割額の2割に達する寄附額.
// https://www.soumu.go.jp/main_sosiki/jichi_zeisei/czaisei/czaisei_seido/furusato/mechanism/deduction.html
func (input TaxCalculationInput) FurusatonozeiLimit() int {
	// 所得割額 × 20％ = (X - 2,000円) × 特例分の割合
	// X = 所得割額 × 20％ / 特例分の割合 + 2,000円
	return residentTaxAfterAdjustment(input)*furusatoSpecialDeductionLimitPercent*(taxRateDenominator/100)/
		furusatoSpecialDeductionRate(input) + furusatoSelfPayment
}

// divideRoundingUp は端数を切り上げて割る. n は0以上であること.
func divideRoundingUp(n, divisor int) int {
	return (n + divisor - 1) / divisor
}

// truncateTo1000 は1000円未満を切り捨てる.
func truncateTo1000(n int) int {
	return n / 1000 * 1000
}

// truncateTo100 は100円未満を切り捨てる.
func truncateTo100(n int) int {
	return n / 100 * 100
}
