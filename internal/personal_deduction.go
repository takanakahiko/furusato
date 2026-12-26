package furusato

const (
	// dependentIncomeLimit は同一生計配偶者・扶養親族と認められる合計所得金額の上限（令和8年分以後）.
	// これを超える配偶者は配偶者特別控除、19歳以上23歳未満の親族は特定親族特別控除の対象になる.
	// https://www.nta.go.jp/users/gensen/2026kiso/index.htm
	dependentIncomeLimit = 620_000

	// singleParentIncomeLimit はひとり親控除・寡婦控除を受けられる本人の合計所得金額の上限.
	singleParentIncomeLimit = 5_000_000

	// workingStudentIncomeLimit は勤労学生控除を受けられる本人の合計所得金額の上限（令和8年分以後）.
	workingStudentIncomeLimit = 890_000

	// workingStudentOtherIncomeLimit は勤労学生控除を受けられる、勤労によらない所得の上限.
	workingStudentOtherIncomeLimit = 100_000
)

// personalDeduction は人的控除の額.
type personalDeduction struct {
	// incomeTax は所得税の控除額
	incomeTax int
	// residentTax は住民税の控除額
	residentTax int
	// difference は調整控除と、ふるさと納税の特例分の割合の判定に使う「人的控除額の差」.
	// 地方税法第314条の6が定める額で、実際の控除額の差とは一致しないものがある.
	difference int
}

// noPersonalDeduction は控除なし.
func noPersonalDeduction() personalDeduction {
	return personalDeduction{incomeTax: 0, residentTax: 0, difference: 0}
}

// add は人的控除の額を足し合わせる.
func (d personalDeduction) add(other personalDeduction) personalDeduction {
	return personalDeduction{
		incomeTax:   d.incomeTax + other.incomeTax,
		residentTax: d.residentTax + other.residentTax,
		difference:  d.difference + other.difference,
	}
}

// times は人的控除の額を人数分にする.
func (d personalDeduction) times(count int) personalDeduction {
	return personalDeduction{
		incomeTax:   d.incomeTax * count,
		residentTax: d.residentTax * count,
		difference:  d.difference * count,
	}
}

// amount は税区分に応じた控除額.
func (d personalDeduction) amount(taxType taxType) int {
	if taxType == residentTaxType {
		return d.residentTax
	}

	return d.incomeTax
}

// personalDeductions は基礎控除を除く人的控除の合計.
func personalDeductions(input TaxCalculationInput) personalDeduction {
	return spouseDeduction(input).
		add(dependentDeduction(input)).
		add(specificRelativeDeduction(input)).
		add(disabilityDeduction(input)).
		add(singleParentDeduction(input)).
		add(workingStudentDeduction(input))
}

// spouseDeduction は配偶者控除と配偶者特別控除.
// 本人の合計所得金額が900万円を超えると減り、1,000万円を超えると受けられない.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1191.htm
func spouseDeduction(input TaxCalculationInput) personalDeduction {
	income := totalIncome(input)

	if !input.SpouseDeduction || income > 10_000_000 {
		return noPersonalDeduction()
	}

	if input.SpouseIncome > dependentIncomeLimit {
		return spouseSpecialDeduction(input.SpouseIncome, income)
	}

	if input.ElderlySpouse {
		return elderlySpouseDeduction(income)
	}

	switch {
	case income <= 9_000_000:
		return personalDeduction{incomeTax: 380_000, residentTax: 330_000, difference: 50_000}
	case income <= 9_500_000:
		return personalDeduction{incomeTax: 260_000, residentTax: 220_000, difference: 40_000}
	default:
		return personalDeduction{incomeTax: 130_000, residentTax: 110_000, difference: 20_000}
	}
}

// elderlySpouseDeduction は老人控除対象配偶者（70歳以上）の配偶者控除.
// 本人の合計所得金額が1,000万円以下であることを前提にする.
func elderlySpouseDeduction(income int) personalDeduction {
	switch {
	case income <= 9_000_000:
		return personalDeduction{incomeTax: 480_000, residentTax: 380_000, difference: 100_000}
	case income <= 9_500_000:
		return personalDeduction{incomeTax: 320_000, residentTax: 260_000, difference: 60_000}
	default:
		return personalDeduction{incomeTax: 160_000, residentTax: 130_000, difference: 30_000}
	}
}

// incomeBracket は、所得が limit 以下のときの控除額.
type incomeBracket struct {
	limit  int
	amount int
}

// lookupBracket は所得に当てはまる控除額を返す. どの区分も超えるときは0円.
func lookupBracket(income int, brackets []incomeBracket) int {
	for _, bracket := range brackets {
		if income <= bracket.limit {
			return bracket.amount
		}
	}

	return 0
}

// spouseSpecialDeduction は配偶者特別控除.
// 本人の合計所得金額が900万円を超える場合は、900万円以下の場合の額の3分の2、
// 950万円を超える場合は3分の1（いずれも1万円未満切り上げ）.
// 人的控除額の差は、対象になる配偶者の所得が55万円未満に限られるため、62万円を超える場合は0円.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1195.htm
func spouseSpecialDeduction(spouseIncome, income int) personalDeduction {
	incomeTax := spouseSpecialDeductionBase(spouseIncome)
	// 住民税は33万円が上限で、それ以外は所得税と同じ額
	residentTax := min(incomeTax, 330_000)

	numerator := 3

	switch {
	case income > 9_500_000:
		numerator = 1
	case income > 9_000_000:
		numerator = 2
	}

	return personalDeduction{
		incomeTax:   divideRoundingUp(incomeTax*numerator, 30_000) * 10_000,
		residentTax: divideRoundingUp(residentTax*numerator, 30_000) * 10_000,
		difference:  0,
	}
}

