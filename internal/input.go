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
	// SpouseDeduction is 配偶者控除の適用有無
	SpouseDeduction bool `yaml:"spouseDeduction"`
	// EarthquakeInsurance is 地震保険料（控除証明書の証明額）
	EarthquakeInsurance int `yaml:"earthquakeInsurance"`
	// LifeInsuranceGeneral is 一般生命保険料（控除証明書の証明額、新制度）
	LifeInsuranceGeneral int `yaml:"lifeInsuranceGeneral"`
	// LifeInsuranceMedical is 介護医療保険料（控除証明書の証明額）
	LifeInsuranceMedical int `yaml:"lifeInsuranceMedical"`
	// LifeInsurancePension is 個人年金保険料（控除証明書の証明額、新制度）
	LifeInsurancePension int `yaml:"lifeInsurancePension"`
	// HousingLoanDeduction is 住宅借入金等特別控除額
	HousingLoanDeduction int `yaml:"housingLoanDeduction"`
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

	return input, nil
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
