package masker

import (
	"strings"
	"sync"
	"testing"
)

func TestGenerateCPF_AlwaysValid(t *testing.T) {
	for i := 0; i < 1000; i++ {
		plain := GenerateCPF(false)
		if len(plain) != 11 {
			t.Fatalf("plain CPF len = %d (%q), want 11", len(plain), plain)
		}
		if !IsValidCPF(plain) {
			t.Fatalf("generated invalid plain CPF: %q", plain)
		}

		formatted := GenerateCPF(true)
		if len(formatted) != 14 {
			t.Fatalf("formatted CPF len = %d (%q), want 14", len(formatted), formatted)
		}
		if !IsValidCPF(formatted) {
			t.Fatalf("generated invalid formatted CPF: %q", formatted)
		}
	}

	if IsValidCPF("11111111111") {
		t.Error("expected repeated-digit CPF to be invalid")
	}
	if IsValidCPF("12345678900") {
		t.Error("expected bogus CPF to be invalid")
	}
}

func TestGenerateCNPJ_AlwaysValid(t *testing.T) {
	for i := 0; i < 1000; i++ {
		plain := GenerateCNPJ(false)
		if len(plain) != 14 {
			t.Fatalf("plain CNPJ len = %d (%q), want 14", len(plain), plain)
		}
		if !IsValidCNPJ(plain) {
			t.Fatalf("generated invalid plain CNPJ: %q", plain)
		}

		formatted := GenerateCNPJ(true)
		if len(formatted) != 18 {
			t.Fatalf("formatted CNPJ len = %d (%q), want 18", len(formatted), formatted)
		}
		if !IsValidCNPJ(formatted) {
			t.Fatalf("generated invalid formatted CNPJ: %q", formatted)
		}
	}

	if IsValidCNPJ("00000000000000") {
		t.Error("expected repeated-digit CNPJ to be invalid")
	}
}

func TestApply_PreservesNullAndFormatting(t *testing.T) {
	gotNil, err := Apply(RuleCPF, nil)
	if err != nil || gotNil != nil {
		t.Fatalf("Apply(nil) = (%v, %v), want (nil, nil)", gotNil, err)
	}

	// MySQL driver escaneia VARCHAR como []byte
	gotFormatted, err := Apply(RuleCPF, []byte("123.456.789-01"))
	if err != nil {
		t.Fatalf("Apply(formatted CPF) error: %v", err)
	}
	sFormatted := gotFormatted.(string)
	if !strings.Contains(sFormatted, ".") || !IsValidCPF(sFormatted) {
		t.Errorf("expected valid formatted CPF, got %q", sFormatted)
	}

	gotPlain, err := Apply(RuleCNPJ, []byte("12345678000199"))
	if err != nil {
		t.Fatalf("Apply(plain CNPJ) error: %v", err)
	}
	sPlain := gotPlain.(string)
	if strings.ContainsAny(sPlain, ".-/") || !IsValidCNPJ(sPlain) {
		t.Errorf("expected valid unformatted CNPJ, got %q", sPlain)
	}

	gotName, err := Apply(RuleName, "João Real")
	if err != nil || len(strings.Fields(gotName.(string))) < 2 {
		t.Errorf("Apply(name) = (%v, %v), want full name", gotName, err)
	}

	gotCompany, err := Apply(RuleCompany, "Empresa Real Ltda")
	if err != nil || len(strings.Fields(gotCompany.(string))) < 3 {
		t.Errorf("Apply(company) = (%v, %v), want company name", gotCompany, err)
	}

	gotEmail, err := Apply(RuleEmail, "real@empresa.com.br")
	if err != nil || !strings.HasSuffix(gotEmail.(string), "@example.com") {
		t.Errorf("Apply(email) = (%v, %v), want @example.com email", gotEmail, err)
	}
}

func TestValidateRules(t *testing.T) {
	valid := map[string]map[string]string{
		"clientes": {"nome": "name", "email": "email", "cpf": "cpf"},
		"empresas": {"razao": "company", "cnpj": "cnpj"},
	}
	if err := ValidateRules(valid); err != nil {
		t.Fatalf("ValidateRules(valid) unexpected error: %v", err)
	}

	invalid := map[string]map[string]string{
		"clientes": {"cartao": "credit_card"},
	}
	if err := ValidateRules(invalid); err == nil {
		t.Fatal("ValidateRules(invalid) expected error, got nil")
	}
}

func TestApply_ConcurrentSafe(t *testing.T) {
	rules := []string{RuleName, RuleCompany, RuleEmail, RuleCPF, RuleCNPJ}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				rule := rules[(id+j)%len(rules)]
				if _, err := Apply(rule, "000.000.000-00"); err != nil {
					t.Errorf("Apply(%s) failed: %v", rule, err)
				}
			}
		}(i)
	}
	wg.Wait()
}