// spouseSpecialDeductionBase は本人の合計所得金額が900万円以下の場合の、所得税の配偶者特別控除額.
func spouseSpecialDeductionBase(spouseIncome int) int {
	return lookupBracket(spouseIncome, []incomeBracket{
		{limit: 950_000, amount: 380_000},
		{limit: 1_000_000, amount: 360_000},
		{limit: 1_050_000, amount: 310_000},
		{limit: 1_100_000, amount: 260_000},
		{limit: 1_150_000, amount: 210_000},
		{limit: 1_200_000, amount: 160_000},
		{limit: 1_250_000, amount: 110_000},
		{limit: 1_300_000, amount: 60_000},
		{limit: 1_330_000, amount: 30_000},
	})
}

// dependentDeduction は扶養控除.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1180.htm
//
// https://www.city.yokohama.lg.jp/kurashi/koseki-zei-hoken/zeikin/y-shizei/kojin-shiminzei-kenminzei/kojin-shiminzei-shosai/shotokukoujoR8.html
//
//nolint:lll // URLが長いため
func dependentDeduction(input TaxCalculationInput) personalDeduction {
	general := personalDeduction{incomeTax: 380_000, residentTax: 330_000, difference: 50_000}
	specific := personalDeduction{incomeTax: 630_000, residentTax: 450_000, difference: 180_000}
	elderly := personalDeduction{incomeTax: 480_000, residentTax: 380_000, difference: 100_000}
	cohabitingParent := personalDeduction{incomeTax: 580_000, residentTax: 450_000, difference: 130_000}

	return general.times(input.DependentCount).
		add(specific.times(input.SpecificDependentCount)).
		add(elderly.times(input.ElderlyDependentCount)).
		add(cohabitingParent.times(input.CohabitingElderlyParentCount))
}

// specificRelativeDeduction は特定親族特別控除.
// 人的控除額の差は0円（調整控除の対象に含まれない）.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1177.htm
func specificRelativeDeduction(input TaxCalculationInput) personalDeduction {
	total := noPersonalDeduction()

	for _, relativeIncome := range input.SpecificRelativeIncomes {
		incomeTax := specificRelativeDeductionForIncomeTax(relativeIncome)

		total = total.add(personalDeduction{
			incomeTax: incomeTax,
			// 住民税は45万円が上限で、それ以外は所得税と同じ額
			residentTax: min(incomeTax, 450_000),
			difference:  0,
		})
	}

	return total
}

// specificRelativeDeductionForIncomeTax は1人分の、所得税の特定親族特別控除額.
func specificRelativeDeductionForIncomeTax(relativeIncome int) int {
	return lookupBracket(relativeIncome, []incomeBracket{
		{limit: 850_000, amount: 630_000},
		{limit: 900_000, amount: 610_000},
		{limit: 950_000, amount: 510_000},
		{limit: 1_000_000, amount: 410_000},
		{limit: 1_050_000, amount: 310_000},
		{limit: 1_100_000, amount: 210_000},
		{limit: 1_150_000, amount: 110_000},
		{limit: 1_200_000, amount: 60_000},
		{limit: 1_230_000, amount: 30_000},
	})
}

// disabilityDeduction は障害者控除.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1160.htm
func disabilityDeduction(input TaxCalculationInput) personalDeduction {
	general := personalDeduction{incomeTax: 270_000, residentTax: 260_000, difference: 10_000}
	special := personalDeduction{incomeTax: 400_000, residentTax: 300_000, difference: 100_000}
	cohabitingSpecial := personalDeduction{incomeTax: 750_000, residentTax: 530_000, difference: 220_000}

	return general.times(input.DisabledCount).
		add(special.times(input.SpecialDisabledCount)).
		add(cohabitingSpecial.times(input.CohabitingSpecialDisabledCount))
}

// singleParentDeduction はひとり親控除と寡婦控除.
// 人的控除額の差は、父であるひとり親だけ1万円になる.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1170.htm
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1171.htm
func singleParentDeduction(input TaxCalculationInput) personalDeduction {
	if totalIncome(input) > singleParentIncomeLimit {
		return noPersonalDeduction()
	}

	switch input.SingleParent {
	case SingleMother:
		return personalDeduction{incomeTax: 350_000, residentTax: 300_000, difference: 50_000}
	case SingleFather:
		return personalDeduction{incomeTax: 350_000, residentTax: 300_000, difference: 10_000}
	case Widow:
		return personalDeduction{incomeTax: 270_000, residentTax: 260_000, difference: 10_000}
	case NotSingleParent:
		return noPersonalDeduction()
	default:
		return noPersonalDeduction()
	}
}

// workingStudentDeduction は勤労学生控除.
// https://www.nta.go.jp/taxes/shiraberu/taxanswer/shotoku/1175.htm
func workingStudentDeduction(input TaxCalculationInput) personalDeduction {
	if !input.WorkingStudent || totalIncome(input) > workingStudentIncomeLimit ||
		input.MiscellaneousIncome > workingStudentOtherIncomeLimit {
		return noPersonalDeduction()
	}

	return personalDeduction{incomeTax: 270_000, residentTax: 260_000, difference: 10_000}
}
