package masker

import (
	"fmt"
	"strings"
)

const (
	RuleName    = "name"
	RuleCompany = "company"
	RuleEmail   = "email"
	RuleCPF     = "cpf"
	RuleCNPJ    = "cnpj"
)

// IsValidRule informa se o nome de regra configurado é suportado.
func IsValidRule(rule string) bool {
	switch strings.ToLower(strings.TrimSpace(rule)) {
	case RuleName, RuleCompany, RuleEmail, RuleCPF, RuleCNPJ:
		return true
	default:
		return false
	}
}

// ValidateRules valida todas as regras configuradas em synkgo.json antes do sync iniciar.
func ValidateRules(masking map[string]map[string]string) error {
	for table, cols := range masking {
		for col, rule := range cols {
			if !IsValidRule(rule) {
				return fmt.Errorf("invalid masking rule %q for %s.%s (supported: name, company, email, cpf, cnpj)",
					rule, table, col)
			}
		}
	}
	return nil
}

// Apply aplica a regra de anonimização sobre o valor original de uma célula.
// Valores nil (SQL NULL) são preservados como nil.
// Para CPF e CNPJ, a pontuação original (ex.: 000.000.000-00) é preservada.
func Apply(rule string, original any) (any, error) {
	if original == nil {
		return nil, nil
	}

	origStr := asString(original)
	formatted := hasPunctuation(origStr)

	switch strings.ToLower(strings.TrimSpace(rule)) {
	case RuleName:
		return GenerateName(), nil
	case RuleCompany:
		return GenerateCompany(), nil
	case RuleEmail:
		return GenerateEmail(), nil
	case RuleCPF:
		return GenerateCPF(formatted), nil
	case RuleCNPJ:
		return GenerateCNPJ(formatted), nil
	default:
		return nil, fmt.Errorf("unknown masking rule: %q", rule)
	}
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		return fmt.Sprint(v)
	}
}

func hasPunctuation(s string) bool {
	return strings.ContainsAny(s, ".-/")
}
