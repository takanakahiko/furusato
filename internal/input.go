// Package furusato はふるさと納税の控除上限額を計算するパッケージです.
package furusato

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// DeclarationMethod is 申請方法.
type DeclarationMethod int

const (
	// NoneDeclaration is 青色確定申告なし.
	NoneDeclaration DeclarationMethod = iota

	// ElectronicDeclaration is 電子申告+電子帳簿保存.
	ElectronicDeclaration

	// PaperDeclaration is 紙帳簿.
	PaperDeclaration

	// SimpleDeclaration is 簡易帳簿.
	SimpleDeclaration
)

// SingleParentType is ひとり親・寡婦の区分.
type SingleParentType string

const (
	// NotSingleParent is ひとり親・寡婦に当たらない.
	NotSingleParent SingleParentType = ""

	// SingleMother is 母であるひとり親.
	SingleMother SingleParentType = "mother"

	// SingleFather is 父であるひとり親.
	SingleFather SingleParentType = "father"

	// Widow is 寡婦.
	Widow SingleParentType = "widow"
)

var errInvalidValue = errors.New("invalid value")

// UnmarshalYAML はDeclarationMethodをYAMLからデコードする.
func (m *DeclarationMethod) UnmarshalYAML(value *yaml.Node) error {
	var str string

	err := value.Decode(&str)
	if err != nil {
		return fmt.Errorf("failed to value.Decode: %w", err)
	}

	switch str {
	case "none":
		*m = NoneDeclaration
	case "electronic":
		*m = ElectronicDeclaration
	case "paper":
		*m = PaperDeclaration
	case "simple":
		*m = SimpleDeclaration
	default:
		return fmt.Errorf("invalid declaration method: %w", errInvalidValue)
	}

	return nil
}

// TaxCalculationInput is 入力データをまとめる構造体.
type TaxCalculationInput struct {
	// SalaryIncome is 給与収入(源泉徴収票の"支払金額")
	SalaryIncome int `yaml:"salaryIncome"`
	// MiscellaneousIncome is 雑所得
	MiscellaneousIncome int `yaml:"miscellaneousIncome"`
	// BusinessIncome is 事業所得
	BusinessIncome int `yaml:"businessIncome"`
	// MedicalExpenses is 医療費
	MedicalExpenses int `yaml:"medicalExpenses"`
	// SocialInsurance is 社会保険料控除
	SocialInsurance int `yaml:"socialInsurance"`
	// DependentCount is 一般の控除対象扶養親族の数(16歳以上19歳未満、23歳以上70歳未満)
	DependentCount int `yaml:"dependentCount"`
	// SpecificDependentCount is 特定扶養親族の数(19歳以上23歳未満)
	SpecificDependentCount int `yaml:"specificDependentCount"`
	// ElderlyDependentCount is 老人扶養親族の数(70歳以上、同居老親等を除く)
	ElderlyDependentCount int `yaml:"elderlyDependentCount"`
	// CohabitingElderlyParentCount is 同居老親等の数(70歳以上で同居している本人か配偶者の父母・祖父母など)
	CohabitingElderlyParentCount int `yaml:"cohabitingElderlyParentCount"`
	// SpecificRelativeIncomes is 特定親族(19歳以上23歳未満で、合計所得金額が62万円超123万円以下)それぞれの合計所得金額
	SpecificRelativeIncomes []int `yaml:"specificRelativeIncomes"`
	// HasDependentUnder23 is 23歳未満の扶養親族(16歳未満を含む)がいるかどうか
	HasDependentUnder23 bool `yaml:"hasDependentUnder23"`
	// SpouseDeduction is 配偶者控除・配偶者特別控除の適用有無
	SpouseDeduction bool `yaml:"spouseDeduction"`
	// SpouseIncome is 配偶者の合計所得金額
	SpouseIncome int `yaml:"spouseIncome"`
	// ElderlySpouse is 配偶者が70歳以上かどうか
	ElderlySpouse bool `yaml:"elderlySpouse"`
	// DisabledCount is 障害者の数(本人、同一生計配偶者、扶養親族。特別障害者を除く)
	DisabledCount int `yaml:"disabledCount"`
	// SpecialDisabledCount is 特別障害者の数(同居特別障害者を除く)
	SpecialDisabledCount int `yaml:"specialDisabledCount"`
	// CohabitingSpecialDisabledCount is 同居特別障害者の数
	CohabitingSpecialDisabledCount int `yaml:"cohabitingSpecialDisabledCount"`
	// SingleParent is ひとり親・寡婦の区分
	SingleParent SingleParentType `yaml:"singleParent"`
	// WorkingStudent is 勤労学生かどうか
	WorkingStudent bool `yaml:"workingStudent"`
	// SmallBusinessMutualAid is 小規模企業共済等掛金(iDeCoなど)
	SmallBusinessMutualAid int `yaml:"smallBusinessMutualAid"`
	// EarthquakeInsurance is 地震保険料（控除証明書の証明額）
	EarthquakeInsurance int `yaml:"earthquakeInsurance"`
	// LifeInsuranceGeneral is 一般生命保険料（控除証明書の証明額、新制度）
	LifeInsuranceGeneral int `yaml:"lifeInsuranceGeneral"`
	// LifeInsuranceMedical is 介護医療保険料（控除証明書の証明額）
	LifeInsuranceMedical int `yaml:"lifeInsuranceMedical"`
	// LifeInsurancePension is 個人年金保険料（控除証明書の証明額、新制度）
	LifeInsurancePension int `yaml:"lifeInsurancePension"`
	// OldLifeInsuranceGeneral is 一般生命保険料（控除証明書の証明額、旧制度）
	OldLifeInsuranceGeneral int `yaml:"oldLifeInsuranceGeneral"`
	// OldLifeInsurancePension is 個人年金保険料（控除証明書の証明額、旧制度）
	OldLifeInsurancePension int `yaml:"oldLifeInsurancePension"`
	// HousingLoanDeduction is 住宅借入金等特別控除額
	HousingLoanDeduction int `yaml:"housingLoanDeduction"`
	// HousingLoanMoveInYear is 住宅ローン控除を受ける住宅に入居した年(西暦。0なら2021年以前とみなす)
	HousingLoanMoveInYear int `yaml:"housingLoanMoveInYear"`
	// DeclarationMethod is 申告方法
	DeclarationMethod DeclarationMethod `yaml:"declarationMethod"`

	// furusatoAmount is 内部的に減税効果を算出するためのふるさと納税額
	furusatoAmount int
}

// LoadInput はTaxCalculationInputをyamlから読み込む.
func LoadInput(path string) (TaxCalculationInput, error) {
	// 設定ファイルの読み込み
	file, err := os.Open(path) //nolint:gosec // ユーザー指定のパスを開くのは意図的
	if err != nil {
		return TaxCalculationInput{}, fmt.Errorf("os.Open err: %w", err)
	}

	defer func() {
		_ = file.Close()
	}()

	var input TaxCalculationInput

	err = yaml.NewDecoder(file).Decode(&input)
	if err != nil {
		return TaxCalculationInput{}, fmt.Errorf("yaml.NewDecoder().Decode err: %w", err)
	}

	err = input.validate()
	if err != nil {
		return TaxCalculationInput{}, err
	}

	return input, nil
}

// validate は、誤った区分のまま計算してしまう入力をエラーにする.
func (input TaxCalculationInput) validate() error {
	for _, income := range input.SpecificRelativeIncomes {
		if income <= dependentIncomeLimit {
			return fmt.Errorf(
				"specificRelativeIncomes must be over %d (count such relatives in specificDependentCount): %w",
				dependentIncomeLimit, errInvalidValue,
			)
		}
	}

	switch input.SingleParent {
	case NotSingleParent, SingleMother, SingleFather, Widow:
		return nil
	default:
		return fmt.Errorf("singleParent must be mother, father or widow: %w", errInvalidValue)
	}
}

// PrintInput はTaxCalculationInputをよしなに表示する.
func PrintInput(input TaxCalculationInput) error {
	out, err := yaml.Marshal(input)
	if err != nil {
		return fmt.Errorf("yaml.Marshal err: %w", err)
	}

	fmt.Printf("%s", string(out))

	return nil
}
